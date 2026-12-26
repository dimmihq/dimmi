/*
|--------------------------------------------------------------------------
| What Is On
|--------------------------------------------------------------------------
|
| At any moment a video shows the product, a slide or a clip that was made
| elsewhere, such as a presenter who speaks. One melts into the next. This
| is the part of the timeline that knows which is on, and how a frame of
| it is drawn.
|
*/

package film

import (
	stdimage "image"
	"math"
)

/*
How long one thing takes to melt into the next, how long a part of a
slide waits for the one before and takes to come in, in seconds, and how
far it rises on its way.
*/
const (
	melts     = 0.35
	partWaits = 0.12
	partTakes = 0.5
	partRises = 26
)

/*
showing is what is on from a moment until the next one begins. A scene of
the product has neither slide nor clip.
*/
type showing struct {
	from        float64
	kind        string
	slide, clip int
	comesIn     []float64
	/* Where the host is, empty when they are not seen. */
	host string
	/* When a panel comes in beside them, and when the camera comes closer to them. Zero is never. */
	moves, nears float64
}

/*
product reports whether it is the recording that is on.
*/
func (s showing) product() bool { return s.kind != SceneSlide && s.kind != SceneClip }

/*
Show is what a frame shows besides the product: a slide by its number and
how far in its parts are, or a clip by its scene and the number of its
picture. Both are -1 for the product itself.
*/
type Show struct {
	Slide int
	Clip  int
	Frame int
	/* Whether the host is beside it, which leaves it less room. */
	Beside bool
	/* Whether it is a panel beside the host. */
	Panel bool

	parts [mostPoints + 1]float64
}

/*
Product reports whether the recording is shown.
*/
func (s Show) Product() bool { return s.Slide < 0 && s.Clip < 0 }

/*
at is what is seen of it at a moment.
*/
func (s showing) at(now float64) Show {
	out := Show{Slide: s.slide, Clip: s.clip, Beside: s.host == HostBeside, Panel: s.host == HostPanel}
	if s.clip >= 0 {
		out.Frame = max(int(math.Round((now-s.from)*Rate)), 0)
	}

	for i, from := range s.comesIn {
		out.parts[i] = smooth((now - from) / partTakes)
	}

	return out
}

/*
on is what is shown at a moment, what it melts from, and how far that is:
one when nothing is left of what was before.
*/
func (t Timeline) on(now float64) (is, was Show, k float64) {
	i := t.showing(now)
	is, was, k = t.shows[i].at(now), Show{Slide: -1, Clip: -1}, 1

	if i == 0 {
		return is, was, k
	}

	if t.shows[i].host == HostFull && t.shows[i-1].host != "" {
		/* What was beside the host stays there as they grow over it. */
		return t.shows[i-1].at(t.shows[i].from), was, 1
	}

	if now-t.shows[i].from < melts && t.shows[i].melts(t.shows[i-1]) {
		was, k = t.shows[i-1].at(t.shows[i].from), smooth((now-t.shows[i].from)/melts)
		was.Frame = max(was.Frame-1, 0)
	}

	return is, was, k
}

/*
melts reports whether what is on comes in over what was on before. Two
scenes of the product are one picture, and a host who is seen in both
moves from one place to the other.
*/
func (s showing) melts(before showing) bool {
	if s.host != before.host {
		return s.host == "" || before.host == ""
	}

	return !s.product() || !before.product()
}

/*
showing is the number of what is on at a moment.
*/
func (t Timeline) showing(now float64) int {
	i := 0
	for i < len(t.shows)-1 && now >= t.shows[i+1].from {
		i++
	}

	return i
}

/*
slide adds a scene that shows a slide. The product waits where it is.
*/
func (c *cutter) slide(s Scene, l Line, lead, tail float64) {
	started, said := c.now, c.now+lead
	c.out.shows = append(c.out.shows, showing{
		from: started, kind: s.Kind, slide: c.slides, clip: -1, comesIn: s.Slide.comesIn(s.Narration, l, started, said),
		host: s.Host,
	})
	c.slides++

	c.out.Said = append(c.out.Said, said)
	c.elsewhere(lead + l.Seconds + tail)
	c.caption(captions(s.Narration, l, said), s.Host, false)
}

