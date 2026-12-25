/*
|--------------------------------------------------------------------------
| How Marks Look
|--------------------------------------------------------------------------
|
| The shape of every kind of mark, in CSS pixels, drawn on a canvas of
| picture pixels. The marker editor draws the same shapes in the browser
| so a teammate sees what readers will: change one and change the other,
| in resources/js/features/help-center/captures/shapes.tsx.
|
*/

package markup

import (
	_ "embed"
	"fmt"
	stdimage "image"
	"image/color"
	"math"
	"slices"
	"strconv"

	"github.com/dimmihq/dimmi/framework/image"
)

/*
How marks look at their usual size, in CSS pixels.
*/
const (
	lineWidth   = 4
	haloWidth   = 1.5
	boxRoom     = 6
	boxRadius   = 10
	badgeRadius = 14
	badgeFont   = 15
	textFont    = 20
	arrowLength = 96
	arrowShort  = 56
	arrowHead   = 26
	arrowWing   = 11.5
	arrowNeck   = 3.6
	arrowTail   = 1.2
	arrowGap    = 6
	arrowSlope  = 0.6
	blurBlock   = 9
)

//go:embed inter-semibold.ttf
var interSemiBold []byte

/*
pen draws in CSS pixels on a canvas of picture pixels. Clean is the
picture without marks, and taken the areas the marks are about.
*/
type pen struct {
	canvas *image.Canvas
	clean  stdimage.Image
	scale  float64
	crop   Crop
	taken  []Mark
}

/*
marks draws every mark, one kind over the other.
*/
func (p *pen) marks() error {
	for _, layer := range []string{KindBlur, KindBox, KindArrow, KindNumber, KindText} {
		for _, m := range p.taken {
			if m.Kind != layer {
				continue
			}

			if err := p.mark(m); err != nil {
				return err
			}
		}
	}

	return nil
}

/*
paper is the thin white edge around every mark, which keeps it readable
on any background.
*/
func paper() color.Color { return color.RGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF} }

/*
px is a length in picture pixels.
*/
func (p *pen) px(v float64) int {
	return int(math.Round(v * p.scale))
}

/*
mark draws one mark.
*/
func (p *pen) mark(m Mark) error {
	switch m.Kind {
	case KindBlur:
		area := stdimage.Rect(p.px(m.X), p.px(m.Y), p.px(m.X+m.Width), p.px(m.Y+m.Height))
		p.canvas.Blur(area, p.px(blurBlock))
	case KindBox:
		p.box(m)
	case KindArrow:
		p.arrow(m)
	case KindNumber:
		return p.number(m)
	case KindText:
		return p.text(m)
	}

	return nil
}

/*
fill fills outlines given in CSS pixels.
*/
func (p *pen) fill(col color.Color, paths ...image.Path) {
	for _, path := range paths {
		for i := range path {
			path[i].X *= p.scale
			path[i].Y *= p.scale
		}
	}

	p.canvas.FillPaths(col, paths...)
}

/*
box frames the area, with a little room left inside the picture's edge.
*/
func (p *pen) box(m Mark) {
	line := lineWidth * sizes()[m.Size]
	edge := line/2 + haloWidth
	x, y := max(m.X-boxRoom, edge), max(m.Y-boxRoom, edge)
	right := min(m.X+m.Width+boxRoom, p.crop.Width-edge)
	bottom := min(m.Y+m.Height+boxRoom, p.crop.Height-edge)

	ring := func(col color.Color, width float64) {
		half := width / 2
		outer := image.Area{X: x - half, Y: y - half, Width: right - x + width, Height: bottom - y + width}.
			Rounded(boxRadius + half)
		inner := image.Area{X: x + half, Y: y + half, Width: right - x - width, Height: bottom - y - width}.
			Rounded(boxRadius - half)
		p.fill(col, outer, inner.Reversed())
	}

	ring(paper(), line+2*haloWidth)
	ring(colors()[m.Color], line)
}

