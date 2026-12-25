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

	crop := d.Crop
	if crop == (Crop{}) {
		crop = Crop{Width: float64(cfg.Width) / d.Scale, Height: float64(cfg.Height) / d.Scale}
	}

	p := &pen{scale: d.Scale, crop: crop}
	p.canvas = image.NewCanvas(p.px(crop.Width), p.px(crop.Height))
	p.canvas.DrawImage(src, stdimage.Rect(0, 0, cfg.Width, cfg.Height).Sub(stdimage.Pt(p.px(crop.X), p.px(crop.Y))))

	for _, layer := range [][]string{{KindBlur}, {KindBox}, {KindArrow}, {KindNumber}} {
		for _, m := range d.Marks {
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
pen draws in CSS pixels on a canvas of picture pixels.
*/
type pen struct {
	canvas *image.Canvas
	scale  float64
	crop   Crop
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
mark draws one mark, moved to where the crop starts.
*/
func (p *pen) mark(m Mark) error {
	m.X, m.Y = m.X-p.crop.X, m.Y-p.crop.Y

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
arrow points at the area from the side with the most room.
*/
func (p *pen) arrow(m Mark) {
	centerX, centerY := m.X+m.Width/2, m.Y+m.Height/2

	horizontal := 1.0
	tip := image.Point{X: m.X + m.Width + arrowGap, Y: centerY}

	if p.crop.Width-(m.X+m.Width) < arrowLength+arrowGap {
		horizontal, tip.X = -1, m.X-arrowGap
	}

	if tip.X < arrowLength && horizontal < 0 {
		horizontal, tip = 1, image.Point{X: centerX, Y: m.Y + m.Height + arrowGap}
		if centerX > p.crop.Width/2 {
			horizontal = -1
		}
	}

	vertical := 1.0
	if tip.Y+arrowLength*arrowSlope > p.crop.Height {
		vertical = -1
	}

	size := math.Hypot(1, arrowSlope)
	direction := image.Point{X: horizontal / size, Y: vertical * arrowSlope / size}

	p.fill(paper(), arrowPath(tip, direction, haloWidth))
	p.fill(ink(), arrowPath(tip, direction, 0))
}

/*
arrowPath is an arrow's outline, its tip at the point and its tail the
way the direction goes, thicker by the halo on every side.
*/
func arrowPath(tip, direction image.Point, halo float64) image.Path {
	at := func(along, across float64) image.Point {
		return image.Point{
			X: tip.X + direction.X*along - direction.Y*across, Y: tip.Y + direction.Y*along + direction.X*across,
		}
	}

	half, wing := lineWidth*0.75+halo, arrowHead*0.55+halo*1.6

	return image.Path{
		at(-halo*2, 0), at(arrowHead+halo, wing), at(arrowHead*0.8+halo, half), at(arrowLength+halo, half),
		at(arrowLength+halo, -half), at(arrowHead*0.8+halo, -half), at(arrowHead+halo, -wing),
	}
}

/*
number draws a numbered disc over the area's top left corner, kept whole
inside the picture.
*/
func (p *pen) number(m Mark) error {
	room := float64(badgeRadius + haloWidth + 1)
	x := min(max(m.X-2, room), p.crop.Width-room)
	y := min(max(m.Y-2, room), p.crop.Height-room)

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
	at := stdimage.Pt(p.px(x)-face.Measure(text)/2, p.px(y+badgeFont*0.36))
	p.canvas.DrawText(face, text, at, paper())

	return nil
}
