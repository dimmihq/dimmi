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

	"github.com/dimmihq/dimmi/app/integrations/browser"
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
Aimed returns the plan with each highlight of an action on the very thing
the action is done to. A page can have three buttons of one name, and a
model that means the one that is clicked can give another one's number.
*/
func (p Plan) Aimed(t Take) Plan {
	return p.withHighlights(func(s Scene) []Highlight {
		at := s.screen()
		if s.Kind != SceneAct || s.Index < 1 || s.Index > len(t.Acts) || at < 0 || at >= len(t.Screens) {
			return s.Highlights
		}

		out := slices.Clone(s.Highlights)
		for i, h := range out {
			out[i].Element = t.under(s).twin(h.Element, t.Acts[s.Index-1].Target)
		}

		return out
	})
}

/*
twin is the number of the target when the element has its role and name,
and the element's own number otherwise.
*/
func (s Screen) twin(element int, target *browser.Target) int {
	if target == nil {
		return element
	}

	named, found := false, element

	for _, p := range s.Places {
		if p.Ref == element {
			named = p.Target.Any() == target.Any()
		}

		if p.Target == *target {
			found = p.Ref
		}
	}

	if named {
		return found
	}

	return element
}

/*
Mended returns the plan without the highlights that cannot be drawn:
those of a thing that is not on the scene's screen, or of a phrase that
is not said. A point of a slide loses such a phrase and comes in by turn.
*/
func (p Plan) Mended(t Take) Plan {
	p.Scenes = slices.Clone(p.Scenes)
	for i, s := range p.Scenes {
		if s.Slide != nil {
			p.Scenes[i].Slide = s.Slide.mended(s.Narration)
		}
	}

	return p.Ordered().withHighlights(func(s Scene) []Highlight {
		if at := s.screen(); s.Kind == SceneSlide || at < 0 || at >= len(t.Screens) {
			return s.Highlights
		}

		return slices.DeleteFunc(slices.Clone(s.Highlights), func(h Highlight) bool {
			_, there := t.under(s).place(h.Element)

			return !there || h.Phrase == "" || !strings.Contains(s.Narration, h.Phrase)
		})
	})
}

/*
mended is the slide without the phrases that are not said, or not in the
order of its points.
*/
func (s *Slide) mended(said string) *Slide {
	out := *s
	out.Points = slices.Clone(s.Points)
	after := 0

	for i, p := range out.Points {
		at := strings.Index(said[after:], p.Phrase)
		if at < 0 {
			out.Points[i].Phrase = ""

			continue
		}

		after += at
	}

	return &out
}

func (p Plan) withHighlights(of func(Scene) []Highlight) Plan {
	p.Scenes = slices.Clone(p.Scenes)
	for i, s := range p.Scenes {
		p.Scenes[i].Highlights = of(s)
	}

	return p
}
