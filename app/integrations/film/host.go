/*
|--------------------------------------------------------------------------
| The Host
|--------------------------------------------------------------------------
|
| A host is a presenter who never leaves the picture. They fill it while
| they speak to the viewer, and move to a card at its side while the
| product is shown next to them. Their footage runs through the whole
| video in one or more reels, made after the narration, since only then is
| it known when they say what and where they look.
|
*/

package film

import (
	"math"
	"slices"
)

/*
How long the host takes from the whole picture to the card and back, how
far the shadow of a moving host reaches in pixels and how dark it is, and
the shortest reel, in seconds.
*/
const (
	hostMoves   = 0.9
	shadowReach = 36
	shadowDark  = 0.22
	reelLeast   = 4.0
)

/*
Beat is a line the host says in a reel, in seconds from its start, and
whether they look at the viewer or at their work.
*/
type Beat struct {
	From, Until float64
	Text        string
	ToViewer    bool
}

/*
Reel is a stretch of a video that one piece of the host's footage covers.
*/
type Reel struct {
	From, Until float64
	Beats       []Beat
}

/*
hosting is where a frame shows the host: how far they are on their way to
the card, from 0 to 1, the reel and its picture, and what that melts from.
Reel and Before are -1 for none.
*/
type hosting struct {
	Reel, Frame   int
	Before, Ended int

	aside  float64
	melted float64
}

/*
Hosted reports whether a plan has a host.
*/
func (p Plan) Hosted() bool {
	return slices.ContainsFunc(p.Scenes, func(s Scene) bool { return s.Kind == SceneHost })
}

/*
For fits a style to a plan: a host needs room beside the product.
*/
func (s Style) For(p Plan) Style {
	s.hosted = p.Hosted()

	return s
}

/*
hostCard is where the host is beside the product, and hostedPanel where
the product is then.
*/
func (s Style) hostCard() panel {
	return panel{x: 48, y: s.hostedPanel().y, width: 460, height: 754, radius: 16}
}

func (s Style) hostedPanel() panel {
	const height = 754

	/* Captions under the product need the room that is theirs without a host. */
	top := (Height - height) / 2
	if s.Captions == CaptionsBelow {
		top = (captionsTop - height) / 2
	}

	return panel{x: 532, y: top, width: 1340, height: height, radius: 16}
}

/*
host adds a scene in which the host fills the picture. What was beside
them waits.
*/
func (c *cutter) host(s Scene, l Line, lead, tail float64) {
	said := c.now + lead
	c.out.shows = append(c.out.shows, showing{from: c.now, kind: s.Kind, slide: -1, clip: -1})
	c.out.Said = append(c.out.Said, said)

	list := captions(s.Narration, l, said)
	for i := range list {
		list[i].Over = true
	}

	c.out.Captions = append(c.out.Captions, list...)
	c.elsewhere(lead + l.Seconds + tail)
}

/*
Reels divides a video into stretches of the host's footage, none longer
than most seconds. A new one starts with a scene, if it can with one in
which the host is small.
*/
func (t Timeline) Reels(p Plan, lines []Line, most float64) []Reel {
	var out []Reel

	for from := 0.0; from < t.Length; {
		until := t.Length
		if until-from > most {
			until = t.changes(from, most)
		}

		reel := Reel{From: from, Until: until}

		for i, said := range t.Said {
			if said >= from && said < until {
				reel.Beats = append(reel.Beats, Beat{
					From: said - from, Until: said - from + lines[i].Seconds, Text: p.Scenes[i].Narration,
					ToViewer: p.Scenes[i].Kind == SceneHost,
				})
			}
		}

		out = append(out, reel)
		from = until
	}

	return out
}

/*
changes is where a reel that starts at a moment makes way for the next.
*/
func (t Timeline) changes(from, most float64) float64 {
	best, small := from+most, false

	for _, s := range t.shows {
		if s.from < from+reelLeast || s.from > from+most || t.Length-s.from < reelLeast {
			continue
		}

		if beside := s.kind != SceneHost; beside || !small {
			best, small = s.from, beside
		}
	}

	return best
}

/*
With returns the timeline with the host's footage in it, by the moments
its reels start at.
*/
func (t Timeline) With(reels []float64) Timeline {
	t.reels = reels

	return t
}

/*
hosting is where the host is at a moment.
*/
func (t Timeline) hosting(now float64) hosting {
	out := hosting{Reel: -1, Before: -1, melted: 1}
	if len(t.reels) == 0 {
		return out
	}

	out.Reel = max(t.reel(now), 0)
	from := t.reels[out.Reel]
	out.Frame = max(int(math.Round((now-from)*Rate)), 0)

	if past := now - from; out.Reel > 0 && past < melts {
		out.Before, out.melted = out.Reel-1, smooth(past/melts)
		out.Ended = max(int(math.Round((from-t.reels[out.Before])*Rate))-1, 0)
	}

	i := t.showing(now)
	if t.shows[i].kind != SceneHost {
		out.aside = 1
	}

	if i > 0 && (t.shows[i].kind == SceneHost) != (t.shows[i-1].kind == SceneHost) {
		k := smooth((now - t.shows[i].from) / hostMoves)
		out.aside = out.aside*k + (1-out.aside)*(1-k)
	}

	return out
}

