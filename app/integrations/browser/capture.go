/*
|--------------------------------------------------------------------------
| Taking A Picture
|--------------------------------------------------------------------------
|
| A picture is the window as it stands, or the part around the elements
| that matter with some room left so it still reads as the product. Where
| the marked elements are is measured in the same moment, so an arrow
| drawn later points at what the picture shows.
|
*/

package browser

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
)

/*
The room left around the elements a picture is cut to, and the smallest
such picture, in CSS pixels.
*/
const (
	cropRoom      = 32
	minCropWidth  = 560
	minCropHeight = 240
)

/*
Box is an area in CSS pixels, from the top left of what holds it.
*/
type Box struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

/*
union is the smallest box around both.
*/
func (b Box) union(o Box) Box {
	x, y := min(b.X, o.X), min(b.Y, o.Y)

	return Box{
		X: x, Y: y, Width: max(b.X+b.Width, o.X+o.Width) - x, Height: max(b.Y+b.Height, o.Y+o.Height) - y,
	}
}

/*
Shot is a picture to take. Around cuts it to these elements, the whole
window when empty. Marked are the elements to measure. Pointing leaves
the mouse where the last step put it, for what shows only under it.
*/
type Shot struct {
	Around   []int
	Marked   []int
	Pointing bool
}

/*
Picture is a picture taken: the PNG, its size in CSS pixels, how many
picture pixels each is, and where each marked element is in it. A marked
element the picture does not show has no box.
*/
type Picture struct {
	PNG    []byte
	Width  float64
	Height float64
	Scale  float64
	Boxes  map[int]Box
}

/*
measure is an element's box in the window, cut to what is visible of it.
*/
const measure = `function (scroll) {
  const el = this.nodeType === 1 ? this : this.parentElement;
  if (!el || !el.isConnected) return null;
  if (scroll) {
    const r = el.getBoundingClientRect();
    if (r.top < 0 || r.left < 0 || r.bottom > innerHeight || r.right > innerWidth)
      el.scrollIntoView({ block: r.height > innerHeight ? "start" : "center", inline: "nearest", behavior: "instant" });
  }
  let r = el.getBoundingClientRect();
  if (this.nodeType === 3) {
    const range = document.createRange();
    range.selectNodeContents(this);
    r = range.getBoundingClientRect();
  }
  let [left, top, right, bottom] = [Math.max(r.left, 0), Math.max(r.top, 0),
    Math.min(r.right, innerWidth), Math.min(r.bottom, innerHeight)];
  for (let p = el.parentElement; p; p = p.parentElement) {
    if (getComputedStyle(p).overflow === "visible") continue;
    const c = p.getBoundingClientRect();
    left = Math.max(left, c.left); top = Math.max(top, c.top);
    right = Math.min(right, c.right); bottom = Math.min(bottom, c.bottom);
  }
  return right - left < 1 || bottom - top < 1 ? null : { x: left, y: top, width: right - left, height: bottom - top };
}`

/*
panel is the box of the largest filled panel inside an element that
covers the window, as the layer around a dialog does. It is null when
there is none.
*/
const panel = `function () {
  const root = this.nodeType === 1 ? this : this.parentElement, all = innerWidth * innerHeight;
  let best = null;
  for (const el of root.querySelectorAll("*")) {
    const fill = getComputedStyle(el).backgroundColor.match(/[\d.]+/g) || [];
    if (fill.length < 3 || (fill.length > 3 && +fill[3] < 0.9)) continue;
    const r = el.getBoundingClientRect(), x = Math.max(r.left, 0), y = Math.max(r.top, 0);
    const width = Math.min(r.right, innerWidth) - x, height = Math.min(r.bottom, innerHeight) - y;
    const area = width > 0 && height > 0 ? width * height : 0;
    if (area > all * 0.04 && area < all * 0.8 && (!best || area > best.width * best.height))
      best = { x, y, width, height };
  }
  return best;
}`

