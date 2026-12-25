/*
|--------------------------------------------------------------------------
| The Hand On The Mouse
|--------------------------------------------------------------------------
|
| A session normally moves the mouse and types through Chrome, at once
| and without a trace. A session that is being filmed has a hand: a
| pointer that travels across the screen the way a person's does, and
| keys that go down one at a time, so what a viewer sees is a person at
| work.
|
*/

package browser

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"time"
)

/*
Hand moves the real mouse of the screen a session is on, in the window's
CSS pixels.
*/
type Hand interface {
	/*
		Move takes the pointer to a point and returns once it is there.
	*/
	Move(ctx context.Context, x, y float64) error

	/*
		Press holds the button down.
	*/
	Press(ctx context.Context) error

	/*
		Release lets the button go.
	*/
	Release(ctx context.Context) error
}

/*
How long the hand rests on something before it presses, how long it
holds something before it drags it and over a place before it lets go,
and the time between two keys.
*/
const (
	restFor   = 220 * time.Millisecond
	pressFor  = 60 * time.Millisecond
	gripFor   = 250 * time.Millisecond
	hoverFor  = 400 * time.Millisecond
	keyEvery  = 60 * time.Millisecond
	fieldRest = 300 * time.Millisecond

	scrollEvery = 16 * time.Millisecond

	dragSteps = 24
	dragPull  = 14
	dragEvery = 16 * time.Millisecond
	dropRest  = 150 * time.Millisecond
)

/*
pause waits, unless the session is not being filmed.
*/
func (s *Session) pause(ctx context.Context, d time.Duration) error {
	if s.opts.Hand == nil {
		return nil
	}

	return s.wait(ctx, d)
}

/*
wait waits, filmed or not.
*/
func (s *Session) wait(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return fmt.Errorf("wait: %w", ctx.Err())
	case <-s.clock.After(d):
		return nil
	}
}

/*
move takes the mouse to a point.
*/
func (s *Session) move(ctx context.Context, at spot) error {
	if s.opts.Hand == nil {
		return s.mouse(ctx, "mouseMoved", at)
	}

	if err := s.opts.Hand.Move(ctx, at.X, at.Y); err != nil {
		return fmt.Errorf("move the mouse: %w", err)
	}

	return nil
}

/*
pressDown presses the button at a point.
*/
func (s *Session) pressDown(ctx context.Context, at spot) error {
	if s.opts.Hand == nil {
		return s.mouse(ctx, "mousePressed", at)
	}

	if err := s.opts.Hand.Press(ctx); err != nil {
		return fmt.Errorf("press the mouse: %w", err)
	}

	return nil
}

/*
letGo releases it.
*/
func (s *Session) letGo(ctx context.Context, at spot) error {
	if s.opts.Hand == nil {
		return s.mouse(ctx, "mouseReleased", at)
	}

	if err := s.opts.Hand.Release(ctx); err != nil {
		return fmt.Errorf("release the mouse: %w", err)
	}

	return nil
}

/*
clickAt moves to a point and clicks there.
*/
func (s *Session) clickAt(ctx context.Context, at spot) error {
	if err := s.move(ctx, at); err != nil {
		return err
	}

	if err := s.pause(ctx, restFor); err != nil {
		return err
	}

	s.acted(false)

	if err := s.pressDown(ctx, at); err != nil {
		return err
	}

	if err := s.pause(ctx, pressFor); err != nil {
		return err
	}

	if err := s.letGo(ctx, at); err != nil {
		return err
	}

	s.acted(true)

	return nil
}

/*
acted tells whoever films the session that a step takes effect now, or
that it is done.
*/
func (s *Session) acted(done bool) {
	if s.opts.Acts != nil {
		s.opts.Acts(done)
	}
}

/*
Answered is how long ago the page last changed.
*/
func (s *Session) Answered(ctx context.Context) (time.Duration, error) {
	var ms float64

	err := s.evaluate(ctx, `performance.now() - (window.__settledAt || performance.now())`, &ms)

	return time.Duration(ms * float64(time.Millisecond)), err
}

/*
BoxOf is where an element is on the screen, nil when it cannot be seen.
*/
func (s *Session) BoxOf(ctx context.Context, ref int) (*Box, error) {
	value, err := s.on(ctx, ref, measure, false)
	if err != nil {
		return nil, err
	}

	var box *Box
	if err := json.Unmarshal(value, &box); err != nil {
		return nil, fmt.Errorf("measure [%d]: %w", ref, err)
	}

	return box, nil
}

/*
Scroll turns the page's wheel by a part of the window, a little at a
time when somebody watches. Way is "up", or down for anything else.
*/
func (s *Session) Scroll(ctx context.Context, way string) error {
	const turns = 30

	by := float64(s.opts.Height) * 0.7 / turns
	if way == "up" {
		by = -by
	}

	s.acted(false)

	for range turns {
		err := s.do(ctx, "Input.dispatchMouseEvent", params{
			"type": "mouseWheel", "x": s.opts.Width / 2, "y": s.opts.Height / 2, "deltaX": 0, "deltaY": by,
		}, nil)
		if err != nil {
			return err
		}

		if err := s.pause(ctx, scrollEvery); err != nil {
			return err
		}
	}

	s.acted(true)

	return s.settle(ctx)
}

