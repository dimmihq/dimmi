/*
|--------------------------------------------------------------------------
| The Host
|--------------------------------------------------------------------------
|
| A host is a presenter who takes part in the whole video: they fill the
| picture while they speak to the viewer, and are somewhere in it while
| the product is shown. Where that is, is a staging. Their footage is made
| after the narration, since only then is it known when they say what.
|
*/

package film

import (
	"math"
	"slices"
)

/*
The stagings. At a desk the host is seen from two sides, is beside the
product for a while and leaves the picture to it when there is more to
see. In the others they never leave: beside it, cut out in front of it,
or small in its corner.
*/
const (
	StagingDesk   = "desk"
	StagingBeside = "beside"
	StagingFront  = "front"
	StagingCorner = "corner"
)

/*
Stagings are all of them, the default first.
*/
func Stagings() []string { return []string{StagingDesk, StagingBeside, StagingFront, StagingCorner} }

/*
Where a host is in a scene. Nowhere is empty.
*/
const (
	HostFull   = "full"
	HostBeside = "beside"
	HostFront  = "front"
	HostCorner = "corner"
)

/*
How long the host takes from one place to another, in seconds, how far
the shadow around them reaches in pixels and how dark it is.
*/
const (
	hostMoves   = 0.9
	shadowReach = 36
	shadowDark  = 0.22
)

/*
How many scenes in a row the host of a desk is beside the product, and
how many seconds they are seen in one video at most, about, before the
product has the picture to itself.
*/
const (
	besideMost = 2
	seenMost   = 30.0
	aroundLine = pause + early*3
)

/*
hosting is where a frame shows the host: on their way from one place to
another and how far, the reel and its picture, and what that melts from.
Reel and Before are -1 for none.
*/
type hosting struct {
	Reel, Frame   int
	Before, Ended int

	from, to string
	moved    float64
	melted   float64
}

/*
nobody is a frame without a host.
*/
func nobody() hosting { return hosting{Reel: -1, Before: -1, moved: 1, melted: 1} }

/*
fills reports whether the host is all there is to see.
*/
func (h hosting) fills() bool { return h.Reel >= 0 && h.to == HostFull && h.moved == 1 }

/*
Hosted reports whether a plan has a host.
*/
func (p Plan) Hosted() bool {
	return slices.ContainsFunc(p.Scenes, func(s Scene) bool { return s.Kind == SceneHost })
}

/*
Staged gives the scenes on camera to the host, and says where they are in
the others.
*/
func (p Plan) Staged(staging string, lines []Line) Plan {
	out := Plan{Scenes: slices.Clone(p.Scenes)}
	seen, row := 0.0, besideMost

	for i := range out.Scenes {
		if s := &out.Scenes[i]; s.OnCamera {
			s.Kind = SceneHost
			seen += lines[i].Seconds + aroundLine
		}
	}

	if !out.Hosted() {
		return p
	}

	for i := range out.Scenes {
		s, lasts := &out.Scenes[i], lines[i].Seconds+aroundLine

		switch {
		case s.Kind == SceneHost:
			s.Host, row = HostFull, 0
		case staging != StagingDesk:
			s.Host = staging
		case s.Kind != SceneSlide && row < besideMost && seen+lasts <= seenMost:
			s.Host = HostBeside
			seen += lasts
			row++
		default:
			row = besideMost
		}
	}

	return out
}

/*
Beside is the style while the host is beside the product.
*/
func (s Style) Beside() Style {
	s.beside = true

	return s
}

/*
at is the style while the host has a place.
*/
func (s Style) at(host string) Style {
	if host == HostBeside {
		return s.Beside()
	}

	return s
}

/*
spot is a place for the host: how close the picture of them is there, and
how far down its middle, from 0 to 1.
*/
type spot struct {
	panel

	close, down float64
}

