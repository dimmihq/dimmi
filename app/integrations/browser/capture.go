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
	"slices"
)

/*
The room left around the elements a picture is cut to, and the smallest
such picture, in CSS pixels. A picture wider than widestCrop times its
height would be a strip an article shows too small to read. One of
panelWidth that is tall is a panel, whole without the page beside it.
*/
const (
	cropRoom      = 32
	minCropWidth  = 560
	minCropHeight = 240
	panelWidth    = 320
	widestCrop    = 2.4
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
holds reports whether a point is in the box.
*/
func (b Box) holds(x, y float64) bool {
	return x >= b.X && y >= b.Y && x <= b.X+b.Width && y <= b.Y+b.Height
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
element the picture does not show has no box. Elements are where what a
person could point at is: the buttons, links, fields, pictures and texts.
*/
type Picture struct {
	PNG    []byte
	Width  float64
	Height float64
	Scale  float64
	Boxes  map[int]Box

	Elements []Box
}

/*
measure is an element's box in the window, cut to what is visible of it.
*/
const measure = `function (scroll) {
  const el = this.nodeType === 1 ? this : this.parentElement;
  if (!el || !el.isConnected) return null;
  if (scroll) {
    const r = el.getBoundingClientRect();
    let [top, bottom] = [0, innerHeight];
    for (let p = el.parentElement; p; p = p.parentElement) {
      if (!/auto|scroll/.test(getComputedStyle(p).overflowY)) continue;
      const c = p.getBoundingClientRect();
      top = Math.max(top, c.top); bottom = Math.min(bottom, c.bottom);
    }
    const front = document.elementFromPoint(r.left + r.width / 2, r.top + 2);
    const bar = front && !el.contains(front) && !front.contains(el) && front.getBoundingClientRect().height < 120 &&
      r.height < 120 && r.top < innerHeight / 3;
    if (bar || r.top < top - 1 || r.left < 0 || r.bottom > bottom + 1 || r.right > innerWidth)
      el.scrollIntoView({
        block: r.height > bottom - top ? "start" : "center", inline: "nearest", behavior: "instant",
      });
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
hidden reports whether a layer much larger than the element, such as an
open dialog or what dims the page under one, covers most of it.
*/
const hidden = `function () {
  const el = this.nodeType === 1 ? this : this.parentElement;
  const root = el.getRootNode(), r = el.getBoundingClientRect();
  return [[0.5, 0.5], [0.1, 0.5], [0.9, 0.5], [0.5, 0.2], [0.5, 0.8]].filter(([fx, fy]) => {
    const x = r.left + r.width * fx, y = r.top + r.height * fy;
    let front = (root.elementFromPoint ? root : document).elementFromPoint(x, y);
    if (!front || el.contains(front) || front.contains(el)) return false;
    while (front.parentElement && !front.parentElement.contains(el)) front = front.parentElement;
    const layer = front.getBoundingClientRect();
    return layer.width * layer.height > r.width * r.height * 4;
  }).length > 2;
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
areaOf measures an element in the window, nil when none of it shows.
*/
func (s *Session) areaOf(ctx context.Context, ref int, scroll bool) (*Box, error) {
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
markedBox measures an element a reader can see, nil when none of it
shows or something lies over it.
*/
func (s *Session) markedBox(ctx context.Context, ref int) (*Box, error) {
	box, err := s.areaOf(ctx, ref, false)
	if err != nil || box == nil {
		return nil, err
	}

	value, err := s.on(ctx, ref, hidden)
	if err != nil {
		return nil, err
	}

	if string(value) == "true" {
		return nil, nil
	}

	return box, nil
}

/*
shownBox is the area to cut a picture to for an element, nil when it
does not show: the panel inside one that covers the window.
*/
func (s *Session) shownBox(ctx context.Context, ref int) (*Box, error) {
	box, err := s.areaOf(ctx, ref, false)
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
		box, err := s.markedBox(ctx, ref)
		if err != nil {
			return out, err
		}

		if box != nil && frame.holds(box.X+box.Width/2, box.Y+box.Height/2) {
			box.X, box.Y = box.X-frame.X, box.Y-frame.Y
			out.Boxes[ref] = *box
		}
	}

	if out.Elements, err = s.elements(ctx, frame); err != nil {
		return out, err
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
	/* The last one brought into view stays there: what is marked, then what the picture is cut to. */
	bring := slices.Concat(shot.Marked, shot.Around)

	for i := range bring {
		if _, err := s.areaOf(ctx, bring[len(bring)-1-i], true); err != nil {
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
backdrop reports whether an area lies on the layer that dims the page
under a dialog: just outside each of its sides is a layer that covers the
window, with nothing of the page in front of it.
*/
const backdrop = `((x, y, width, height) => {
  const sides = [[x - 6, y + height / 2], [x + width + 6, y + height / 2], [x + width / 2, y - 6],
    [x + width / 2, y + height + 6]].filter(([a, b]) => a > 0 && b > 0 && a < innerWidth && b < innerHeight);
  const dims = (el) => {
    const fill = (getComputedStyle(el).backgroundColor.match(/[\d.]+/g) || []).map(Number);
    return fill.length === 4 && fill[3] > 0.05 && fill[3] < 1;
  };
  const covers = (el) => {
    const r = el.getBoundingClientRect();
    return r.width >= innerWidth * 0.95 && r.height >= innerHeight * 0.95;
  };
  const dimmed = ([a, b]) => {
    for (const el of document.elementsFromPoint(a, b)) {
      if (!covers(el)) return false;
      if (dims(el)) return true;
    }
    return false;
  };
  return sides.length > 1 && sides.every(dimmed);
})`

/*
overBackdrop reports whether an area is a dialog over a dimmed page.
*/
func (s *Session) overBackdrop(ctx context.Context, area Box) (bool, error) {
	var over bool

	err := s.evaluate(ctx, fmt.Sprintf("%s(%f, %f, %f, %f)", backdrop, area.X, area.Y, area.Width, area.Height), &over)

	return over, err
}

/*
holder is the box of the smallest element around the first that holds a
whole area, when it is not much larger: a picture cut to a panel's tabs
and buttons would slice through the words between them.
*/
const holder = `function (x, y, width, height) {
  let el = this.nodeType === 1 ? this : this.parentElement;
  for (; el && el !== document.body; el = el.parentElement) {
    const r = el.getBoundingClientRect();
    if (r.left > x + 1 || r.top > y + 1 || r.right < x + width - 1 || r.bottom < y + height - 1) continue;
    const left = Math.max(r.left, 0), top = Math.max(r.top, 0);
    const box = { x: left, y: top, width: Math.min(r.right, innerWidth) - left,
      height: Math.min(r.bottom, innerHeight) - top };
    return box.width * box.height <= width * height * 2 ? box : null;
  }
  return null;
}`

/*
surrounding is the panel an area made of several elements lies in, or
the area itself when nothing close holds it.
*/
func (s *Session) surrounding(ctx context.Context, first int, area Box) (*Box, error) {
	value, err := s.on(ctx, first, holder, area.X, area.Y, area.Width, area.Height)
	if err != nil {
		return nil, err
	}

	var box *Box
	if err := json.Unmarshal(value, &box); err != nil {
		return nil, fmt.Errorf("measure what holds [%d]: %w", first, err)
	}

	if box == nil {
		return &area, nil
	}

	return box, nil
}

/*
area is what the elements of a picture take up together, the panel they
lie in when one holds them closely. It is nil for the whole window.
*/
func (s *Session) area(ctx context.Context, around []int) (*Box, error) {
	var cut *Box

	for _, ref := range around {
		box, err := s.shownBox(ctx, ref)
		if err != nil {
			return nil, err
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

	if cut == nil && len(around) > 0 {
		return nil, fmt.Errorf("%w: none of %v shows", ErrNoElement, around)
	}

	if len(around) > 1 {
		return s.surrounding(ctx, around[0], *cut)
	}

	return cut, nil
}

/*
frame is the area of the window the picture shows, on whole pixels.
*/
func (s *Session) frame(ctx context.Context, around []int) (Box, error) {
	width, height := float64(s.opts.Width), float64(s.opts.Height)
	window := Box{Width: width, Height: height}

	cut, err := s.area(ctx, around)
	if err != nil || cut == nil {
		return window, err
	}

	over, err := s.overBackdrop(ctx, *cut)
	if err != nil {
		return window, err
	}

	if over {
		x, y := math.Ceil(cut.X), math.Ceil(cut.Y)

		return Box{
			X: x, Y: y, Width: math.Floor(cut.X + cut.Width - x), Height: math.Floor(cut.Y + cut.Height - y),
		}, nil
	}

	/* A tall panel is a picture of its own: widening it would slice through the page beside it. */
	narrowest := float64(minCropWidth)
	if cut.Width >= panelWidth && cut.Height >= 2*minCropHeight {
		narrowest = 0
	}

	x, w := spread(cut.X, cut.Width, narrowest, width)
	y, h := spread(cut.Y, cut.Height, max(minCropHeight, w/widestCrop), height)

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
