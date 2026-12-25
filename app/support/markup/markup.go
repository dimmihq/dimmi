/*
|--------------------------------------------------------------------------
| Marks On A Screenshot
|--------------------------------------------------------------------------
|
| Marks are kept apart from the picture they are drawn on, as places in
| it, so a teammate can move one and a new screenshot can carry the old
| ones. What readers get is drawn here from both: blurs first, burned
| into the pixels so nothing under them can be recovered, then frames,
| arrows and numbers, which are never blurred.
|
*/

package markup

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	stdimage "image"
	"image/color"
	"math"
	"slices"
	"strconv"

	"github.com/dimmihq/dimmi/framework/image"
)

/*
The kinds of mark.
*/
const (
	KindBox    = "box"
	KindArrow  = "arrow"
	KindNumber = "number"
	KindBlur   = "blur"
)

/*
MaxMarks is the most marks one picture may carry.
*/
const MaxMarks = 20

/*
ErrInvalid means a mark or a crop makes no sense.
*/
var ErrInvalid = errors.New("markup: a mark is not valid")

/*
Mark is one mark. X, Y, Width and Height are the area it is about, in
the picture's CSS pixels. Number is what a numbered mark shows.
*/
type Mark struct {
	Kind   string  `json:"kind"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	Number int     `json:"number,omitempty"`
}

/*
Crop is the part of the picture readers see, in its CSS pixels. The zero
crop shows all of it.
*/
type Crop struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

/*
Drawing is a picture to draw on: the clean PNG, how many of its pixels
make a CSS pixel, the marks and the crop.
*/
type Drawing struct {
	PNG   []byte
	Scale float64
	Marks []Mark
	Crop  Crop
}

/*
How marks look, in CSS pixels.
*/
const (
	lineWidth    = 3
	haloWidth    = 1.5
	boxRoom      = 6
	boxRadius    = 8
	badgeRadius  = 14
	badgeFont    = 16
	arrowLength  = 84
	arrowShort   = 52
	arrowHead    = 17
	arrowGap     = 6
	arrowSlope   = 0.45
	blurBlock    = 9
	minCropSide  = 80
	maxImageSide = 20_000
	maxPixels    = 50_000_000
)

//go:embed inter-semibold.ttf
var interSemiBold []byte

/*
Check refuses marks and a crop that make no sense.
*/
func Check(marks []Mark, crop Crop) error {
	if len(marks) > MaxMarks {
		return fmt.Errorf("%w: at most %d marks", ErrInvalid, MaxMarks)
	}

	for i, m := range marks {
		known := slices.Contains([]string{KindBox, KindArrow, KindNumber, KindBlur}, m.Kind)
		if !known || !sane(m.X, m.Y, m.Width, m.Height) || m.Width <= 0 || m.Height <= 0 ||
			m.Number < 0 || m.Number > 99 {
			return fmt.Errorf("%w: mark %d", ErrInvalid, i+1)
		}
	}

	if crop != (Crop{}) && (!sane(crop.X, crop.Y, crop.Width, crop.Height) || crop.Width < minCropSide ||
		crop.Height < minCropSide) {
		return fmt.Errorf("%w: the crop", ErrInvalid)
	}

	return nil
}

/*
sane reports whether every value is a length a picture can hold.
*/
func sane(values ...float64) bool {
	return !slices.ContainsFunc(values, func(v float64) bool {
		return math.IsNaN(v) || v < -maxImageSide || v > maxImageSide
	})
}

/*
within refuses a mark or a crop that lies outside the picture.
*/
func within(d Drawing, whole Crop) error {
	for i, m := range d.Marks {
		if m.X >= whole.Width || m.Y >= whole.Height || m.X+m.Width <= 0 || m.Y+m.Height <= 0 {
			return fmt.Errorf("%w: mark %d", ErrInvalid, i+1)
		}
	}

	if d.Crop.X < 0 || d.Crop.Y < 0 || d.Crop.X+d.Crop.Width > whole.Width+1 ||
		d.Crop.Y+d.Crop.Height > whole.Height+1 {
		return fmt.Errorf("%w: the crop", ErrInvalid)
	}

	return nil
}

/*
Draw returns the picture readers see, as a PNG.
*/
func Draw(d Drawing) ([]byte, error) {
	if err := Check(d.Marks, d.Crop); err != nil {
		return nil, err
	}

	src, cfg, err := image.Decode(bytes.NewReader(d.PNG), image.Limits{MaxPixels: maxPixels, MaxBytes: maxPixels})
	if err != nil {
		return nil, fmt.Errorf("read the screenshot: %w", err)
	}

	whole := Crop{Width: float64(cfg.Width) / d.Scale, Height: float64(cfg.Height) / d.Scale}
	if err := within(d, whole); err != nil {
		return nil, err
	}

	crop := d.Crop
	if crop == (Crop{}) {
		crop = whole
	}

	p := &pen{scale: d.Scale, crop: crop, clean: src, taken: moved(d.Marks, crop)}
	p.canvas = image.NewCanvas(p.px(crop.Width), p.px(crop.Height))
	p.canvas.DrawImage(src, stdimage.Rect(0, 0, cfg.Width, cfg.Height).Sub(stdimage.Pt(p.px(crop.X), p.px(crop.Y))))

	p.alignBadges()

	for _, layer := range [][]string{{KindBlur}, {KindBox}, {KindArrow}, {KindNumber}} {
		for _, m := range p.taken {
			if m.Kind != layer[0] {
				continue
			}

			if err := p.mark(m); err != nil {
				return nil, err
			}
		}
	}

	var out bytes.Buffer
	if err := p.canvas.EncodePNG(&out); err != nil {
		return nil, fmt.Errorf("write the screenshot: %w", err)
	}

	return out.Bytes(), nil
}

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
	badges map[Mark]image.Point
}

/*
moved is the marks measured from where the crop starts.
*/
func moved(marks []Mark, crop Crop) []Mark {
	out := slices.Clone(marks)
	for i := range out {
		out[i].X, out[i].Y = out[i].X-crop.X, out[i].Y-crop.Y
	}

	return out
}

/*
ink is the color of every mark, and paper the thin edge around it that
keeps it readable on any background.
*/
func ink() color.Color { return color.RGBA{R: 0xE5, G: 0x2E, B: 0x2E, A: 0xFF} }

/*
paper is white.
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
	edge := float64(lineWidth + haloWidth)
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

	ring(paper(), lineWidth+2*haloWidth)
	ring(ink(), lineWidth)
}

/*
arrow points at the area from where it covers the least.
*/
func (p *pen) arrow(m Mark) {
	at := p.bestArrow(m)

	p.fill(paper(), arrowPath(at, haloWidth))
	p.fill(ink(), arrowPath(at, 0))
}

/*
arrowPath is an arrow's outline, thicker by the halo on every side.
*/
func arrowPath(p place, halo float64) image.Path {
	at := func(along, across float64) image.Point {
		return image.Point{
			X: p.tip.X + p.direction.X*along - p.direction.Y*across,
			Y: p.tip.Y + p.direction.Y*along + p.direction.X*across,
		}
	}

	half, wing := lineWidth*0.75+halo, arrowHead*0.55+halo*1.6

	return image.Path{
		at(-halo*2, 0), at(arrowHead+halo, wing), at(arrowHead*0.8+halo, half), at(p.length+halo, half),
		at(p.length+halo, -half), at(arrowHead*0.8+halo, -half), at(arrowHead+halo, -wing),
	}
}

/*
number draws a numbered disc beside the area, kept whole inside the
picture.
*/
func (p *pen) number(m Mark) error {
	room := float64(badgeRadius + haloWidth + 1)
	at := p.badges[m]
	x, y := min(max(at.X, room), p.crop.Width-room), min(max(at.Y, room), p.crop.Height-room)

	disc := func(r float64) image.Path {
		return image.Area{X: x - r, Y: y - r, Width: 2 * r, Height: 2 * r}.Rounded(r)
	}
	p.fill(paper(), disc(badgeRadius+haloWidth))
	p.fill(ink(), disc(badgeRadius))

	face, err := image.LoadFont(interSemiBold, badgeFont*p.scale)
	if err != nil {
		return fmt.Errorf("load the marks' font: %w", err)
	}

	text := strconv.Itoa(m.Number)
	start := stdimage.Pt(p.px(x)-face.Measure(text)/2, p.px(y+badgeFont*0.36))
	p.canvas.DrawText(face, text, start, paper())

	return nil
}
