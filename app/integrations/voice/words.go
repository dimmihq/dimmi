/*
|--------------------------------------------------------------------------
| Words And When They Are Said
|--------------------------------------------------------------------------
|
| Highlights and captions follow the voice, so every word of a narration
| needs its time. What is sent to be spoken is not always what is
| written: a word the voice would get wrong is sent as sounds. So the
| written words are matched with the spoken ones, and the ones without a
| match share the time between their neighbors.
|
*/

package voice

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/dimmihq/dimmi/app/integrations/film"
)

/*
Pronunciation is how a word is said: Say is what it sounds like, written
as a reader would, such as "H mac" for HMAC.
*/
type Pronunciation struct {
	Word string `json:"word"`
	Say  string `json:"say"`
}

/*
known are the words of software the voices were heard to get wrong in
English, by the sounds of the CMU dictionary.
*/
func known() []Pronunciation {
	return []Pronunciation{
		{"HMAC", "EY1 CH M AE2 K"},
		{"SaaS", "S AE1 S"},
		{"OAuth", "OW1 AO2 TH"},
		{"kanban", "K AA1 N B AA2 N"},
		{"YAML", "Y AE1 M AH0 L"},
		{"nginx", "EH1 N JH AH0 N EH2 K S"},
		{"Kubernetes", "K UW2 B ER0 N EH1 T IY0 Z"},
	}
}

/*
token is one written word: where it is in the narration, and what is
sent for it.
*/
type token struct {
	from, to int
	sent     string
	/* How long it takes to say, against other words. */
	weight float64
}

/*
wordPattern finds words: a run of anything but spaces, or one character
of a script that has none between its words.
*/
var wordPattern = regexp.MustCompile(
	`[\p{Han}\p{Hiragana}\p{Katakana}ー][\p{P}]*|[^\s\p{Han}\p{Hiragana}\p{Katakana}]+`)

/*
tokens splits a narration into words and looks up how each is said.
*/
func tokens(text, language string, own []Pronunciation) []token {
	var out []token

	for _, at := range wordPattern.FindAllStringIndex(text, -1) {
		t := token{from: at[0], to: at[1], sent: text[at[0]:at[1]]}
		t.weight = weigh(t.sent)
		t.sent = say(t.sent, language, own)
		out = append(out, t)
	}

	return out
}

/*
core is a word without the punctuation around it.
*/
func core(word string) (before, middle, after string) {
	edge := func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }
	left := strings.TrimLeftFunc(word, edge)
	middle = strings.TrimRightFunc(left, edge)

	return word[:len(word)-len(left)], middle, left[len(middle):]
}

/*
say is what is sent for a word: the workspace's way first.
*/
func say(word, language string, own []Pronunciation) string {
	before, middle, after := core(word)
	same := func(p Pronunciation) bool { return strings.EqualFold(p.Word, middle) }

	if i := slices.IndexFunc(own, same); i >= 0 {
		return before + own[i].Say + after
	}

	if list := known(); language == "en" {
		if i := slices.IndexFunc(list, same); i >= 0 {
			return before + "<|phoneme_start|>" + list[i].Say + "<|phoneme_end|>" + after
		}
	}

	return word
}

/*
weigh guesses how long a word takes: its letters, more for a script with
a syllable in each character, for digits, and for the pause after it.
*/
func weigh(word string) float64 {
	out := 1.0

	for _, r := range word {
		switch {
		case unicode.In(r, unicode.Han, unicode.Hangul):
			out += 2.5
		case unicode.In(r, unicode.Hiragana, unicode.Katakana):
			out += 1.8
		case unicode.IsDigit(r):
			out += 3
		case unicode.IsLetter(r):
			out++
		}
	}

	switch r, _ := utf8.DecodeLastRuneInString(strings.TrimRight(word, `"'”’»)`)); {
	case strings.ContainsRune(".!?。！？।؟:：", r):
		out += 8
	case strings.ContainsRune(",;،、，；", r):
		out += 4
	}

	return out
}

/*
spoken is a word as the voice reports it, in seconds.
*/
type spoken struct {
	text       string
	start, end float64
}

/*
plain is a word as it is compared.
*/
func plain(word string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) {
			return unicode.ToLower(r)
		}

		return -1
	}, word)
}

/*
timed gives every written word its time. Lasts is how long the voice
really talks: the last word it reports ends too early.
*/
func timed(words []token, heard []spoken, lasts float64) []film.Word {
	out := make([]film.Word, len(words))
	for i, w := range words {
		out[i] = film.Word{From: w.from, To: w.to, Start: -1}
	}

	for _, m := range matched(words, heard) {
		out[m[0]].Start, out[m[0]].End = heard[m[1]].start, heard[m[1]].end
	}

	for i := 0; i < len(out); {
		if out[i].Start >= 0 {
			i++

			continue
		}

		next := i
		for next < len(out) && out[next].Start < 0 {
			next++
		}

		share(out[i:next], words[i:next], gap(out, i, next, lasts))
		i = next
	}

	if n := len(out); n > 0 {
		out[n-1].End = max(lasts, out[n-1].Start)
	}

	return out
}

/*
gap is the time between the words before and after a run without any.
*/
func gap(out []film.Word, from, to int, lasts float64) [2]float64 {
	g := [2]float64{0, lasts}
	if from > 0 {
		g[0] = out[from-1].End
	}

	if to < len(out) {
		g[1] = max(out[to].Start, g[0])
	}

	return g
}

/*
share divides a stretch of time among words by how long each takes.
*/
func share(out []film.Word, words []token, over [2]float64) {
	total := 0.0
	for _, w := range words {
		total += w.weight
	}

	at := over[0]
	for i, w := range words {
		lasts := (over[1] - over[0]) * w.weight / total
		out[i].Start, out[i].End = at, at+lasts
		at += lasts
	}
}

/*
matched pairs written and spoken words that are the same, in order, as
many as there are.
*/
func matched(words []token, heard []spoken) [][2]int {
	best := make([][]int, len(words)+1)
	for i := range best {
		best[i] = make([]int, len(heard)+1)
	}

	same := func(i, j int) bool {
		w := plain(words[i].sent)

		return w != "" && w == plain(heard[j].text)
	}

	for i := range slices.Backward(words) {
		for j := range slices.Backward(heard) {
			best[i][j] = max(best[i+1][j], best[i][j+1])
			if same(i, j) {
				best[i][j] = max(best[i][j], best[i+1][j+1]+1)
			}
		}
	}

	var out [][2]int

	for i, j := 0, 0; i < len(words) && j < len(heard); {
		switch {
		case same(i, j) && best[i][j] == best[i+1][j+1]+1:
			out = append(out, [2]int{i, j})
			i, j = i+1, j+1
		case best[i+1][j] >= best[i][j+1]:
			i++
		default:
			j++
		}
	}

	return out
}
