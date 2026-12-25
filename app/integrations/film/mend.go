/*
|--------------------------------------------------------------------------
| Mending a Plan
|--------------------------------------------------------------------------
|
| A model that writes a good script can still list its highlights in the
| wrong order, or point at something that is not on the screen. Neither is
| worth losing the video for: the order follows from the words, and a
| sentence stands without its highlight.
|
*/

package film

import (
	"cmp"
	"slices"
	"strings"
)

/*
Ordered returns the plan with each scene's highlights in the order their
phrases are said.
*/
func (p Plan) Ordered() Plan {
	return p.withHighlights(func(s Scene) []Highlight {
		out := slices.Clone(s.Highlights)
		slices.SortStableFunc(out, func(a, b Highlight) int {
			return cmp.Compare(strings.Index(s.Narration, a.Phrase), strings.Index(s.Narration, b.Phrase))
		})

		return out
	})
}

/*
Mended returns the plan without the highlights that cannot be drawn:
those of a thing that is not on the scene's screen, or of a phrase that
is not said.
*/
func (p Plan) Mended(t Take) Plan {
	return p.Ordered().withHighlights(func(s Scene) []Highlight {
		if at := s.screen(); s.Kind == SceneSlide || at < 0 || at >= len(t.Screens) {
			return s.Highlights
		}

		return slices.DeleteFunc(slices.Clone(s.Highlights), func(h Highlight) bool {
			_, there := t.Screens[s.screen()].place(h.Element)

			return !there || h.Phrase == "" || !strings.Contains(s.Narration, h.Phrase)
		})
	})
}

func (p Plan) withHighlights(of func(Scene) []Highlight) Plan {
	p.Scenes = slices.Clone(p.Scenes)
	for i, s := range p.Scenes {
		p.Scenes[i].Highlights = of(s)
	}

	return p
}
