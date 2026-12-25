/*
|--------------------------------------------------------------------------
| Shapes
|--------------------------------------------------------------------------
|
| Shapes for drawing on top of a picture: a filled outline with smooth
| edges, a rounded frame, a disc, and a blur that hides what an area
| shows. A blurred area is averaged into blocks before it is smoothed, so
| the text under it cannot be worked out from what is left.
|
*/

package image

import (
	"image"
	"image/color"
	"image/draw"
	"math"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/vector"
)

/*
Point is a place on a canvas, in pixels, between pixels included.
*/
type Point struct {
	X, Y float64
}

/*
Path is a closed outline: straight lines between its points.
*/
type Path []Point

/*
FillPaths fills the area the outlines enclose. An outline drawn the
other way around inside another cuts a hole in it.
*/
func (c *Canvas) FillPaths(col color.Color, paths ...Path) {
	bounds := c.img.Bounds()
	r := vector.NewRasterizer(bounds.Dx(), bounds.Dy())

	for _, p := range paths {
		if len(p) == 0 {
			continue
		}

		r.MoveTo(float32(p[0].X), float32(p[0].Y))

		for _, at := range p[1:] {
			r.LineTo(float32(at.X), float32(at.Y))
		}

		r.ClosePath()
	}

	r.Draw(c.img, bounds, image.NewUniform(col), image.Point{})
}

/*
arcSteps is how many lines a quarter of a circle is drawn with.
*/
const arcSteps = 16

/*
Area is a box on the canvas, in points.
*/
type Area struct {
	X, Y, Width, Height float64
}

/*
Rounded is the outline of the area with corners that are quarter
circles of the radius.
*/
func (a Area) Rounded(radius float64) Path {
	radius = min(radius, a.Width/2, a.Height/2)
	left, top, right, bottom := a.X+radius, a.Y+radius, a.X+a.Width-radius, a.Y+a.Height-radius
	out := make(Path, 0, 4*(arcSteps+1))

	corners := []Point{
		{X: right, Y: top}, {X: right, Y: bottom}, {X: left, Y: bottom}, {X: left, Y: top},
	}
	for i, center := range corners {
		for step := range arcSteps + 1 {
			angle := (float64(i-1) + float64(step)/arcSteps) * math.Pi / 2
			out = append(out, Point{
				X: center.X + radius*math.Cos(angle), Y: center.Y + radius*math.Sin(angle),
			})
		}
	}

	return out
}

/*
Reversed is the outline drawn the other way around, to cut a hole.
*/
func (p Path) Reversed() Path {
	out := make(Path, len(p))
	for i, at := range p {
		out[len(p)-1-i] = at
	}

	return out
}

/*
Blur hides an area: it is averaged into blocks of the size, then
smoothed back to the size it had.
*/
func (c *Canvas) Blur(area image.Rectangle, block int) {
	area = area.Intersect(c.img.Bounds())
	if area.Empty() || block < 2 {
		return
	}

	small := image.NewRGBA(image.Rect(0, 0, max(1, area.Dx()/block), max(1, area.Dy()/block)))
	xdraw.BiLinear.Scale(small, small.Bounds(), c.img, area, draw.Src, nil)
	xdraw.BiLinear.Scale(c.img, area, small, small.Bounds(), draw.Src, nil)
}
