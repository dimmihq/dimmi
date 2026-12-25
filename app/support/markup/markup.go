/*
|--------------------------------------------------------------------------
| Marks On A Screenshot
|--------------------------------------------------------------------------
|
| Marks are kept apart from the picture they are drawn on, as places in
| it, so a teammate can move one and a new screenshot can carry the old
| ones. What readers get is drawn here from both: blurs first, burned
| into the pixels so nothing under them can be recovered, then frames,
| arrows, numbers and labels, which are never blurred.
|
| Operator only says what a mark is about, and an arrow or a number then
| goes where it covers the least. A teammate says where it goes to the
| pixel. Drawing returns every mark with its place, so the marker editor
| starts from what readers see and draws the same shapes.
|
*/

package markup

import (
	"bytes"
	"errors"
	"fmt"
	stdimage "image"
	"image/color"
	"math"
	"slices"
	"unicode/utf8"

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
	KindText   = "text"
)

/*
MaxMarks is the most marks one picture may carry.
*/
const MaxMarks = 20

/*
MaxText is the longest label, in characters.
*/
const MaxText = 60

/*
ErrInvalid means a mark or a crop makes no sense, and ErrText that a
label has characters the marks' font cannot write.
*/
var (
	ErrInvalid = errors.New("markup: a mark is not valid")
	ErrText    = errors.New("markup: a label cannot be written")
)

/*
Spot is a point in the picture, in its CSS pixels.
*/
type Spot struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

/*
Mark is one mark. X, Y, Width and Height are the area it is about, in
the picture's CSS pixels. Number is what a numbered mark shows, and Text
what a label says, whose top left is X and Y. From and To are the ends of
an arrow, and At the middle of a number: without them, both go where they
cover the least.
*/
type Mark struct {
	Kind   string  `json:"kind"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	Number int     `json:"number,omitempty"`
	Color  string  `json:"color,omitempty"`
	Size   string  `json:"size,omitempty"`
	Text   string  `json:"text,omitempty"`
	From   *Spot   `json:"from,omitempty"`
	To     *Spot   `json:"to,omitempty"`
	At     *Spot   `json:"at,omitempty"`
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
Drawn is the picture readers see, as a PNG, and its marks with the places
arrows and numbers were given.
*/
type Drawn struct {
	PNG   []byte
	Marks []Mark
}

/*
What a picture and its marks may measure.
*/
const (
	minCropSide  = 80
	maxImageSide = 20_000
	maxPixels    = 50_000_000
)

/*
colors are the colors a mark can have, red without a name.
*/
func colors() map[string]color.RGBA {
	return map[string]color.RGBA{
		"":       {R: 0xE5, G: 0x2E, B: 0x2E, A: 0xFF},
		"red":    {R: 0xE5, G: 0x2E, B: 0x2E, A: 0xFF},
		"orange": {R: 0xF0, G: 0x8C, B: 0x00, A: 0xFF},
		"green":  {R: 0x16, G: 0x91, B: 0x4A, A: 0xFF},
		"blue":   {R: 0x1F, G: 0x7C, B: 0xF0, A: 0xFF},
		"black":  {R: 0x1C, G: 0x1C, B: 0x1E, A: 0xFF},
	}
}

/*
sizes are how much larger than usual a mark is drawn, by name.
*/
func sizes() map[string]float64 {
	return map[string]float64{"": 1, "small": 0.75, "medium": 1, "large": 1.45}
}

/*
Check refuses marks and a crop that make no sense.
*/
func Check(marks []Mark, crop Crop) error {
	if len(marks) > MaxMarks {
		return fmt.Errorf("%w: at most %d marks", ErrInvalid, MaxMarks)
	}

	for i, m := range marks {
		if !m.sound() || !m.dressed() {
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
sound reports whether a mark is of a known kind and has a place.
*/
func (m Mark) sound() bool {
	known := slices.Contains([]string{KindBox, KindArrow, KindNumber, KindBlur, KindText}, m.Kind)
	if !known || !sane(m.X, m.Y, m.Width, m.Height) || m.Width <= 0 || m.Height <= 0 {
		return false
	}

	for _, s := range []*Spot{m.From, m.To, m.At} {
		if s != nil && !sane(s.X, s.Y) {
			return false
		}
	}

	return (m.From == nil) == (m.To == nil)
}

/*
dressed reports whether what a mark says and how it looks can be drawn.
*/
func (m Mark) dressed() bool {
	_, colored := colors()[m.Color]
	_, sized := sizes()[m.Size]
	said := utf8.RuneCountInString(m.Text)

	return colored && sized && m.Number >= 0 && m.Number <= 99 && said <= MaxText && (m.Kind == KindText) == (said > 0)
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
Draw returns the picture readers see.
*/
func Draw(d Drawing) (Drawn, error) {
	if err := Check(d.Marks, d.Crop); err != nil {
		return Drawn{}, err
	}

	src, cfg, err := image.Decode(bytes.NewReader(d.PNG), image.Limits{MaxPixels: maxPixels, MaxBytes: maxPixels})
	if err != nil {
		return Drawn{}, fmt.Errorf("read the screenshot: %w", err)
	}

	whole := Crop{Width: float64(cfg.Width) / d.Scale, Height: float64(cfg.Height) / d.Scale}
	if err := within(d, whole); err != nil {
		return Drawn{}, err
	}

	crop := d.Crop
	if crop == (Crop{}) {
		crop = whole
	}

	p := &pen{scale: d.Scale, crop: crop, clean: src, taken: moved(d.Marks, Spot{X: -crop.X, Y: -crop.Y})}
	p.canvas = image.NewCanvas(p.px(crop.Width), p.px(crop.Height))
	p.canvas.DrawImage(src, stdimage.Rect(0, 0, cfg.Width, cfg.Height).Sub(stdimage.Pt(p.px(crop.X), p.px(crop.Y))))

	p.place()

	if err := p.marks(); err != nil {
		return Drawn{}, err
	}

	var out bytes.Buffer
	if err := p.canvas.EncodePNG(&out); err != nil {
		return Drawn{}, fmt.Errorf("write the screenshot: %w", err)
	}

	return Drawn{PNG: out.Bytes(), Marks: moved(p.taken, Spot{X: crop.X, Y: crop.Y})}, nil
}

/*
moved is the marks shifted, on spots of their own.
*/
func moved(marks []Mark, by Spot) []Mark {
	shift := func(s *Spot) *Spot {
		if s == nil {
			return nil
		}

		return &Spot{X: s.X + by.X, Y: s.Y + by.Y}
	}

	out := slices.Clone(marks)
	for i, m := range out {
		out[i].X, out[i].Y = m.X+by.X, m.Y+by.Y
		out[i].From, out[i].To, out[i].At = shift(m.From), shift(m.To), shift(m.At)
	}

	return out
}
