package film

import (
	"math"
	"slices"
)

/*
How long pictures blend at a cut, how far apart two moments of the film
must be to need it, and how long highlights and clicks take, in seconds.
Two highlights within lightsNear CSS pixels are close by.
*/
const (
	blends     = 0.2
	sameMoment = 0.12
	lightsUp   = 0.3
	lightsOut  = 0.25
	lightsNear = 80
	lightMoves = 0.45
	clickShows = 0.5
	clickDips  = 0.14
)

/*
Moment is everything one frame of the video shows. Picture is the number
of the film's picture in it, and Under the one it is blending from, -1
for none. On is what is shown, and Was what it still melts from. Two
frames with the same moment look the same.
*/
type Moment struct {
	Picture int
	Under   int
	On, Was Show

	Host, HostWas hosting

	melted  float64
	blend   float64
	view    view
	light   Box
	dim     float64
	click   float64
	press   float64
	x, y    float64
	caption int
}

/*
Frames is how many frames the video has.
*/
func (t Timeline) Frames() int { return int(math.Ceil(t.Length * Rate)) }

/*
Moment is what a frame shows, counted from zero.
*/
func (t Timeline) Moment(frame int) Moment {
	now := float64(frame) / Rate
	m := Moment{Picture: -1, Under: -1, blend: 1, click: -1}
	m.caption = slices.IndexFunc(t.Captions, func(c Caption) bool { return now >= c.From && now < c.Until })

	m.On, m.Was, m.melted = t.on(now)

	m.Host, m.HostWas = t.hosting(now)
	if !m.shows(m.On, m.Host) && (m.melted == 1 || !m.shows(m.Was, m.HostWas)) {
		return m
	}

	i, at := t.at(now)
	m.Picture, m.view = t.picture(at), t.camera(now)

	if i > 0 && m.melted == 1 && now-t.pieces[i].from < blends {
		if before := t.pieces[i-1].ends(); math.Abs(before-t.pieces[i].a) > sameMoment {
			m.Under, m.blend = t.picture(before), smooth((now-t.pieces[i].from)/blends)
		}
	}

	m.light, m.dim = t.light(now)
	m.click, m.press = t.pressing(now)
	m.x, m.y = t.pointer(at)

	return m
}

/*
shows reports whether the recording is seen: a host who fills the picture
covers it.
*/
func (m Moment) shows(s Show, h hosting) bool { return s.Product() && !h.fills() }

/*
Poster is the moment a page shows before anyone plays the video: its
start, or the first slide once its title is in.
*/
func (t Timeline) Poster() float64 {
	if len(t.shows) > 0 && t.shows[0].slide >= 0 {
		return min(partWaits+partTakes+0.1, t.Length)
	}

	return min(0.3, t.Length)
}

/*
picture is the number of the picture the film shows at a moment.
*/
func (t Timeline) picture(at float64) int {
	i, _ := slices.BinarySearch(t.frames, at+0.004)

	return max(i-1, 0)
}

/*
pointer is where the mouse was at a moment of the film.
*/
func (t Timeline) pointer(at float64) (x, y float64) {
	if len(t.trace) == 0 {
		return WindowWidth / 2, FilmedHeight / 2
	}

	i, _ := slices.BinarySearchFunc(t.trace, at, func(p trail, at float64) int {
		if p.at < at {
			return -1
		}

		return 1
	})
	i = min(max(i, 1), len(t.trace)-1)
	if len(t.trace) == 1 {
		return t.trace[0].x, t.trace[0].y
	}

	a, b := t.trace[i-1], t.trace[i]
	k := 1.0
	/* Two places far apart in time are a rest and then a new movement. */
	if b.at-a.at < 0.05 {
		k = min(max((at-a.at)/(b.at-a.at), 0), 1)
	} else if at < b.at {
		k = 0
	}

	return a.x + (b.x-a.x)*k, a.y + (b.y-a.y)*k
}

/*
light is the element pointed at and how strongly. A highlight that
follows another at once moves there when it is close by. From further
away it goes out before the next comes up: a frame that flies across the
window points at whatever it passes.
*/
func (t Timeline) light(now float64) (Box, float64) {
	for i, l := range t.lights {
		follows := i > 0 && l.from-t.lights[i-1].until < 0.01
		followed := i+1 < len(t.lights) && t.lights[i+1].from-l.until < 0.01

		fades := l.until
		if followed {
			fades -= lightsOut
		}

		if now < l.from || now >= fades+lightsOut {
			continue
		}

		dim, box := 1.0, l.box
		if follows && closeBy(t.lights[i-1].box, l.box) {
			box = between(t.lights[i-1].box, l.box, smooth((now-l.from)/lightMoves))
		} else {
			dim = smooth((now - l.from) / lightsUp)
		}

		if !followed || !closeBy(l.box, t.lights[i+1].box) {
			dim = min(dim, 1-smooth((now-fades)/lightsOut))
		}

		return box, dim
	}

	return Box{}, 0
}

/*
closeBy reports whether a highlight may move from one box to another.
*/
func closeBy(a, b Box) bool {
	across := max(b.X-a.X-a.Width, a.X-b.X-b.Width, 0)
	down := max(b.Y-a.Y-a.Height, a.Y-b.Y-b.Height, 0)

	return math.Hypot(across, down) < lightsNear
}

/*
between is a box on its way to another.
*/
func between(a, b Box, k float64) Box {
	return Box{
		X: a.X + (b.X-a.X)*k, Y: a.Y + (b.Y-a.Y)*k,
		Width: a.Width + (b.Width-a.Width)*k, Height: a.Height + (b.Height-a.Height)*k,
	}
}

/*
pressing is how far along the ring around a click is, -1 for none, and
how far the pointer is pushed down.
*/
func (t Timeline) pressing(now float64) (ring, down float64) {
	ring = -1

	for _, c := range t.clicks {
		if past := now - c; past >= 0 && past < clickShows {
			ring = past / clickShows
		}

		down = max(down, 1-math.Abs(now-c)/clickDips)
	}

	for _, h := range t.holds {
		if now >= h[0] && now < h[1] {
			down = 1
		}
	}

	return ring, down
}
