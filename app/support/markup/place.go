/*
|--------------------------------------------------------------------------
| Where A Mark Goes
|--------------------------------------------------------------------------
|
| An arrow and a number sit beside what they are about, never on it, and
| there is often text on one side and room on another. Each place a mark
| could go is weighed by how much of the picture it would cover, and the
| emptiest wins. Places that are as good as each other are taken in a
| fixed order, so numbers down a column line up.
|
*/

package markup

import (
	stdimage "image"
	"math"

	"github.com/dimmihq/dimmi/framework/image"
)

/*
What covering something costs, and how many of a number's places every
area has. Outside the picture is worse than on top of another marked
area, and both are worse than any amount of text.
*/
const (
	coverText    = 1
	coverMark    = 40
	coverNothing = 400
	contrast     = 28
	sampleStep   = 2.0
	badgeGap     = 5
	coverDisc    = 20000
	alignedWorth = 40
	sharedPlaces = 8
)

/*
place is where an arrow can go: its tip and the way to its tail.
*/
type place struct {
	tip, direction image.Point
	length         float64
}

/*
place gives every arrow and number without one a place of its own.
*/
func (p *pen) place() {
	p.alignBadges()

	for i, m := range p.taken {
		if m.Kind != KindArrow || m.To != nil {
			continue
		}

		at := p.bestArrow(m)
		p.taken[i].To = &Spot{X: at.tip.X, Y: at.tip.Y}
		p.taken[i].From = &Spot{X: at.tip.X + at.direction.X*at.length, Y: at.tip.Y + at.direction.Y*at.length}
	}
}

/*
arrowPlaces are the places an arrow can point at the area from, the usual
one first: each side, from slightly below and slightly above, long and
then short.
*/
func arrowPlaces(m Mark) []place {
	middleX, middleY := m.X+m.Width/2, m.Y+m.Height/2
	size := math.Hypot(1, arrowSlope)
	along, across := 1/size, arrowSlope/size

	var out []place

	for _, length := range []float64{arrowLength, arrowShort} {
		for _, lean := range []float64{across, -across} {
			out = append(out,
				place{image.Point{X: m.X + m.Width + arrowGap, Y: middleY}, image.Point{X: along, Y: lean}, length},
				place{image.Point{X: m.X - arrowGap, Y: middleY}, image.Point{X: -along, Y: lean}, length},
				place{image.Point{X: middleX, Y: m.Y + m.Height + arrowGap}, image.Point{X: lean, Y: along}, length},
				place{image.Point{X: middleX, Y: m.Y - arrowGap}, image.Point{X: lean, Y: -along}, length},
			)
		}
	}

	return out
}

/*
bestArrow is the place whose arrow covers the least.
*/
func (p *pen) bestArrow(m Mark) place {
	places := arrowPlaces(m)
	best, least := places[0], math.Inf(1)

	for _, at := range places {
		cost := 0.0

		for d := 0.0; d <= at.length; d += sampleStep {
			for side := -arrowWing; side <= arrowWing; side += sampleStep {
				cost += p.cost(m, image.Point{
					X: at.tip.X + at.direction.X*d - at.direction.Y*side,
					Y: at.tip.Y + at.direction.Y*d + at.direction.X*side,
				})
			}
		}

		if cost < least {
			best, least = at, cost
		}
	}

	return best
}

/*
badgePlaces are the centers a numbered disc can have: beside the area,
over a corner of it, above or below it, or in the empty part of a wide
one.
*/
func badgePlaces(m Mark) []image.Point {
	reach := badgeRadius + haloWidth + badgeGap
	left, right := m.X-reach, m.X+m.Width+reach
	top, bottom := m.Y-reach, m.Y+m.Height+reach
	middle := m.Y + m.Height/2

	out := []image.Point{
		{X: left, Y: middle},
		{X: right, Y: middle},
		{X: left, Y: m.Y},
		{X: right, Y: m.Y},
		{X: m.X + badgeRadius, Y: top},
		{X: m.X + m.Width - badgeRadius, Y: top},
		{X: m.X + badgeRadius, Y: bottom},
		{X: m.X, Y: m.Y},
	}

	/* A wide row often has room of its own, past the end of its text. */
	if m.Width > 6*reach {
		for _, along := range []float64{0.25, 0.5, 0.75} {
			out = append(out, image.Point{X: m.X + m.Width*along, Y: middle})
		}

		out = append(out, image.Point{X: m.X + m.Width - reach, Y: middle})
	}

	return out
}

