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
lookOver asks the helper of a tour, once, whether its route shows what
the video is about. It returns nil for a task and when it was asked.
*/
func (r *rehearsal) lookOver(steps []products.Step) error {
	if r.row.Kind == videos.KindGuide || r.looked {
		return nil
	}

	r.looked = true

	again := ""
	if twice := clickedTwice(steps); twice != "" {
		again = " You clicked " + twice + " more than once: go there once, and see all of it while you are there."
	}

	return fmt.Errorf("%w: look over the route before it is filmed.\n%sThe video must show: %s\n"+
		"Go through what it must show, one thing after the other. Each must be on the screen after one of these "+
		"steps, and what is behind a button must have been opened.%s When something is missing, out of order or "+
		"there twice, call open_page and take the whole route again, better. When it is all there, call end_video "+
		"again", errBadArguments, routeOf(steps), r.row.Request, again)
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
