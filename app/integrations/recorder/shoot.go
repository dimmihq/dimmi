/*
|--------------------------------------------------------------------------
| Filming
|--------------------------------------------------------------------------
|
| The way to do the thing is known before the camera runs: a practice run
| found it. Filming walks the same steps once more at a pace a viewer can
| follow, waits until the page has answered each one, and writes down
| what was on the screen in between.
|
*/

package recorder

import (
	"bufio"
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/process"

	"github.com/dimmihq/dimmi/app/integrations/browser"
	"github.com/dimmihq/dimmi/app/integrations/film"
)

/*
ErrLost means the product did not show what the next step is taken on.
*/
var ErrLost = errors.New("recorder: a step could not be repeated")

/*
How long the film runs before the first step, between two and after the
last one, the file it is kept in, and the height in CSS pixels from which
part of something is enough to point at. A screen is still when two looks
at it, stillFor apart, are the same; one that never is, such as a page
with a clock on it, is taken as it stands after stillReads looks.
*/
const (
	leadIn     = 900 * time.Millisecond
	between    = 500 * time.Millisecond
	leadOut    = 1200 * time.Millisecond
	filmed     = "take.mkv"
	tallEnough = 80
	stillFor   = 150 * time.Millisecond
	stillReads = 8
)

/*
shooting is one take while it is made.
*/
type shooting struct {
	stage *stage
	clock clock.Clock
	page  *browser.Session
	acts  func(done bool)
	take  film.Take
}

/*
shoot films the steps and leaves the film in the stage's directory.
*/
func (s *stage) shoot(ctx context.Context, in film.Shoot) (film.Take, error) {
	w := &shooting{stage: s, clock: s.clock}

	if err := w.open(ctx, in); err != nil {
		return w.take, err
	}
	defer w.page.Close(ctx)

	cut, err := s.screen.Film(ctx, film.FilmedHeight, film.Rate, filmed)
	if err != nil {
		return w.take, err
	}

	walked := w.walk(ctx, in.Steps)
	w.take.Ended = w.clock.Now()
	ended := cut()

	if err := cmp.Or(walked, ended); err != nil {
		return w.take, err
	}

	if err := w.restore(ctx, in.Undo); err != nil {
		w.take.Unrestored = err.Error()
	}

	w.take.Trace = s.screen.Pointer.Traces()
	w.take.Frames, err = frames(ctx, s.run, s.scratch.Path(filmed))

	return w.take, err
}

/*
restore takes the steps that put the product back, which nobody sees.
*/
func (w *shooting) restore(ctx context.Context, steps []film.Step) error {
	for i, step := range steps {
		ref, err := w.find(ctx, step.Target)
		if err != nil {
			return fmt.Errorf("step %d back: %w", i+1, err)
		}

		onto, err := w.find(ctx, step.Onto)
		if err != nil {
			return fmt.Errorf("step %d back: %w", i+1, err)
		}

		if err := w.perform(ctx, step, ref, onto); err != nil {
			return fmt.Errorf("step %d back: %w", i+1, err)
		}

		if _, err := w.page.Answered(ctx); err != nil {
			return err
		}
	}

	return nil
}

/*
open brings the browser to where the film starts, signed in and settled.
*/
func (w *shooting) open(ctx context.Context, in film.Shoot) error {
	var err error

	w.page, err = w.stage.launcher.Open(ctx, browser.Options{
		Hosts: in.Hosts, Width: film.WindowWidth, Height: film.WindowHeight, Scale: film.Scale, Locale: in.Locale,
		TimeZone: in.TimeZone, Hand: w.stage.screen.Pointer, Acts: w.acted,
	})
	if err != nil {
		return err
	}

	if in.Changes {
		w.page.Careful()
	} else {
		w.page.ReadOnly()
	}

	err = w.page.Restore(ctx, in.SignedIn)
	if err == nil {
		err = w.page.Goto(ctx, in.Start)
	}

	if err != nil {
		w.page.Close(ctx)

		return err
	}

	seen, err := w.page.Screen(ctx)
	if err != nil {
		w.page.Close(ctx)

		return err
	}

	x, y := restAt(seen.Places)

	return w.stage.screen.Pointer.Put(x, y)
}