/*
raise scrolls gently until an element is around the middle of the window,
when it is lower than it may be or out of sight, and waits until the page
rests. What is at the end of a page that scrolls gets some empty room
below it in the page's own color, or it could not come up. A menu stays
where it is: many close when the page moves.
*/
const raise = `async function (low) {
  const el = this.nodeType === 1 ? this : this.parentElement;
  if (!el || !el.isConnected || el.closest("[role=menu], [role=listbox], [role=tooltip], [popover]")) return false;
  const first = el.getBoundingClientRect();
  if (first.width === 0 || first.height === 0) return false;
  const end = Math.min(first.bottom, first.top + first.height / 2 + 60);
  if (first.top >= 0 && end <= low) return false;
  let box = el.parentElement;
  const moves = (n) => n.scrollHeight > n.clientHeight + 1 && /auto|scroll/.test(getComputedStyle(n).overflowY);
  while (box && !moves(box) && getComputedStyle(box).position !== "fixed") box = box.parentElement;
  const page = document.scrollingElement;
  if (!box) box = page.scrollHeight > page.clientHeight + 1 ? page : null;
  if (box && (box === page || moves(box))) {
    const more = end - low + 16 - (box.scrollHeight - box.clientHeight - box.scrollTop);
    if (more > 0) {
      const tall = box.scrollHeight * 0.8;
      box.style.paddingBottom = parseFloat(getComputedStyle(box).paddingBottom) + more + "px";
      let under = el;
      const clear = (n) =>
        /^rgba\(.*, 0\)$/.test(getComputedStyle(n).backgroundColor) || n.clientWidth < innerWidth * 0.6 ||
        n.offsetHeight < tall;
      while (under && clear(under)) under = under.parentElement;
      if (under && box === page) box.style.backgroundColor = getComputedStyle(under).backgroundColor;
    }
  }
  el.scrollIntoView({ block: "center", inline: "nearest", behavior: "smooth" });
  let last = first.top, rested = 0;
  for (let i = 0; i < 90 && rested < 8; i++) {
    await new Promise((done) => requestAnimationFrame(done));
    const top = el.getBoundingClientRect().top;
    rested = Math.abs(top - last) < 0.5 ? rested + 1 : 0;
    last = top;
  }
  return Math.abs(last - first.top) > 2;
}`

/*
Raise scrolls an element up that is further down than low, in CSS pixels,
or out of sight, and reports whether the page moved.
*/
func (s *Session) Raise(ctx context.Context, ref int, low float64) (bool, error) {
	value, err := s.on(ctx, ref, raise, low)

	return string(value) == "true", err
}

/*
where is an element's middle as it is now, without scrolling to it.
*/
const where = `function () {
  const r = (this.nodeType === 1 ? this : this.parentElement).getBoundingClientRect();
  const top = Math.max(r.top, 0), bottom = Math.min(r.bottom, innerHeight);
  return { x: r.left + r.width / 2, y: (top + bottom) / 2, gone: bottom - top < 2 || r.width < 2 };
}`

/*
Drag picks an element up and drops it on another. What lies over the
element does not stop it: cards are often under a link of their own size.
*/
func (s *Session) Drag(ctx context.Context, from, onto int) error {
	at, err := s.spotOf(ctx, from)
	if errors.Is(err, ErrCovered) {
		at, err = s.middleOf(ctx, from)
	}

	if err != nil {
		return err
	}

	to, err := s.dropOf(ctx, onto)
	if errors.Is(err, ErrNoElement) {
		return fmt.Errorf("%w: [%d] is not on the screen together with [%d]", ErrNoElement, onto, from)
	}

	if err != nil {
		return err
	}

	if err := s.carry(ctx, at, to); err != nil {
		return err
	}

	return s.settle(ctx)
}

/*
dropAt finds where to let go of something over an element. What is
dropped on the name of a column belongs into the column, which starts
right under its name; most boards take nothing on the name itself.
*/
const dropAt = `function () {
  const at = (` + where + `).call(this);
  const el = this.nodeType === 1 ? this : this.parentElement;
  const name = el.closest("h1,h2,h3,h4,h5,h6,[role=heading]");
  const under = name ? name.getBoundingClientRect().bottom + 44 : 0;
  if (name && !el.closest("[draggable=true]") && under < innerHeight - 4) at.y = under;
  return at;
}`

/*
middleOf finds the middle of what shows of an element, whatever is in
front of it.
*/
func (s *Session) middleOf(ctx context.Context, ref int) (spot, error) {
	return s.pointOf(ctx, ref, where)
}

