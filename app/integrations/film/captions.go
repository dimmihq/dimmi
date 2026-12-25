package film

import (
	"fmt"
	"math"
	"strings"
	"unicode"
	"unicode/utf8"
)

/*
How wide a caption may get before it breaks at a comma and anywhere, in
Latin letters, and the least that may be left for the next one. A
Chinese, Japanese or Korean character is as wide as two.
*/
const (
	captionSoft = 34
	captionFull = 58
	captionLeft = 22
)

/*
wide is how much room a text takes, in Latin letters.
*/
func wide(text string) int {
	n := 0

	for _, r := range text {
		n++

		if unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul) {
			n++
		}
	}

	return n
}

/*
closers are the quotes and brackets that may come after a mark.
*/
const closers = "\"'”’»)]}」』）"

/*
quoted reports whether a text ends on a closing quote, so that a mark
before it may belong to a name on the screen, such as "Add a task…".
*/
func quoted(text string) bool {
	r, _ := utf8.DecodeLastRuneInString(strings.TrimSpace(text))

	return strings.ContainsRune(closers, r)
}

/*
ending reports whether a text ends a sentence, and pausing whether it
ends a part of one, whatever quotes and brackets come after.
*/
func ending(text string) bool  { return endsIn(text, ".!?。！？।؟…") }
func pausing(text string) bool { return endsIn(text, ",;:،、，；：") }

func endsIn(text, marks string) bool {
	r, _ := utf8.DecodeLastRuneInString(strings.TrimRight(text, closers+" "))

	return strings.ContainsRune(marks, r)
}

/*
captions breaks a spoken line into what is shown at once: a sentence, or
part of a long one, never leaving a word or two alone.
*/
func captions(text string, l Line, said float64) []Caption {
	var out []Caption

	start := 0

	for i, w := range l.Words {
		until, more := len(text), i < len(l.Words)-1
		if more {
			until = l.Words[i+1].From
		}

		shown := text[l.Words[start].From:until]
		if start == 0 {
			shown = text[:until]
		}

		if more && !breaks(shown, text[until:]) {
			continue
		}

		out = append(out, Caption{
			From: said + l.Words[start].Start - 0.05, Until: said + w.End + 0.25, Text: strings.TrimSpace(shown),
		})
		start = i + 1
	}

	return out
}

/*
breaks reports whether a caption ends here.
*/
func breaks(shown, rest string) bool {
	next, _ := utf8.DecodeRuneInString(strings.TrimLeft(rest, " \"'“‘«([{「『（"))
	if ending(shown) && !unicode.IsLower(next) && (!quoted(shown) || unicode.IsUpper(next)) {
		return true
	}

	left := wide(strings.TrimSpace(firstSentence(rest)))

	return left > captionLeft && (wide(shown) >= captionSoft && pausing(shown) || wide(shown) >= captionFull)
}

/*
firstSentence is a text up to where its first sentence ends.
*/
func firstSentence(text string) string {
	for i, r := range text {
		if next := i + utf8.RuneLen(r); unicode.IsSpace(r) && ending(text[:i]) || next == len(text) ||
			strings.ContainsRune("。！？", r) {
			return text[:next]
		}
	}

	return text
}

/*
joinedUp has a caption stay until the next one when they nearly touch,
and never show with it.
*/
func joinedUp(list []Caption) []Caption {
	for i := range len(list) - 1 {
		if list[i+1].From-list[i].Until < 0.35 {
			list[i].Until = list[i+1].From
		}
	}

	return list
}

/*
WebVTT writes the captions as a track a player can show or hide.
*/
func WebVTT(list []Caption) string {
	var b strings.Builder

	b.WriteString("WEBVTT\n")

	for _, c := range list {
		text := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(c.Text)
		fmt.Fprintf(&b, "\n%s --> %s\n%s\n", stamp(c.From), stamp(c.Until), text)
	}

	return b.String()
}

/*
stamp is a moment as a caption track writes it.
*/
func stamp(seconds float64) string {
	ms := int64(math.Round(max(seconds, 0) * 1000))

	return fmt.Sprintf("%02d:%02d:%02d.%03d", ms/3600000, ms/60000%60, ms/1000%60, ms%1000)
}
