package billing

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	resources "github.com/dimmihq/dimmi/resources/billing"
)

/*
Currency is the currency a workspace is billed in.
*/
type Currency string

/*
The currencies dimmi Cloud bills in.
*/
const (
	USD Currency = "USD"
	NGN Currency = "NGN"
)

/*
Valid reports whether dimmi bills in the currency.
*/
func (c Currency) Valid() bool {
	return c == USD || c == NGN
}

/*
ErrUnknownPriceBook is returned for a price book id with no file.
*/
var ErrUnknownPriceBook = errors.New("billing: unknown price book")

/*
PriceBook is one version of dimmi's prices, in every currency it bills.
A workspace is billed on the book it is pinned to, so publishing a new
book never changes an existing customer's bill. Model is how the book
charges; "plan", a monthly fee and usage past it, is the only one today.
*/
type PriceBook struct {
	ID         string              `json:"id"`
	Model      string              `json:"model"`
	Currencies map[Currency]Prices `json:"currencies"`
}

/*
Prices are a book's prices in one currency. Every amount is in the
currency's minor unit, cents or kobo, and band rates may hold fractions
of one; only invoice lines round to whole minor units.

MonthlyFee is the plan, charged for the month ahead; it includes
IncludedConversations each month. A workspace starts free, until it used
FreeConversations or FreeDays have passed. Those and the free credits
are given once per workspace and never come back. A long AI
conversation counts as one more for every AIMicrosPerConversation its
replies cost, in US dollar micros. The plan includes
IncludedVideos each month, the free start FreeVideos in all, and every
video past them costs VideoPrice. CreditMarkup multiplies what Operator
runs cost, and CostMarkup what voice calls do.
*/
type Prices struct {
	MinorUnit               int64   `json:"minor_unit"`
	MonthlyFee              int64   `json:"monthly_fee"`
	IncludedConversations   int64   `json:"included_conversations"`
	FreeConversations       int64   `json:"free_conversations"`
	FreeDays                int     `json:"free_days"`
	PublishedLimit          int64   `json:"published_limit"`
	Bands                   []Band  `json:"bands"`
	IncludedVideos          int64   `json:"included_videos"`
	FreeVideos              int64   `json:"free_videos"`
	VideoPrice              int64   `json:"video_price"`
	EmailPerThousand        int64   `json:"email_per_thousand"`
	AIMicrosPerConversation int64   `json:"ai_micros_per_conversation"`
	CreditMarkup            float64 `json:"credit_markup"`
	CostMarkup              float64 `json:"cost_markup"`
	FreeCredits             int64   `json:"free_credits"`
	TypicalOperatorRun      float64 `json:"typical_operator_run"`
	CarryUnder              int64   `json:"carry_under"`
	UsdRate                 int64   `json:"usd_rate"`
	CardCheck               int64   `json:"card_check"`
}

/*
Band prices the conversations up to UpTo in a month, after the band
below it.
*/
type Band struct {
	UpTo  int64   `json:"up_to"`
	AI    float64 `json:"ai"`
	Human float64 `json:"human"`
}

/*
LoadPriceBook reads the price book with the id from the shipped files.
*/
func LoadPriceBook(id string) (PriceBook, error) {
	if id == "" || strings.ContainsAny(id, "/\\.") {
		return PriceBook{}, fmt.Errorf("%w: %q", ErrUnknownPriceBook, id)
	}

	raw, err := fs.ReadFile(resources.Files, "price-books/"+id+".json")
	if err != nil {
		return PriceBook{}, fmt.Errorf("%w: %q", ErrUnknownPriceBook, id)
	}

	var book PriceBook
	if err := json.Unmarshal(raw, &book); err != nil {
		return PriceBook{}, fmt.Errorf("read price book %s: %w", id, err)
	}

	if book.ID != id {
		return PriceBook{}, fmt.Errorf("price book %s names itself %q", id, book.ID)
	}

	return book, nil
}

/*
In returns the book's prices in the currency.
*/
func (b PriceBook) In(currency Currency) (Prices, error) {
	prices, ok := b.Currencies[currency]
	if !ok {
		return Prices{}, fmt.Errorf("price book %s has no %s prices", b.ID, currency)
	}

	return prices, nil
}
