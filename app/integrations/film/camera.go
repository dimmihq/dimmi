/*
|--------------------------------------------------------------------------
| The Camera
|--------------------------------------------------------------------------
|
| Where the camera goes is not asked of the model: it follows from what a
| scene points at and touches. It comes closer when that is small, keeps
| still while the next thing is already in the picture, and never cuts
| off what the viewer is told to look at. When captions lie over the
| product it keeps that above them, as far as the page goes on below.
|
*/

package film

/*
How close the camera may come, the room it leaves around what matters,
and how long it takes to get somewhere, in seconds.
*/
const (
	closest    = 1.5
	viewRoom   = 48
	travels    = 1.0
	firstWaits = 0.5
	/* A view up to this much wider than needed is good enough to stay in. */
	goodEnough = 1.2
)

/*
view is the part of the window in the picture: its top left corner and
its width. Its shape is always the film's.
*/
type view struct {
	x, y, width float64
}

/*
whole shows the whole window.
*/
func whole() view { return view{width: WindowWidth} }

/*
height is how high a view is.
*/
func (v view) height() float64 { return v.width * FilmedHeight / WindowWidth }

/*
holds reports whether an area is in the part of the view that shows, with
some room around it where the window has any. At the end of the window
there is nothing to move up.
*/
func (v view) holds(b Box, room, shows float64) bool {
	low := v.y + v.height()
	if low < FilmedHeight-0.5 {
		low = v.y + v.height()*shows
	}

	return max(b.X-room, 0) >= v.x-0.5 && max(b.Y-room, 0) >= v.y-0.5 &&
		min(b.X+b.Width+room, WindowWidth) <= v.x+v.width+0.5 &&
		min(b.Y+b.Height+room, FilmedHeight) <= low+0.5
}

/*
around is the closest view that holds an area in the part that shows.
*/
func around(b Box, shows float64) view {
	left, top := max(b.X-viewRoom, 0), max(b.Y-viewRoom, 0)
	right, bottom := min(b.X+b.Width+viewRoom, WindowWidth), min(b.Y+b.Height+viewRoom, FilmedHeight)

	width := max(right-left, (bottom-top)/shows*WindowWidth/FilmedHeight, WindowWidth/closest)
	if width > WindowWidth*0.92 {
		return whole()
	}

	v := view{width: width}
	v.x = min(max((left+right-width)/2, 0), WindowWidth-width)
	v.y = min(max((top+bottom-v.height()*shows)/2, 0), FilmedHeight-v.height())

	return v
}

/*
union is the smallest area around all of them.
*/
func union(list []Box) Box {
	out := list[0]
	for _, b := range list[1:] {
		x, y := min(out.X, b.X), min(out.Y, b.Y)
		out = Box{
			X: x, Y: y, Width: max(out.X+out.Width, b.X+b.Width) - x, Height: max(out.Y+out.Height, b.Y+b.Height) - y,
		}
	}

	return out
}

/*
shoot sends the camera to what a scene is about, and back to the whole
window for one that is about nothing in particular.
*/
func (c *cutter) shoot(s Scene, at float64, lights []spotlight) {
	var matters []Box
	for _, l := range lights {
		matters = append(matters, l.box)
	}

	if s.Kind == SceneAct {
		for _, b := range []*Box{c.take.Acts[s.Index-1].Box, c.take.Acts[s.Index-1].OntoBox} {
			if b != nil {
				matters = append(matters, *b)
			}
		}
	}

	next := whole()
	if len(matters) > 0 && !s.Wide {
		area, shows := union(matters), c.style.at(s.Host).shows()

		next = around(area, shows)
		if c.last.width < WindowWidth && c.last.width <= next.width*goodEnough &&
			c.last.holds(area, viewRoom/2, shows) {
			next = c.last
		}
	}

	c.out.shots = append(c.out.shots, shotAt{at: at, view: next})
	c.last = next
}

/*
camera is where the camera is at a moment.
*/
func (t Timeline) camera(now float64) view {
	v := whole()

	for i, s := range t.shots {
		from := s.at
		if i == 0 {
			from += firstWaits
		}

		if now <= from {
			break
		}

		k := smooth((now - from) / travels)
		v = view{x: v.x + (s.view.x-v.x)*k, y: v.y + (s.view.y-v.y)*k, width: v.width + (s.view.width-v.width)*k}
	}

	return v
}

/*
smooth starts and ends a movement without a jerk.
*/
func smooth(k float64) float64 {
	k = min(max(k, 0), 1)

	return k * k * k * (k*(6*k-15) + 10)
}