/*
restAt is where the pointer waits at the start: near the middle, but on
nothing that has a tooltip or lights up under it.
*/
func restAt(places []browser.Place) (x, y float64) {
	const (
		middleX, middleY = 720, 480
		step             = 40
		room             = 12
	)

	x, y = film.WindowWidth-room, film.FilmedHeight-room
	nearest := math.Inf(1)

	for atY := float64(step); atY < film.FilmedHeight; atY += step {
		for atX := float64(step); atX < film.WindowWidth; atX += step {
			away := math.Hypot(atX-middleX, atY-middleY)
			taken := slices.ContainsFunc(places, func(p browser.Place) bool {
				/* What fills much of the window only holds the rest. */
				return p.Box.Width*p.Box.Height < film.WindowWidth*film.FilmedHeight/8 &&
					atX > p.Box.X-room && atX < p.Box.X+p.Box.Width+room &&
					atY > p.Box.Y-room && atY < p.Box.Y+p.Box.Height+room
			})

			if away < nearest && !taken {
				x, y, nearest = atX, atY, away
			}
		}
	}

	return x, y
}

/*
acted passes on what the browser says about the step at hand.
*/
func (w *shooting) acted(done bool) {
	if w.acts != nil {
		w.acts(done)
	}
}

/*
walk takes the steps and notes every screen.
*/
func (w *shooting) walk(ctx context.Context, steps []film.Step) error {
	if err := w.rest(ctx, leadIn); err != nil {
		return err
	}

	if err := w.note(ctx); err != nil {
		return err
	}

	for i, step := range steps {
		if err := w.rest(ctx, between); err != nil {
			return err
		}

		if err := w.act(ctx, step); err != nil {
			return fmt.Errorf("step %d: %w", i+1, err)
		}

		if err := w.note(ctx); err != nil {
			return err
		}
	}

	return w.rest(ctx, leadOut)
}

/*
rest lets the film run on.
*/
func (w *shooting) rest(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return fmt.Errorf("film: %w", ctx.Err())
	case <-w.clock.After(d):
		return nil
	}
}

/*
cutOff reports whether the lower edge of the film cuts so much of
something off that it cannot be pointed at.
*/
func cutOff(b film.Box) bool {
	return film.FilmedHeight-b.Y < min(b.Height, tallEnough)*0.8
}

/*
note writes down the screen.
*/
func (w *shooting) note(ctx context.Context) error {
	seen, err := w.look(ctx)
	if err != nil {
		return err
	}

	w.take.Screens = append(w.take.Screens, seen)

	return nil
}

/*
look reads the screen once nothing on it moves: a row that still slides
into its place would be pointed at where it was. The moment is taken
first, for reading a page changes nothing on it.
*/
func (w *shooting) look(ctx context.Context) (film.Screen, error) {
	var last film.Screen

	for range stillReads {
		at := w.clock.Now()

		seen, err := w.page.Screen(ctx)
		if err != nil {
			return last, err
		}

		still := slices.Equal(seen.Places, last.Places)
		last = film.Screen{At: at, Screen: seen}

		if still {
			break
		}

		if err := w.rest(ctx, stillFor); err != nil {
			return last, err
		}
	}

	last.Places = slices.DeleteFunc(last.Places, func(p browser.Place) bool { return cutOff(p.Box) })

	return last, nil
}

/*
act takes one step. The moment a step first takes effect and the last
one it is done are noted by the browser, since typing is a click first.
*/
func (w *shooting) act(ctx context.Context, step film.Step) error {
	out := film.Act{Step: step}

	ref, err := w.raise(ctx, step, &out)
	if err != nil {
		return err
	}

	out.From = w.clock.Now()

	onto, err := w.find(ctx, step.Onto)
	if err != nil {
		return err
	}

	w.acts = func(done bool) {
		now := w.clock.Now()
		if done {
			out.Done = now

			return
		}

		if out.Effect.IsZero() {
			out.Effect = now
			out.Box, out.OntoBox = w.box(ctx, ref), w.box(ctx, onto)
		}
	}

	err = w.perform(ctx, step, ref, onto)
	w.acts = nil

	if err != nil {
		return err
	}

	since, err := w.page.Answered(ctx)
	if err != nil {
		return err
	}

	out.Settled = w.clock.Now().Add(-since)
	if out.Settled.Before(out.Done) {
		out.Settled = out.Done
	}

	w.take.Acts = append(w.take.Acts, out)

	return nil
}

/*
raise finds the element a step is about and scrolls it up when captions
could cover it, which the video shows. An element that is dragged stays,
so that where it is dropped does not leave the window.
*/
func (w *shooting) raise(ctx context.Context, step film.Step, out *film.Act) (int, error) {
	ref, err := w.find(ctx, step.Target)
	if err != nil || ref == 0 || step.Do == film.DoDrag {
		return ref, err
	}

	from := w.clock.Now()

	moved, err := w.page.Raise(ctx, ref, film.LowFrom)
	if err != nil || !moved {
		return ref, err
	}

	seen, err := w.look(ctx)
	if err != nil {
		return ref, err
	}

	out.Raising, out.Raised = from, &seen

	return w.find(ctx, step.Target)
}