/*
clip adds a scene that shows a clip from its first picture on. The clip
says the line itself, so nothing waits before it.
*/
func (c *cutter) clip(s Scene, number int, l Line, tail float64) {
	c.out.shows = append(c.out.shows, showing{from: c.now, kind: s.Kind, slide: -1, clip: number})
	c.out.Said = append(c.out.Said, c.now)

	c.caption(captions(s.Narration, l, c.now), "", true)
	c.elsewhere(l.Seconds + tail)
}

/*
elsewhere holds the recording while something else is on.
*/
func (c *cutter) elsewhere(lasts float64) {
	at := 0.0

	if n := len(c.out.pieces); n > 0 {
		at = c.out.pieces[n-1].ends()
	} else if len(c.take.Screens) > 0 {
		at = c.seconds(c.take.Screens[0].At)
	}

	c.add(true, lasts, at, 0)
	c.away = true
}

/*
Pictures are the ones a moment names: the recording's, the one that it
blends from, those of a clip that is on or was, and those of the host.
*/
type Pictures struct {
	Product, Under *Picture
	Clip, Before   *Picture

	Host, HostBefore *Picture
	HostWas          *Picture
}

/*
Draw makes the frame of a moment from the pictures it names.
*/
func (b *Brush) Draw(m Moment, p Pictures) *Picture {
	out := b.staged(m, p, tableau{m.On, p.Clip, m.Host, p.host(m.Host)})
	if m.melted < 1 {
		blend(out.Pix, b.staged(m, p, tableau{m.Was, p.Before, m.HostWas, p.HostWas}).Pix, m.melted)
	}

	if m.caption >= 0 && m.caption < len(b.captions) {
		over(out, b.captions[m.caption], 0, 1)
	}

	return out
}

/*
scene draws one of the things that are on.
*/
func (b *Brush) scene(m Moment, s Show, p Pictures, clip *Picture) *Picture {
	switch {
	case s.Panel:
		return b.slide(s)
	case s.Slide >= 0 && (s.Beside || b.style.Staging == StagingFront):
		on := b.alone
		if s.Beside {
			on = b.beside
		}

		out, at := on.back.clone(), on.panel
		place(out, scaled(b.slide(s), whole(), at.width, at.height), at)

		return out
	case s.Slide >= 0:
		return b.slide(s)
	case s.Clip >= 0:
		return clip.clone()
	default:
		on := b.alone
		if s.Beside {
			on = b.beside
		}

		return b.product(m, on, p.Product, p.Under)
	}
}

/*
slide draws a slide with the parts that are in.
*/
func (b *Brush) slide(s Show) *Picture {
	out := b.slideBack
	if s.Panel {
		out = b.panelBack
	}

	out = out.clone()

	for i, part := range b.slides[s.Slide] {
		if k := s.parts[i]; k > 0 {
			over(out, part, int(math.Round((1-k)*partRises)), k)
		}
	}

	return out
}

/*
over lays a painted page on the video, moved down by a few rows and
partly seen through.
*/
func over(out *Picture, page *stdimage.RGBA, down int, k float64) {
	strength := int(math.Round(k * 256))

	for y := page.Rect.Min.Y; y < min(page.Rect.Max.Y, out.Height-down); y++ {
		src, dst := page.Pix[page.PixOffset(page.Rect.Min.X, y):], out.Pix[(y+down)*out.Width*3:]

		for x := range page.Rect.Dx() {
			a := int(src[x*4+3]) * strength >> 8
			if a == 0 {
				continue
			}

			for i := range 3 {
				/* A painted page holds its colors multiplied by how solid they are. */
				v := int(src[x*4+i])*strength>>8 + int(dst[x*3+i])*(255-a)/255
				dst[x*3+i] = byte(min(v, 255)) //nolint:gosec // In range.
			}
		}
	}
}
