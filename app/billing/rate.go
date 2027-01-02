package billing

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

/*
Usage is what a workspace used in a period, counted by the published
rules. Conversations are units: AIManaged on dimmi's models, AIOwn on
the workspace's own key (priced at the human rate), Human with no AI
reply; the Extra counts are the further units every 10 AI replies add.
CreditCostMicros is what Operator runs, routines and simulations cost on
dimmi's models, in US dollar micros. VideoCostMicros is what the models
and the voice of narrated videos cost, in the same unit, and PresenterMicros
the flat prices of the PresenterVideos among them. Emails are
broadcast and series sends. CallCostMicros is what the voice of the Calls
cost. FreeUsedBefore is how many free conversations given once the
workspace used before the period, and CreditMicrosBefore what its runs
cost by then; both stay 0 when the free ones come back monthly.
*/
type Usage struct {
	AIManaged        int64
	AIOwn            int64
	Human            int64
	AIManagedExtra   int64
	AIOwnExtra       int64
	CreditRuns       int64
	CreditCostMicros int64
	VideoCostMicros  int64
	PresenterVideos  int64
	PresenterMicros  int64
	Emails           int64
	Calls            int64
	CallCostMicros   int64
	FreeUsedBefore   int64

	CreditMicrosBefore int64
}

/*
Conversations counts every billable conversation the usage holds, AI and
human, with the further units of long AI threads: the count the free
conversations come off.
*/
func (u Usage) Conversations() int64 {
	return u.AIManaged + u.AIManagedExtra + u.AIOwn + u.AIOwnExtra + u.Human
}

/*
LineKind names what a bill line is for.
*/
type LineKind string

/*
The kinds of bill line.
*/
const (
	LineConversationsAI    LineKind = "conversations_ai"
	LineConversationsHuman LineKind = "conversations_human"
	LineFreeConversations  LineKind = "free_conversations"
	LineCredits            LineKind = "credits"
	LineFreeCredits        LineKind = "free_credits"
	LineVideos             LineKind = "videos"
	LinePresenterVideos    LineKind = "presenter_videos"
	LineEmail              LineKind = "email"
	LineVoiceCalls         LineKind = "voice_calls"
	LineCarried            LineKind = "carried"
)

/*
Line is one line of a bill: what it is, how many, at what rate, and the
amount in the currency's minor unit. A free allowance is a line of its
own with a negative amount, so the lines add up to the total.
*/
type Line struct {
	Kind        LineKind
	Description string
	Quantity    int64
	Rate        string
	AmountMinor int64
}

/*
Bill is a period's usage rated on prices: its lines and their total.
*/
type Bill struct {
	Currency Currency
	Lines    []Line
	Total    int64
}

/*
Rate prices the usage on the prices in the currency. Conversations are
graduated like tax brackets, AI and human each up their own bands, and
the free conversations go to AI first, then human. AI units on the
workspace's own key follow the AI units on dimmi's models up the AI
bands, at the human price.
*/
func Rate(currency Currency, prices Prices, usage Usage) Bill {
	bill := Bill{Currency: currency}
	bill.conversations(prices, usage)
	bill.credits(prices, usage)
	bill.videos(prices, usage)
	bill.presenters(prices, usage)
	bill.email(prices, usage)
	bill.calls(prices, usage)

	return bill
}

/*
conversations adds the conversation lines: each band a run of units
falls in, then the free conversations.
*/
func (b *Bill) conversations(prices Prices, usage Usage) {
	managed := usage.AIManaged + usage.AIManagedExtra
	own := usage.AIOwn + usage.AIOwnExtra
	left := max(prices.FreeConversations-usage.FreeUsedBefore, 0)
	freeAI := min(managed+own, left)
	freeHuman := min(usage.Human, left-freeAI)

	b.ladder(prices, ladder{
		from: 0, count: managed, free: freeAI, ai: true, kind: LineConversationsAI,
		label: "AI conversations",
	})
	b.ladder(prices, ladder{
		from: managed, count: own, free: freeAI, kind: LineConversationsAI,
		label: "AI conversations on your own key",
	})
	b.ladder(prices, ladder{
		from: 0, count: usage.Human, free: freeHuman, kind: LineConversationsHuman,
		label: "Human conversations",
	})

	if free := freeAI + freeHuman; free > 0 {
		b.add(Line{
			Kind:        LineFreeConversations,
			Description: fmt.Sprintf("First %d conversations, %s", prices.FreeConversations, prices.given()),
			Quantity:    free,
			Rate:        "free",
		})
	}
}

/*
ladder is a run of units up a ladder of bands: where it starts, how many,
how many of the lowest positions are free, whether it is priced at the AI
rate, and how its lines read.
*/
type ladder struct {
	from, count, free int64
	ai                bool
	kind              LineKind
	label             string
}

func (b *Bill) ladder(prices Prices, l ladder) {
	for _, slice := range slices(prices, l.from, l.count, l.free) {
		rate := slice.band.Human
		if l.ai {
			rate = slice.band.AI
		}

		b.add(Line{
			Kind:        l.kind,
			Description: l.label + ", " + slice.label,
			Quantity:    slice.count,
			Rate:        money(b.Currency, prices, rate),
			AmountMinor: int64(math.Round(float64(slice.count) * rate)),
		})
	}
}