/*
reel is the number of the one that runs at a moment.
*/
func (t Timeline) reel(now float64) int {
	i, found := slices.BinarySearch(t.reels, now)
	if found {
		return i
	}

	return i - 1
}

/*
frame is where the host is on their way to the card, in parts of a pixel.
*/
func (h hosting) frame(card panel) (area Box, radius float64) {
	k := h.aside
	between := func(from, to int) float64 { return float64(from)*(1-k) + float64(to)*k }

	return Box{
		X: between(0, card.x), Y: between(0, card.y),
		Width: between(Width, card.width), Height: between(Height, card.height),
	}, card.radius * min(k*4, 1)
}

/*
hosted puts the host into a frame, which is nil while they fill it.
*/
func (b *Brush) hosted(frame *Picture, h hosting, p Pictures) *Picture {
	footage := p.Host
	if p.HostBefore != nil && h.melted < 1 {
		footage = footage.clone()
		blend(footage.Pix, p.HostBefore.Pix, h.melted)
	}

	if frame == nil {
		return footage.clone()
	}

	b.present(frame, footage, h)

	return frame
}

/*
present draws the host over what is beside them.
*/
func (b *Brush) present(out, footage *Picture, h hosting) {
	area, radius := h.frame(b.card)
	shape := rounded{
		x: area.X + area.Width/2, y: area.Y + area.Height/2,
		halfWidth: area.Width / 2, halfHeight: area.Height / 2, radius: radius,
	}
	left, top := int(math.Floor(area.X)), int(math.Floor(area.Y))
	right := min(int(math.Ceil(area.X+area.Width)), out.Width)
	bottom := min(int(math.Ceil(area.Y+area.Height)), out.Height)
	picture := cropped(footage, area, left, top, right-left, bottom-top)

	/* The card at rest has its shadow painted behind it. */
	if h.aside < 1 {
		shade(out, shape)
	}

	round := int(math.Ceil(radius)) + 1

	for y := top; y < bottom; y++ {
		src := picture.Pix[(y-top)*picture.Width*3:][:picture.Width*3]
		dst := out.Pix[(y*out.Width+left)*3:][:picture.Width*3]
		edge := 1

		if y < top+round || y >= bottom-round {
			edge = round
		}

		copy(dst[edge*3:len(dst)-edge*3], src[edge*3:])

		for i := range edge {
			for _, x := range [2]int{i, picture.Width - 1 - i} {
				k := cover(shape.edge(float64(left+x)+0.5, float64(y)+0.5))
				px := dst[x*3:][:3]
				blendPixel(px, src[x*3:][:3], k)
			}
		}
	}
}

/*
blendPixel lays a pixel over another.
*/
func blendPixel(dst, src []byte, k float64) {
	for i, v := range src {
		dst[i] = byte(float64(dst[i])*(1-k) + float64(v)*k + 0.5)
	}
}

/*
shade darkens what is close around a shape, the more the closer.
*/
func shade(out *Picture, shape rounded) {
	left, right := int(shape.x-shape.halfWidth)-shadowReach, int(shape.x+shape.halfWidth)+shadowReach
	top, bottom := int(shape.y-shape.halfHeight)-shadowReach, int(shape.y+shape.halfHeight)+shadowReach
	inner := int(shape.radius) + 1

	for y := max(top, 0); y < min(bottom, out.Height); y++ {
		row := out.Pix[y*out.Width*3:][:out.Width*3]
		across := y >= top+shadowReach+inner && y < bottom-shadowReach-inner

		for x := max(left, 0); x < min(right, out.Width); x++ {
			/* The middle of a row is under the shape. */
			if across && x == left+shadowReach+inner {
				x = max(x, right-shadowReach-inner)
			}

			d := shape.edge(float64(x)+0.5, float64(y)+0.5)
			if d <= -1 || d >= shadowReach {
				continue
			}

			far := 1 - max(d, 0)/shadowReach
			for i, v := range row[x*3 : x*3+3] {
				row[x*3+i] = byte(float64(v)*(1-shadowDark*far*far) + 0.5)
			}
		}
	}
}

/*
cropped fills an area with the middle of a picture, and returns the part
of that which starts at a pixel and has a size.
*/
func cropped(src *Picture, area Box, left, top, width, height int) *Picture {
	per := min(float64(src.Width)/area.Width, float64(src.Height)/area.Height)
	fromX := (float64(src.Width)-area.Width*per)/2 + (float64(left)-area.X)*per
	fromY := (float64(src.Height)-area.Height*per)/2 + (float64(top)-area.Y)*per

	return resampled(src, tapsFor(width, fromX, float64(width)*per, src.Width),
		tapsFor(height, fromY, float64(height)*per, src.Height))
}
