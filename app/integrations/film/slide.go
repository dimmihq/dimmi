/*
|--------------------------------------------------------------------------
| Slides
|--------------------------------------------------------------------------
|
| What a product cannot show, a slide does: what a video is about, why
| something matters, how its parts work together. A model writes the words
| and picks one of a few layouts; how that looks follows from the style.
| Points come in one by one, each as the narrator gets to it, so nobody
| reads ahead of the voice.
|
*/

package film

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

/*
The layouts of a slide: a few large words, a list, steps that follow each
other, and two things side by side.
*/
const (
	LayoutTitle   = "title"
	LayoutPoints  = "points"
	LayoutSteps   = "steps"
	LayoutCompare = "compare"
)

/*
How many letters fit on a slide.
*/
const (
	maxKicker     = 40
	maxSlideTitle = 80
	maxPointTitle = 60
	maxPointText  = 140
	mostPoints    = 5
	besidePicture = 4
	mostSteps     = 4
)

/*
Point is one thing on a slide. It comes in as its phrase is said, and
with the title when it has none. Icon is one of Icons, and a number
stands in its place when it is not.
*/
type Point struct {
	Icon   string `json:"icon,omitempty"`
	Title  string `json:"title"`
	Text   string `json:"text,omitempty"`
	Phrase string `json:"phrase,omitempty"`
}

/*
Slide is a page of words. Icon stands over a slide with a title alone,
Kicker is the small line over the title, and
Screen the number of a recorded screen to show beside the words.
*/
type Slide struct {
	Layout string  `json:"layout"`
	Icon   string  `json:"icon,omitempty"`
	Kicker string  `json:"kicker,omitempty"`
	Title  string  `json:"title"`
	Points []Point `json:"points,omitempty"`
	Screen *int    `json:"screen,omitempty"`
}

/*
Layouts are all of them.
*/
func Layouts() []string { return []string{LayoutTitle, LayoutPoints, LayoutSteps, LayoutCompare} }

/*
check says what is wrong with a slide that is shown while something is
said, in a recording with so many screens.
*/
func (s *Slide) check(said string, screens int) []string {
	if s == nil {
		return []string{"it needs a slide"}
	}

	var wrong []string

	if !slices.Contains(Layouts(), s.Layout) {
		wrong = append(wrong, fmt.Sprintf("the layout is one of %s", strings.Join(Layouts(), ", ")))
	}

	wrong = append(wrong, fits("title", s.Title, 1, maxSlideTitle)...)
	wrong = append(wrong, fits("kicker", s.Kicker, 0, maxKicker)...)

	least, most := s.room()
	if n := len(s.Points); n < least || n > most {
		wrong = append(wrong, fmt.Sprintf("a slide like this has %d to %d points", least, most))
	}

	phrases := make([]string, 0, len(s.Points))

	for _, p := range s.Points {
		wrong = append(wrong, fits("title of a point", p.Title, 1, maxPointTitle)...)
		wrong = append(wrong, fits("text of a point", p.Text, 0, maxPointText)...)

		if p.Phrase != "" {
			phrases = append(phrases, p.Phrase)
		}
	}

	if s.Screen != nil && (*s.Screen < 0 || *s.Screen >= screens) {
		wrong = append(wrong, fmt.Sprintf("there is no screen %d to show", *s.Screen))
	}

	if s.Screen != nil && (s.Layout == LayoutSteps || s.Layout == LayoutCompare) {
		wrong = append(wrong, "only a title and a list of points have room for a screen")
	}

	return append(wrong, inOrder(said, phrases)...)
}

/*
room is how many points a slide holds.
*/
func (s *Slide) room() (least, most int) {
	switch s.Layout {
	case LayoutTitle:
		return 0, 0
	case LayoutSteps:
		return 2, mostSteps
	case LayoutCompare:
		return 2, 2
	default:
		if s.Screen != nil {
			return 1, besidePicture
		}

		return 1, mostPoints
	}
}

/*
fits refuses words that are missing or too long for their place.
*/
func fits(what, text string, least, most int) []string {
	n := utf8.RuneCountInString(strings.TrimSpace(text))
	if n >= least && n <= most {
		return nil
	}

	return []string{fmt.Sprintf("the %s has %d to %d letters, not %d", what, least, most, n)}
}

/*
inOrder refuses phrases that are not said, or not in this order.
*/
func inOrder(said string, phrases []string) []string {
	var wrong []string

	after := 0

	for _, p := range phrases {
		at := strings.Index(said[after:], p)

		switch {
		case p == "" || !strings.Contains(said, p):
			wrong = append(wrong, fmt.Sprintf("%q is not in its narration, letter for letter: "+
				"give words that are said there, and leave the narration as it is", p))
		case at < 0:
			wrong = append(wrong, fmt.Sprintf("put %q in the order it is said", p))
		default:
			after += at
		}
	}

	return wrong
}

/*
spokenAt is when a phrase is said, in seconds from the line's start, and
where in the narration the next one is looked for.
*/
func (l Line) spokenAt(said, phrase string, after int) (seconds float64, at int) {
	at = after + max(strings.Index(said[after:], phrase), 0)

	for _, w := range l.Words {
		if w.To > at {
			return w.Start, at
		}
	}

	return 0, at
}

/*
comesIn are the moments the parts of a slide come in: its title first,
then its points.
*/
func (s *Slide) comesIn(narration string, l Line, from, said float64) []float64 {
	out := []float64{from + partWaits}
	after := 0

	for _, p := range s.Points {
		next := out[len(out)-1] + partWaits

		if p.Phrase != "" {
			var start float64

			start, after = l.spokenAt(narration, p.Phrase, after)
			next = max(next, said+start-early)
		}

		out = append(out, next)
	}

	return out
}
