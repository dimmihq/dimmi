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
The kinds of scene: one plays a step, the other holds a screen still.
*/
const (
	SceneAct  = "act"
	SceneLook = "look"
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
*/
type Scene struct {
	Kind       string      `json:"kind"`
	Index      int         `json:"index"`
	Narration  string      `json:"narration"`
	Highlights []Highlight `json:"highlights"`
	Wide       bool        `json:"wide,omitempty"`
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
Check says everything that is wrong with a plan for a recording.
*/
func (p Plan) Check(t Take) error {
	var wrong []string

	step := 0

	for i, s := range p.Scenes {
		say := func(format string, args ...any) {
			wrong = append(wrong, fmt.Sprintf("scene %d: ", i+1)+fmt.Sprintf(format, args...))
		}

		if s.Kind == SceneAct {
			step++
		}

		if s.Kind != SceneAct && s.Kind != SceneLook {
			say("its kind is %q or %q", SceneAct, SceneLook)

			continue
		}

		if s.Index != step || step > len(t.Acts) {
			say("a scene of kind %q here has index %d, and there are %d steps", s.Kind, step, len(t.Acts))

			continue
		}

		for _, w := range s.check(t.Screens[s.screen()]) {
			say("%s", w)
		}
	}

	if step != len(t.Acts) {
		wrong = append(wrong, fmt.Sprintf("the recording has %d steps and the plan plays %d", len(t.Acts), step))
	}

	if n := len(p.Scenes); n == 0 || p.Scenes[n-1].Kind != SceneLook {
		wrong = append(wrong, "end with a scene that looks at the last screen")
	}

	if len(wrong) > 0 {
		return fmt.Errorf("%w: %s", ErrPlan, strings.Join(wrong, "; "))
	}

	return nil
}

/*
check says what is wrong with one scene on its screen.
*/
func (s Scene) check(on Screen) []string {
	var wrong []string

	said := strings.TrimSpace(s.Narration)
	if said == "" || len([]rune(said)) > MaxNarration {
		wrong = append(wrong, fmt.Sprintf("its narration has 1 to %d letters", MaxNarration))
	}

	after := 0

	for _, h := range s.Highlights {
		at := -1
		if h.Phrase != "" {
			at = strings.Index(s.Narration[after:], h.Phrase)
		}

		switch {
		case h.Phrase == "" || !strings.Contains(s.Narration, h.Phrase):
			wrong = append(wrong, fmt.Sprintf("%q is not in its narration, letter for letter", h.Phrase))
		case at < 0:
			wrong = append(wrong, fmt.Sprintf("put %q in the order it is said", h.Phrase))
		default:
			after += at
		}

		if _, ok := on.place(h.Element); !ok {
			wrong = append(wrong, fmt.Sprintf("there is no element [%d] in view on screen %d", h.Element, s.screen()))
		}
	}

	return wrong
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
