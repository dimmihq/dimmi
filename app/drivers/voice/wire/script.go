/*
|--------------------------------------------------------------------------
| Keeping To The Script
|--------------------------------------------------------------------------
|
| A voice that reads words out is a conversational model, and may say
| something of its own instead. Providers write down what a voice says as
| it says it, so it is held against the script while it speaks.
|
| The two never match exactly: "$42" is written as "forty-two dollars",
| and that must not cut a right answer off. So it only counts as straying
| when many words in a row are not from the script, or when far more was
| said than the script can take.
|
*/

package wire

import (
	"strings"
	"unicode"
)

/*
strayWords is how many words in a row are looked at, and strayKnown how
many of them must be from the script. A figure is said in many words that
the script lacks, so each one of the script's digits adds spokenDigit
words to look at.
*/
const (
	strayWords  = 8
	strayKnown  = 3
	spokenDigit = 2
)

/*
spareWords is how many words more than the script may be said, on top of
half of it again.
*/
const spareWords = 6

/*
Script is words being read out. Translated says that they may be said in
another language, so that only their number counts.
*/
type Script struct {
	Text string

	translated bool

	known  map[string]bool
	most   int
	window int

	said  strings.Builder
	total int
	last  []bool
}

/*
NewScript starts a reading of the text.
*/
func NewScript(text string) *Script {
	s := &Script{Text: text, known: map[string]bool{}, window: strayWords}
	words := split(text)
	figures := 0
	for _, w := range words {
		s.known[w] = true
	}
	for _, r := range text {
		if unicode.IsDigit(r) {
			figures += spokenDigit
		}
	}
	s.window += figures
	s.most = len(words) + len(words)/2 + spareWords + figures
	return s
}

/*
Translate lets the script be said in another language, which may take more
words.
*/
func (s *Script) Translate() {
	s.translated = true
	s.most += len([]rune(s.Text)) / 2
}

/*
Said is what was said so far.
*/
func (s *Script) Said() string {
	return strings.TrimSpace(s.said.String())
}

/*
Long is how many letters are said at most, for a limit on the sound.
*/
func (s *Script) Long() int {
	return max(len([]rune(s.Text)), s.most*spokenLetters)
}

/*
spokenLetters is the letters of a word, with the pause after it.
*/
const spokenLetters = 6

/*
Hear takes a few more letters the voice said, and reports whether it left
the script. The last word may still go on, so it waits for the next one.
*/
func (s *Script) Hear(delta string) bool {
	s.said.WriteString(delta)
	words := split(s.said.String())
	if len(words) <= s.total+1 {
		return false
	}
	return s.count(words[s.total : len(words)-1])
}

/*
count adds whole words and reports whether they left the script.
*/
func (s *Script) count(words []string) bool {
	for _, w := range words {
		s.total++
		s.last = append(s.last, s.known[w])
		if len(s.last) > s.window {
			s.last = s.last[1:]
		}
		if s.total > s.most || s.wandered() {
			return true
		}
	}
	return false
}

/*
wandered reports whether hardly any of the last words are the script's.
*/
func (s *Script) wandered() bool {
	if s.translated || len(s.last) < s.window {
		return false
	}
	known := 0
	for _, k := range s.last {
		if k {
			known++
		}
	}
	return known < strayKnown
}

/*
split takes a text apart into words in lower case. Each letter of a
writing without spaces counts as a word.
*/
func split(text string) []string {
	var out []string
	var word strings.Builder
	end := func() {
		if word.Len() > 0 {
			out = append(out, word.String())
			word.Reset()
		}
	}
	for _, r := range strings.ToLower(text) {
		switch {
		case r == '\'' || r == '’':
		case alone(r):
			end()
			out = append(out, string(r))
		case wordRune(r):
			word.WriteRune(r)
		default:
			end()
		}
	}
	end()
	return out
}

/*
wordRune reports whether the rune is part of a word.
*/
func wordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) || r == '\'' || r == '’'
}

/*
alone reports whether the rune belongs to a writing without spaces.
*/
func alone(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Thai, unicode.Lao, unicode.Khmer,
		unicode.Myanmar)
}