/*
credits adds what Operator and simulation runs cost, times the markup, in
the bill's currency, and what is left of the free allowance.
*/
func (b *Bill) credits(prices Prices, usage Usage) {
	if usage.CreditCostMicros <= 0 {
		return
	}

	credits := prices.credits(usage.CreditCostMicros)
	b.add(Line{
		Kind:        LineCredits,
		Description: fmt.Sprintf("AI credits, %d Operator and simulation runs", usage.CreditRuns),
		Quantity:    usage.CreditRuns,
		AmountMinor: credits,
	})

	left := max(prices.FreeCredits-prices.credits(usage.CreditMicrosBefore), 0)
	if free := min(credits, left); free > 0 {
		allowance := money(b.Currency, prices, float64(prices.FreeCredits))
		b.add(Line{
			Kind:        LineFreeCredits,
			Description: "First " + allowance + " of AI credits, " + prices.given(),
			AmountMinor: -free,
		})
	}
}

/*
credits turns what runs cost, in US dollar micros, into credits in the
currency's minor unit, with the markup.
*/
func (p Prices) credits(costMicros int64) int64 {
	return int64(math.Round(float64(costMicros) * p.CreditMarkup * float64(p.UsdRate) / 1e6))
}

/*
given says how often the free allowances are given.
*/
func (p Prices) given() string {
	if p.FreeOnce {
		return "free once"
	}

	return "free every month"
}

/*
videos adds what narrated videos cost, passed on as it is: no markup, and
no part of the free credits.
*/
func (b *Bill) videos(prices Prices, usage Usage) {
	if usage.VideoCostMicros <= 0 {
		return
	}

	b.add(Line{
		Kind:        LineVideos,
		Description: "Narrated videos, AI and voice at cost",
		AmountMinor: int64(math.Round(float64(usage.VideoCostMicros) * float64(prices.UsdRate) / 1e6)),
	})
}

/*
presenters adds the flat price of each video with a presenter. Each was
charged the price of its day, so the rate is what they cost on average.
*/
func (b *Bill) presenters(prices Prices, usage Usage) {
	if usage.PresenterVideos <= 0 || usage.PresenterMicros <= 0 {
		return
	}

	amount := math.Round(float64(usage.PresenterMicros) * float64(prices.UsdRate) / 1e6)
	b.add(Line{
		Kind:        LinePresenterVideos,
		Description: "Videos with a presenter",
		Quantity:    usage.PresenterVideos,
		Rate:        money(b.Currency, prices, math.Round(amount/float64(usage.PresenterVideos))),
		AmountMinor: int64(amount),
	})
}

/*
email adds broadcast and series sends, priced per thousand.
*/
func (b *Bill) email(prices Prices, usage Usage) {
	if usage.Emails <= 0 {
		return
	}

	b.add(Line{
		Kind:        LineEmail,
		Description: "Broadcast and series emails",
		Quantity:    usage.Emails,
		Rate:        money(b.Currency, prices, float64(prices.EmailPerThousand)) + " per 1,000",
		AmountMinor: int64(math.Round(float64(usage.Emails) * float64(prices.EmailPerThousand) / 1000)),
	})
}

/*
calls adds what the voice of calls cost, passed on without a markup. The
agent's answers on a call are counted with the conversations.
*/
func (b *Bill) calls(prices Prices, usage Usage) {
	if usage.CallCostMicros <= 0 {
		return
	}

	b.add(Line{
		Kind:        LineVoiceCalls,
		Description: "Voice calls, at cost",
		Quantity:    usage.Calls,
		AmountMinor: int64(math.Round(float64(usage.CallCostMicros) * float64(prices.UsdRate) / 1e6)),
	})
}

func (b *Bill) add(line Line) {
	b.Lines = append(b.Lines, line)
	b.Total += line.AmountMinor
}

/*
slice is the part of a run of units that falls in one band.
*/
type slice struct {
	band  Band
	label string
	count int64
}

/*
slices splits the units at positions from+1 to from+count of a ladder
across the bands, leaving out the first free positions. Past the last
band, its price holds.
*/
func slices(prices Prices, from, count, free int64) []slice {
	var out []slice

	start := max(from, free)
	end := from + count
	lower := int64(0)

	for i, band := range prices.Bands {
		upper := band.UpTo
		if i == len(prices.Bands)-1 {
			upper = math.MaxInt64
		}

		first, last := max(start, lower)+1, min(end, upper)
		if n := last - first + 1; n > 0 {
			out = append(out, slice{band: band, label: thousands(first) + "–" + thousands(last), count: n})
		}

		lower = band.UpTo
	}

	return out
}

/*
money writes an amount in the currency's minor unit for a reader, such
as $0.15, 7.5¢ as $0.075, or ₦100.
*/
func money(currency Currency, prices Prices, minor float64) string {
	major := minor / float64(prices.MinorUnit)
	symbol := "$"
	if currency == NGN {
		symbol = "₦"
	}

	text := strconv.FormatFloat(major, 'f', -1, 64)
	if whole, fraction, ok := strings.Cut(text, "."); ok && len(fraction) == 1 {
		text = whole + "." + fraction + "0"
	}

	return symbol + text
}

func thousands(n int64) string {
	text := strconv.FormatInt(n, 10)
	for i := len(text) - 3; i > 0; i -= 3 {
		text = text[:i] + "," + text[i:]
	}

	return text
}
