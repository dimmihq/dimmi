/*
|--------------------------------------------------------------------------
| The Plan Of A Video
|--------------------------------------------------------------------------
|
| A model decides what is said and what is pointed at; everything else
| follows from the recording. So a plan is short, and one that cannot be
| made is refused with a reason the model can act on, before a voice is
| paid for.
|
*/

package film

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

/*
The kinds of scene: one plays a step, one holds a screen still, one shows
a slide, and one plays a clip that was made elsewhere and says its line
itself, such as a presenter who looks at the viewer. In a host scene the
presenter who is in the picture all the time fills it.
*/
const (
	SceneAct   = "act"
	SceneLook  = "look"
	SceneSlide = "slide"
	SceneClip  = "clip"
	SceneHost  = "host"
)

/*
ErrPlan means a plan does not fit its recording.
*/
var ErrPlan = errors.New("the plan does not fit the recording")

/*
Highlight points at an element while a phrase of the narration is said.
*/
type Highlight struct {
	Phrase  string `json:"phrase"`
	Element int    `json:"element"`
}

/*
Scene is one part of the video. An act plays step Index, counted from
one, and its narration is said over the screen before it. A look holds
the screen after step Index. Wide keeps the whole window in the picture.
OnCamera asks for a slide's line to be spoken by the presenter instead;
the slide is shown when there is none. Direction is how they say it, as
a director would put it. Host is where the presenter is while something
else is shown, empty when they are not seen.
*/
type Scene struct {
	Kind       string      `json:"kind"`
	Index      int         `json:"index"`
	Narration  string      `json:"narration"`
	Highlights []Highlight `json:"highlights"`
	Wide       bool        `json:"wide,omitempty"`
	Slide      *Slide      `json:"slide,omitempty"`
	OnCamera   bool        `json:"on_camera,omitempty"`
	Direction  string      `json:"direction,omitempty"`
	Host       string      `json:"host,omitempty"`
}

/*
Plan is the scenes in their order.
*/
type Plan struct {
	Scenes []Scene `json:"scenes"`
}

/*
MaxNarration is how much one scene may say, in letters.
*/
const MaxNarration = 400

/*
screen is the number of the screen a scene is said over.
*/
func (s Scene) screen() int {
	if s.Kind == SceneAct {
		return s.Index - 1
	}

	return s.Index
}

/*
place finds an element on a screen by its number.
*/
func (s Screen) place(ref int) (Box, bool) {
	for _, p := range s.Places {
		if p.Ref == ref {
			return p.Box, true
		}
	}

	return Box{}, false
}

/*
Films reports whether a plan shows the product.
*/
func (p Plan) Films() bool {
	return slices.ContainsFunc(p.Scenes, func(s Scene) bool { return s.Kind == SceneAct || s.Kind == SceneLook })
}

/*
Check says everything that is wrong with a plan for a recording. One
without a recording is made of slides and clips alone.
*/
func (p Plan) Check(t Take) error {
	var wrong []string

	step := 0

	for i, s := range p.Scenes {
		var order string
		if step, order = s.follows(step, len(t.Acts)); order != "" {
			wrong = append(wrong, fmt.Sprintf("scene %d: %s", i+1, order))
			continue
		}

		for _, w := range s.wrong(t) {
			wrong = append(wrong, fmt.Sprintf("scene %d: %s", i+1, w))
		}
	}

	if step < len(t.Acts) {
		wrong = append(wrong, "the recording goes on after the last scene: "+unplayed(step+1, len(t.Acts)))
	}

	if n := len(p.Scenes); n == 0 || p.Scenes[n-1].Kind == SceneAct {
		wrong = append(wrong, "end with a scene that looks at the last screen, or with a slide")
	}

	if len(wrong) > 0 {
		return fmt.Errorf("%w: %s", ErrPlan, strings.Join(wrong, "; "))
	}

	return nil
}

/*
follows is the last action played once a scene of the product is over,
and what is wrong with its place after so many of all actions. It names
the actions that were left out, so that they can be added.
*/
func (s Scene) follows(played, all int) (int, string) {
	if all == 0 || (s.Kind != SceneAct && s.Kind != SceneLook) {
		return played, ""
	}

	/* An act plays one more; a look stays where the last one led. */
	due := played
	if s.Kind == SceneAct {
		due++
	}

	switch {
	case s.Index == due && due <= all:
		return due, ""
	case s.Index < 0 || s.Index > all:
		return played, fmt.Sprintf("there is no index %d, the last action is %d", s.Index, all)
	case s.Index < due:
		return played, fmt.Sprintf("action %d was already played, so the index of %q is %d or more here",
			due-1, s.Kind, due)
	case s.Kind == SceneAct:
		return s.Index, "before it, " + unplayed(due, s.Index-1)
	default:
		return s.Index, "before it, " + unplayed(played+1, s.Index)
	}
}

/*
unplayed asks for the scenes of actions a plan left out.
*/
func unplayed(from, to int) string {
	missing := make([]string, 0, to-from+1)
	for n := from; n <= to; n++ {
		missing = append(missing, fmt.Sprintf("action %d has no act scene, add one with index %d", n, n))
	}

	return strings.Join(missing, ", ")
}

/*
wrong is what is wrong with a scene by itself.
*/
func (s Scene) wrong(t Take) []string {
	switch s.Kind {
	case SceneClip, SceneHost:
		if s.Host == HostPanel {
			return append(s.checkWords(), s.Slide.check(s.Narration, len(t.Screens))...)
		}

		return s.checkWords()
	case SceneSlide:
		return append(s.checkWords(), s.Slide.check(s.Narration, len(t.Screens))...)
	case SceneAct, SceneLook:
	default:
		return []string{fmt.Sprintf("its kind is %q, %q or %q", SceneAct, SceneLook, SceneSlide)}
	}

	if len(t.Screens) == 0 {
		return []string{"nothing was recorded, so every scene is a slide"}
	}

	return s.check(t.under(s))
}

/*
checkWords refuses a scene that says nothing or too much.
*/
func (s Scene) checkWords() []string {
	said := strings.TrimSpace(s.Narration)
	if said == "" || len([]rune(said)) > MaxNarration {
		return []string{fmt.Sprintf("its narration has 1 to %d letters", MaxNarration)}
	}

	return nil
}

/*
check says what is wrong with a scene of the product on its screen.
*/
func (s Scene) check(on Screen) []string {
	wrong := s.checkWords()
	phrases := make([]string, 0, len(s.Highlights))

	for _, h := range s.Highlights {
		phrases = append(phrases, h.Phrase)

		if _, ok := on.place(h.Element); !ok {
			wrong = append(wrong, fmt.Sprintf("there is no element [%d] in view on screen %d, "+
				"leave this highlight out or use a number listed there", h.Element, s.screen()))
		}
	}

	return append(wrong, inOrder(s.Narration, phrases)...)
}

/*
Narration is everything a plan says, scene by scene.
*/
func (p Plan) Narration() []string {
	return slices.Collect(func(yield func(string) bool) {
		for _, s := range p.Scenes {
			if !yield(s.Narration) {
				return
			}
		}
	})
}