/*
perform does what the step says.
*/
func (w *shooting) perform(ctx context.Context, step film.Step, ref, onto int) error {
	switch step.Do {
	case film.DoOpen:
		return w.page.Goto(ctx, step.Address)
	case film.DoClick:
		return w.page.Click(ctx, ref)
	case film.DoType:
		return w.page.Type(ctx, ref, step.Text)
	case film.DoPoint:
		return w.page.Hover(ctx, ref)
	case film.DoDrag:
		return w.page.Drag(ctx, ref, onto)
	case film.DoChoose:
		err := w.page.Choose(ctx, ref, step.Text)
		if errors.Is(err, browser.ErrNoChoice) {
			return fmt.Errorf("%w: %w", ErrLost, err)
		}

		return err
	case film.DoPress:
		return w.page.Press(ctx, step.Key)
	case film.DoScroll:
		return w.page.Scroll(ctx, step.Key)
	default:
		return fmt.Errorf("%w: it says %q", ErrLost, step.Do)
	}
}

/*
find is the element a step names, zero when it names none.
*/
func (w *shooting) find(ctx context.Context, t *browser.Target) (int, error) {
	if t == nil {
		return 0, nil
	}

	ref, err := w.page.Find(ctx, *t)
	if err == nil && ref == 0 {
		err = fmt.Errorf("%w: there is no %s %q on the page", ErrLost, t.Role, t.Name)
	}

	return ref, err
}

/*
box is where an element is now, nil for none.
*/
func (w *shooting) box(ctx context.Context, ref int) *browser.Box {
	if ref == 0 {
		return nil
	}

	box, err := w.page.BoxOf(ctx, ref)
	if err != nil {
		return nil
	}

	return box
}

/*
frames reads when each picture of a film was taken.
*/
func frames(ctx context.Context, run *process.Process, path string) ([]time.Time, error) {
	out, err := run.Run(ctx, process.Cmd{Name: "ffprobe", Args: []string{
		"-v", "error", "-select_streams", "v", "-show_entries", "packet=pts_time", "-of", "csv=p=0", path,
	}})
	if err != nil {
		return nil, fmt.Errorf("read the film: %w", err)
	}

	var at []time.Time

	lines := bufio.NewScanner(strings.NewReader(string(out.Stdout)))
	for lines.Scan() {
		seconds, err := strconv.ParseFloat(strings.TrimRight(lines.Text(), ", "), 64)
		if err != nil {
			continue
		}

		whole, part := math.Modf(seconds)
		at = append(at, time.Unix(int64(whole), int64(part*float64(time.Second))))
	}

	if len(at) == 0 {
		return nil, fmt.Errorf("%w: the camera took no pictures", ErrLost)
	}

	slices.SortFunc(at, time.Time.Compare)

	return at, nil
}

/*
stills cuts a picture of every screen out of the film, for a model to
look at before the video is planned and for a person who checks it. The
film is read once: it is long, and reading it takes most of the time.
*/
func (s *stage) stills(ctx context.Context, t film.Take) error {
	numbers := make([]int, 0, len(t.Screens))

	for _, seen := range t.Screens {
		number, _ := slices.BinarySearchFunc(t.Frames, seen.At, time.Time.Compare)
		numbers = append(numbers, max(number-1, 0))
	}

	wanted := slices.Compact(slices.Sorted(slices.Values(numbers)))

	picks := make([]string, 0, len(wanted))
	for _, n := range wanted {
		picks = append(picks, fmt.Sprintf(`eq(n\,%d)`, n))
	}

	_, err := s.run.Run(ctx, process.Cmd{Name: s.programs.Film, Args: []string{
		"-y", "-v", "error", "-i", s.scratch.Path(filmed), "-vf",
		fmt.Sprintf("select=%s,scale=%d:-1", strings.Join(picks, "+"), film.WindowWidth),
		"-fps_mode", "passthrough", "-frames:v", strconv.Itoa(len(wanted)), "-q:v", "3", "-start_number", "0",
		s.scratch.Path(pickedFiles),
	}})
	if err != nil {
		return fmt.Errorf("cut the stills out of the film: %w", err)
	}

	for i, n := range numbers {
		at, _ := slices.BinarySearch(wanted, n)

		picture, err := s.scratch.Read(fmt.Sprintf(pickedFiles, at))
		if err == nil {
			err = s.scratch.Write(stillName(i), picture)
		}

		if err != nil {
			return fmt.Errorf("keep a still: %w", err)
		}
	}

	return nil
}

/*
pickedFiles are the pictures cut out of a film, by their order in it.
*/
const pickedFiles = "picked-%03d.jpg"
