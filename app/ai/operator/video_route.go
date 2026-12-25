/*
|--------------------------------------------------------------------------
| The Route of a Tour
|--------------------------------------------------------------------------
|
| A video that teaches a task ends when the task is done. A tour has no
| such end: a helper can wander between two tabs and stop before it showed
| what the video is about. So its route is held against the request once,
| before it is filmed.
|
*/

package operator

import (
	"fmt"
	"strings"

	"github.com/dimmihq/dimmi/app/actions/products"
	"github.com/dimmihq/dimmi/app/actions/videos"
	"github.com/dimmihq/dimmi/app/integrations/film"
)

/*
routeOf is a route in words, a step on each line.
*/
func routeOf(steps []products.Step) string {
	var out strings.Builder
	for i, st := range steps {
		fmt.Fprintf(&out, "%d. %s\n", i+1, stepInWords(st))
	}

	return out.String()
}

/*
maxLooks is how often a tour's route is sent back before it is filmed as
it is.
*/
const maxLooks = 3

/*
shownAt is one thing a tour must show, and the step that brings it onto
the screen: 0 for the page it starts on, below 0 when none does.
*/
type shownAt struct {
	What string `json:"what"`
	Step int    `json:"step"`
}

/*
lookOver sends the route of a tour back while something the video must
show is not in it, or it goes somewhere twice. It returns nil for a task.
*/
func (r *rehearsal) lookOver(steps []products.Step, shows []shownAt) error {
	if r.row.Kind == videos.KindGuide || r.looks == maxLooks {
		return nil
	}

	wrong := lacking(steps, shows, len(sentences(r.row.Request)))
	if len(wrong) == 0 {
		return nil
	}

	r.looks++

	return fmt.Errorf("%w: this route is not filmed yet: %s.\n0. the page you opened last\n%sThe video must show: %s\n"+
		"Call open_page and take the whole route again, better. When only the list in shows was missing or wrong, "+
		"call end_video again with it", errBadArguments, strings.Join(wrong, "; "), routeOf(steps), r.row.Request)
}

/*
lacking is what a tour's route falls short of. Each sentence of a request
asks for something, so a shorter list left one of them out.
*/
func lacking(steps []products.Step, shows []shownAt, asked int) []string {
	var wrong []string

	if len(shows) == 0 {
		wrong = append(wrong, "list in shows each thing the video must show, with the step that brings it up")
	}

	if n := len(shows); n > 0 && n < asked {
		wrong = append(wrong, fmt.Sprintf("shows lists %d of what the video must show, and that has %d sentences: go "+
			"through them one by one, and do what each asks for", n, asked))
	}

	for _, s := range shows {
		if s.Step < 0 {
			wrong = append(wrong, fmt.Sprintf("no step shows %q", truncate(s.What, 80)))
		}
	}

	if twice := clickedTwice(steps); twice != "" {
		wrong = append(wrong, "it clicks "+twice+" more than once: go there once, and see all of it then")
	}

	return wrong
}

/*
straight leaves out a rest of the mouse on what is clicked right after:
the narrator would have to say something about the same thing twice.
*/
func straight(steps []products.Step) []products.Step {
	out := make([]products.Step, 0, len(steps))

	for i, st := range steps {
		if st.Do == film.DoPoint && i+1 < len(steps) && steps[i+1].Do == film.DoClick &&
			st.Target != nil && steps[i+1].Target != nil && *st.Target == *steps[i+1].Target {
			continue
		}

		out = append(out, st)
	}

	return out
}

/*
clickedTwice names the first thing a route clicks more than once.
*/
func clickedTwice(steps []products.Step) string {
	been := map[string]bool{}

	for _, st := range steps {
		if st.Do != film.DoClick || st.Target == nil {
			continue
		}

		name := st.Target.Role + " " + st.Target.Name
		if been[name] {
			return seen(*st.Target, st.Label)
		}

		been[name] = true
	}

	return ""
}