/*
arrow points from one spot to another.
*/
func (p *pen) arrow(m Mark) {
	outline := arrowPath(*m.From, *m.To, sizes()[m.Size])

	p.fill(paper(), edged(outline, haloWidth)...)
	p.fill(colors()[m.Color], outline)
}

/*
arrowPath is the outline of an arrow that widens from its tail to its
head.
*/
func arrowPath(from, to Spot, size float64) image.Path {
	length := max(math.Hypot(to.X-from.X, to.Y-from.Y), 1)
	ahead := image.Point{X: (to.X - from.X) / length, Y: (to.Y - from.Y) / length}
	at := func(along, across float64) image.Point {
		return image.Point{
			X: from.X + ahead.X*along - ahead.Y*across, Y: from.Y + ahead.Y*along + ahead.X*across,
		}
	}

	neck := length - min(arrowHead*size, length*0.7)

	return image.Path{
		at(0, -arrowTail*size), at(neck+3, -arrowNeck*size), at(neck-1, -arrowWing*size), at(length, 0),
		at(neck-1, arrowWing*size), at(neck+3, arrowNeck*size), at(0, arrowTail*size),
	}
}

/*
edged is an outline made wider on every side, with round corners: the
outline itself, a bar along each of its lines and a disc on each corner,
all drawn the same way around so they add up.
*/
func edged(outline image.Path, width float64) []image.Path {
	out := []image.Path{slices.Clone(outline)}

	for i, a := range outline {
		b := outline[(i+1)%len(outline)]
		length := max(math.Hypot(b.X-a.X, b.Y-a.Y), 0.001)
		x, y := -(b.Y-a.Y)/length*width, (b.X-a.X)/length*width

		bar := image.Path{
			{X: a.X - x, Y: a.Y - y}, {X: b.X - x, Y: b.Y - y}, {X: b.X + x, Y: b.Y + y}, {X: a.X + x, Y: a.Y + y},
		}
		out = append(out, bar, disc(a, width))
	}

	return out
}

/*
disc is the outline of a circle.
*/
func disc(at image.Point, radius float64) image.Path {
	return image.Area{X: at.X - radius, Y: at.Y - radius, Width: 2 * radius, Height: 2 * radius}.Rounded(radius)
}

/*
number draws a numbered disc.
*/
func (p *pen) number(m Mark) error {
	size, at := sizes()[m.Size], image.Point(*m.At)
	p.fill(paper(), disc(at, badgeRadius*size+haloWidth))
	p.fill(colors()[m.Color], disc(at, badgeRadius*size))

	face, err := image.LoadFont(interSemiBold, badgeFont*size*p.scale)
	if err != nil {
		return fmt.Errorf("load the marks' font: %w", err)
	}

	text := strconv.Itoa(m.Number)
	start := stdimage.Pt(p.px(at.X)-face.Measure(text)/2, p.px(at.Y+badgeFont*size*0.36))
	p.canvas.DrawText(face, text, start, paper())

	return nil
}

/*
text draws a label: white letters on a rounded tag as wide as they are.
*/
func (p *pen) text(m Mark) error {
	font := textFont * sizes()[m.Size]

	face, err := image.LoadFont(interSemiBold, font*p.scale)
	if err != nil {
		return fmt.Errorf("load the marks' font: %w", err)
	}

	for _, r := range m.Text {
		if !face.HasGlyph(r) {
			return fmt.Errorf("%w: it has no %q", ErrText, r)
		}
	}

	tag := func(room float64) image.Path {
		return image.Area{
			X: m.X - room, Y: m.Y - room,
			Width: float64(face.Measure(m.Text))/p.scale + font*1.1 + 2*room, Height: font*1.75 + 2*room,
		}.Rounded(font*0.42 + room)
	}
	p.fill(paper(), tag(haloWidth))
	p.fill(colors()[m.Color], tag(0))
	p.canvas.DrawText(face, m.Text, stdimage.Pt(p.px(m.X+font*0.55), p.px(m.Y+font*1.23)), paper())

	return nil
}