/*
hostAt is a place of the host in this style.
*/
func (s Style) hostAt(place string) spot {
	product := s.panel()
	bottom := product.y + product.height

	switch place {
	case HostBeside:
		at := s.besidePanel()

		return spot{panel{x: 48, y: at.y, width: 460, height: at.height, radius: 16}, 1, 0.5}
	case HostFront:
		/* They stand on the lower edge of the product, over its right end only. */
		return spot{panel{x: 1070, y: bottom - 670, width: 1190, height: 670}, 1, 0.5}
	case HostCorner:
		return spot{panel{x: 56, y: min(bottom+24, Height-40) - 270, width: 270, height: 270, radius: 28}, 1.45, 0.36}
	default:
		return spot{panel{width: Width, height: Height}, 1, 0.5}
	}
}

/*
besidePanel is where the product is while the host is beside it.
*/
func (s Style) besidePanel() panel {
	const height = 754

	/* Captions under the product need the room that is theirs without a host. */
	top := (Height - height) / 2
	if s.Captions == CaptionsBelow {
		top = (captionsTop - height) / 2
	}

	return panel{x: 532, y: top, width: 1340, height: height, radius: 16}
}

/*
frontPanel is where the product is while the host stands in front of it:
to the left, so that they hide little of it.
*/
func (s Style) frontPanel() panel {
	const height = 846

	top := (Height - height) / 2
	if s.Captions == CaptionsBelow {
		top = (captionsTop - height) / 2
	}

	return panel{x: 40, y: top, width: 1504, height: height, radius: 16}
}

/*
host adds a scene in which the host fills the picture. What was beside
them waits.
*/
func (c *cutter) host(s Scene, l Line, lead, tail float64) {
	said := c.now + lead
	c.out.shows = append(c.out.shows, showing{from: c.now, kind: s.Kind, slide: -1, clip: -1, host: HostFull})
	c.out.Said = append(c.out.Said, said)

	c.caption(captions(s.Narration, l, said), HostFull, true)
	c.elsewhere(lead + l.Seconds + tail)
}

/*
Cue is where a reel of the host's footage comes in: the moment, how much
of the footage is passed over, and whether it cuts in at once instead of
melting in.
*/
type Cue struct {
	From, Lead float64
	Cut        bool
}

/*
With returns the timeline with the host's footage in it.
*/
func (t Timeline) With(reels []Cue) Timeline {
	t.reels = reels

	return t
}

/*
hosting is where the host is at a moment, and where they are in what that
melts from.
*/
func (t Timeline) hosting(now float64) (is, was hosting) {
	if len(t.reels) == 0 {
		return nobody(), nobody()
	}

	i := t.showing(now)
	on := t.shows[i]
	is, was = t.footage(on.host, now), nobody()

	if i == 0 {
		return is, was
	}

	before := t.shows[i-1]
	if on.host != "" && before.host != "" && on.host != before.host {
		is.from, is.moved = before.host, smooth((now-on.from)/hostMoves)
	}

	if now-on.from < melts && on.melts(before) {
		was = t.footage(before.host, now)
	}

	return is, was
}

/*
footage is the host at rest in a place.
*/
func (t Timeline) footage(place string, now float64) hosting {
	out := nobody()
	if place == "" {
		return out
	}

	out.Reel, out.from, out.to = max(t.reel(now), 0), place, place
	cue := t.reels[out.Reel]
	out.Frame = max(int(math.Round((now-cue.From+cue.Lead)*Rate)), 0)

	if past := now - cue.From; out.Reel > 0 && past < melts && !cue.Cut {
		before := t.reels[out.Reel-1]
		out.Before, out.melted = out.Reel-1, smooth(past/melts)
		out.Ended = max(int(math.Round((cue.From-before.From+before.Lead)*Rate))-1, 0)
	}

	return out
}

/*
reel is the number of the one that runs at a moment.
*/
func (t Timeline) reel(now float64) int {
	i, found := slices.BinarySearchFunc(t.reels, now, func(c Cue, at float64) int {
		switch {
		case c.From < at-1e-9:
			return -1
		case c.From > at+1e-9:
			return 1
		default:
			return 0
		}
	})
	if found {
		return i
	}

	return i - 1
}