/*
alignBadges finds where every number goes. Numbers on the same side of
what they are about read as one list, so the side that suits them all is
taken when it covers little more than each one's own best place would.
Otherwise each takes its own, clear of the numbers before it.
*/
func (p *pen) alignBadges() {
	var numbers []Mark
	var which []int

	for i, m := range p.taken {
		if m.Kind == KindNumber && m.At == nil {
			numbers, which = append(numbers, m), append(which, i)
		}
	}

	if len(numbers) == 0 {
		return
	}

	apart := p.scattered(numbers)
	best, least := apart, p.total(numbers, apart)+float64(len(numbers)*alignedWorth)

	for side := range sharedPlaces {
		together := make([]image.Point, len(numbers))
		for i, m := range numbers {
			together[i] = badgePlaces(m)[side]
		}

		if cost := p.total(numbers, together); cost < least {
			best, least = together, cost
		}
	}

	room := badgeRadius + haloWidth + 1
	for i, at := range best {
		p.taken[which[i]].At = &Spot{
			X: min(max(at.X, room), p.crop.Width-room), Y: min(max(at.Y, room), p.crop.Height-room),
		}
	}
}

/*
scattered gives each number the place that covers the least.
*/
func (p *pen) scattered(numbers []Mark) []image.Point {
	var out []image.Point

	for _, m := range numbers {
		places := badgePlaces(m)
		best, least := places[0], math.Inf(1)

		for _, at := range places {
			if cost := p.badgeCost(m, at, out); cost < least {
				best, least = at, cost
			}
		}

		out = append(out, best)
	}

	return out
}

/*
total is what all the numbers cover, in these places.
*/
func (p *pen) total(numbers []Mark, places []image.Point) float64 {
	cost := 0.0
	for i, m := range numbers {
		cost += p.badgeCost(m, places[i], places[:i])
	}

	return cost
}

/*
badgeCost is what a number's disc covers, the discs before it included.
*/
func (p *pen) badgeCost(m Mark, at image.Point, others []image.Point) float64 {
	cost, radius := 0.0, badgeRadius+haloWidth

	for _, other := range others {
		if math.Hypot(at.X-other.X, at.Y-other.Y) < 2*radius {
			cost += coverDisc
		}
	}

	for y := -radius; y <= radius; y += sampleStep {
		for x := -radius; x <= radius; x += sampleStep {
			if math.Hypot(x, y) <= radius {
				cost += p.cost(m, image.Point{X: at.X + x, Y: at.Y + y})
			}
		}
	}

	return cost
}

/*
cost is what covering one spot of the picture costs, for a mark.
*/
func (p *pen) cost(m Mark, at image.Point) float64 {
	if at.X < haloWidth || at.Y < haloWidth || at.X > p.crop.Width-haloWidth || at.Y > p.crop.Height-haloWidth {
		return coverNothing
	}

	for _, taken := range p.taken {
		if taken != m && at.X >= taken.X && at.X <= taken.X+taken.Width &&
			at.Y >= taken.Y && at.Y <= taken.Y+taken.Height {
			return coverMark
		}
	}

	if p.busy(at) {
		return coverText
	}

	return 0
}

/*
busy reports whether something is drawn at the spot: the picture changes
within a pixel or two of it, as it does in text and at an icon's edge.
*/
func (p *pen) busy(at image.Point) bool {
	spot := stdimage.Pt(p.px(at.X+p.crop.X), p.px(at.Y+p.crop.Y))
	step := max(1, p.px(sampleStep))
	here := p.light(spot)

	return math.Abs(here-p.light(spot.Add(stdimage.Pt(step, 0)))) > contrast ||
		math.Abs(here-p.light(spot.Add(stdimage.Pt(0, step)))) > contrast
}

/*
light is how bright the clean picture is at a pixel, from 0 to 255.
*/
func (p *pen) light(at stdimage.Point) float64 {
	r, g, b, _ := p.clean.At(at.X, at.Y).RGBA()

	return (0.299*float64(r) + 0.587*float64(g) + 0.114*float64(b)) / 257
}
