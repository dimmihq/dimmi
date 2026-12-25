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
itself, such as a presenter who looks at the viewer.
*/
const (
	SceneAct   = "act"
	SceneLook  = "look"
	SceneSlide = "slide"
	SceneClip  = "clip"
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
the slide is shown when there is none.
*/
type Scene struct {
	Kind       string      `json:"kind"`
	Index      int         `json:"index"`
	Narration  string      `json:"narration"`
	Highlights []Highlight `json:"highlights"`
	Wide       bool        `json:"wide,omitempty"`
	Slide      *Slide      `json:"slide,omitempty"`
	OnCamera   bool        `json:"on_camera,omitempty"`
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
		if s.Kind == SceneAct {
			step++
		}

		for _, w := range s.wrong(t, step) {
			wrong = append(wrong, fmt.Sprintf("scene %d: %s", i+1, w))
		}
	}

	if step != len(t.Acts) {
		wrong = append(wrong, fmt.Sprintf("the recording has %d steps and the plan plays %d", len(t.Acts), step))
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
wrong is what is wrong with a scene that comes after so many steps of a
recording, its own among them.
*/
func (s Scene) wrong(t Take, step int) []string {
	switch s.Kind {
	case SceneClip:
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

	if s.Index != step || step > len(t.Acts) {
		return []string{fmt.Sprintf("a scene of kind %q here has index %d, and there are %d steps",
			s.Kind, step, len(t.Acts))}
	}

	return s.check(t.Screens[s.screen()])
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
			wrong = append(wrong, fmt.Sprintf("there is no element [%d] in view on screen %d", h.Element, s.screen()))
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