/*
boxOf measures an element in the window, nil when none of it shows.
*/
func (s *Session) boxOf(ctx context.Context, ref int, scroll bool) (*Box, error) {
	value, err := s.on(ctx, ref, measure, scroll)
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
shownBox is the area to cut a picture to for an element, nil when it
does not show: the panel inside one that covers the window.
*/
func (s *Session) shownBox(ctx context.Context, ref int) (*Box, error) {
	box, err := s.boxOf(ctx, ref, false)
	if err != nil || box == nil {
		return nil, err
	}

	if box.Width < float64(s.opts.Width)*0.95 || box.Height < float64(s.opts.Height)*0.95 {
		return box, nil
	}

	return s.panelOf(ctx, ref, *box)
}

/*
panelOf is the panel inside an element that covers the window, or all of
the element when it holds none.
*/
func (s *Session) panelOf(ctx context.Context, ref int, whole Box) (*Box, error) {
	value, err := s.on(ctx, ref, panel)
	if err != nil {
		return nil, err
	}

	var box *Box
	if err := json.Unmarshal(value, &box); err != nil {
		return nil, fmt.Errorf("measure the panel in [%d]: %w", ref, err)
	}

	if box == nil {
		return &whole, nil
	}

	return box, nil
}

/*
Capture takes the picture.
*/
func (s *Session) Capture(ctx context.Context, shot Shot) (Picture, error) {
	if err := s.compose(ctx, shot); err != nil {
		return Picture{}, err
	}

	frame, err := s.frame(ctx, shot.Around)
	if err != nil {
		return Picture{}, err
	}

	out := Picture{Width: frame.Width, Height: frame.Height, Scale: s.opts.Scale, Boxes: map[int]Box{}}

	for _, ref := range shot.Marked {
		box, err := s.boxOf(ctx, ref, false)
		if err != nil {
			return out, err
		}

		if box != nil && box.X < frame.X+frame.Width && box.Y < frame.Y+frame.Height &&
			box.X+box.Width > frame.X && box.Y+box.Height > frame.Y {
			box.X, box.Y = box.X-frame.X, box.Y-frame.Y
			out.Boxes[ref] = *box
		}
	}

	if out.PNG, err = s.shoot(ctx, frame); err != nil {
		return out, err
	}

	return out, nil
}

/*
shoot pictures an area of the window. Chrome counts from the top of the
page and not of the window, so what is scrolled past is added.
*/
func (s *Session) shoot(ctx context.Context, frame Box) ([]byte, error) {
	var past spot
	if err := s.evaluate(ctx, `({ x: scrollX, y: scrollY })`, &past); err != nil {
		return nil, err
	}

	var shown struct {
		Data string `json:"data"`
	}

	err := s.do(ctx, "Page.captureScreenshot", params{"format": "png", "clip": params{
		"x": frame.X + past.X, "y": frame.Y + past.Y, "width": frame.Width, "height": frame.Height, "scale": 1,
	}, "captureBeyondViewport": false}, &shown)
	if err != nil {
		return nil, err
	}

	png, err := base64.StdEncoding.DecodeString(shown.Data)
	if err != nil {
		return nil, fmt.Errorf("read the picture: %w", err)
	}

	return png, nil
}

/*
compose brings what matters into view and takes away what is only there
by accident: the mouse's highlight and the blinking caret.
*/
func (s *Session) compose(ctx context.Context, shot Shot) error {
	bring := shot.Around
	if len(bring) == 0 {
		bring = shot.Marked
	}

	for i := range bring {
		if _, err := s.boxOf(ctx, bring[len(bring)-1-i], true); err != nil {
			return err
		}
	}

	if !shot.Pointing {
		if err := s.mouse(ctx, "mouseMoved", spot{X: 1, Y: float64(s.opts.Height) - 1}); err != nil {
			return err
		}
	}

	err := s.evaluate(ctx, `(() => {
  if (document.getElementById("__still")) return;
  const style = document.createElement("style");
  style.id = "__still";
  style.textContent = "*{caret-color:transparent!important}";
  document.documentElement.append(style);
})()`, nil)
	if err != nil {
		return err
	}

	return s.settle(ctx)
}

/*
frame is the area of the window the picture shows, on whole pixels.
*/
func (s *Session) frame(ctx context.Context, around []int) (Box, error) {
	width, height := float64(s.opts.Width), float64(s.opts.Height)
	window := Box{Width: width, Height: height}

	var cut *Box

	for _, ref := range around {
		box, err := s.shownBox(ctx, ref)
		if err != nil {
			return window, err
		}

		/* One that is out of view cannot be shown; the others still can. */
		if box == nil {
			continue
		}

		if cut != nil {
			*box = cut.union(*box)
		}

		cut = box
	}

	if cut == nil {
		if len(around) > 0 {
			return window, fmt.Errorf("%w: none of %v shows", ErrNoElement, around)
		}

		return window, nil
	}

	x, w := spread(cut.X, cut.Width, minCropWidth, width)
	y, h := spread(cut.Y, cut.Height, minCropHeight, height)

	return Box{X: x, Y: y, Width: w, Height: h}, nil
}

/*
spread widens one side of a cut by the room around it, to at least the
smallest size, and keeps it inside the window.
*/
func spread(start, size, smallest, limit float64) (from, length float64) {
	length = min(max(size+2*cropRoom, smallest), limit)
	from = start + size/2 - length/2
	from = math.Floor(max(0, min(from, limit-length)))

	return from, math.Ceil(min(length, limit-from))
}