/*
dropOf finds where to let go of something over an element.
*/
func (s *Session) dropOf(ctx context.Context, ref int) (spot, error) {
	return s.pointOf(ctx, ref, dropAt)
}

/*
pointOf asks the page for a point of an element.
*/
func (s *Session) pointOf(ctx context.Context, ref int, script string) (spot, error) {
	var at spot

	raw, err := s.on(ctx, ref, script)
	if err != nil {
		return at, err
	}

	if err := json.Unmarshal(raw, &at); err != nil {
		return at, fmt.Errorf("find [%d]: %w", ref, err)
	}

	if at.Gone {
		return at, fmt.Errorf("%w: [%d]", ErrNoElement, ref)
	}

	return at, nil
}

/*
carry holds the button from one point to another. Products start a drag
only after the mouse moved a little, so it is pulled first.
*/
func (s *Session) carry(ctx context.Context, from, to spot) error {
	if err := s.move(ctx, from); err != nil {
		return err
	}

	if err := s.pause(ctx, restFor); err != nil {
		return err
	}

	s.acted(false)

	if err := s.pressDown(ctx, from); err != nil {
		return err
	}

	path := []spot{{X: from.X + dragPull, Y: from.Y + dragPull/2}}
	if s.opts.Hand == nil {
		for i := range dragSteps {
			k := float64(i+1) / dragSteps
			path = append(path, spot{X: from.X + (to.X-from.X)*k, Y: from.Y + (to.Y-from.Y)*k})
		}
	}

	if err := s.pause(ctx, gripFor); err != nil {
		return err
	}

	for _, at := range append(path, to) {
		if err := s.move(ctx, at); err != nil {
			return err
		}

		if err := s.wait(ctx, dragEvery); err != nil {
			return err
		}
	}

	if err := s.settleOver(ctx, to); err != nil {
		return err
	}

	if err := s.letGo(ctx, to); err != nil {
		return err
	}

	s.acted(true)

	return nil
}

/*
settleOver stays over the place something is dropped, moving a little: what
lies there makes room first, and a page only sees where something is
while it moves.
*/
func (s *Session) settleOver(ctx context.Context, at spot) error {
	if err := s.pause(ctx, hoverFor-dropRest); err != nil {
		return err
	}

	for _, by := range []float64{2, 0} {
		if err := s.move(ctx, spot{X: at.X + by, Y: at.Y + by}); err != nil {
			return err
		}

		if err := s.wait(ctx, dropRest); err != nil {
			return err
		}
	}

	return nil
}

/*
enter types into the field that has the focus: as fast as it goes, or
key by key when somebody watches.
*/
func (s *Session) enter(ctx context.Context, text string) error {
	if s.opts.Hand == nil {
		return s.write(ctx, []rune(text))
	}

	if err := s.pause(ctx, fieldRest); err != nil {
		return err
	}

	for _, key := range text {
		if err := s.write(ctx, []rune{key}); err != nil {
			return err
		}

		if err := s.pause(ctx, keyEvery); err != nil {
			return err
		}
	}

	s.acted(true)

	return nil
}

/*
Place is an element on the screen: its number, what it is, the words
people see on it and where.
*/
type Place struct {
	Ref    int    `json:"ref"`
	Target Target `json:"target"`
	Reads  string `json:"reads,omitempty"`
	Box    Box    `json:"box"`
}

/*
Screen is the window as it stands: the page as text, and where each
thing the text names is.
*/
type Screen struct {
	View   View    `json:"view"`
	Places []Place `json:"places"`
}

/*
numbered finds the number each line of a page's text starts with.
*/
var numbered = regexp.MustCompile(`(?m)^\s*\[(\d+)\]`)

/*
refs are the numbers of the elements the text names, in its order.
*/
func (v View) refs() []int {
	found := numbered.FindAllStringSubmatch(v.Outline, -1)
	out := make([]int, 0, len(found))

	for _, m := range found {
		if n, err := strconv.Atoi(m[1]); err == nil {
			out = append(out, n)
		}
	}

	return out
}

/*
Screen reads the page together with the places of what is visible on it.
*/
func (s *Session) Screen(ctx context.Context) (Screen, error) {
	view, err := s.Read(ctx, 0)
	if err != nil {
		return Screen{}, err
	}

	out := Screen{View: view}

	for _, ref := range view.refs() {
		box, err := s.BoxOf(ctx, ref)
		if ctx.Err() != nil {
			return out, err
		}

		if err != nil || box == nil {
			continue
		}

		covered, err := s.on(ctx, ref, hidden)
		if err != nil || string(covered) == "true" {
			continue
		}

		facts, err := s.Facts(ctx, ref)
		if err != nil {
			continue
		}

		out.Places = append(out.Places, Place{
			Ref: ref, Target: s.refs.targets[ref], Reads: cmp.Or(facts.Holds, facts.Reads), Box: *box,
		})
	}

	return out, nil
}
