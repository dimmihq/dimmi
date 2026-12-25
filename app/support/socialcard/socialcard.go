/*
|--------------------------------------------------------------------------
| Social Cards
|--------------------------------------------------------------------------
|
| A shared link to an article shows a picture: the article's title under
| the help center's logo and name, on white with its brand color. It is
| drawn here from an embedded font, so no browser and no outside service
| takes part.
|
| The font, Inter, covers Latin, Greek and Cyrillic, and text is drawn a
| character at a time. Arabic, Hindi and other scripts join or stack
| their letters, which that cannot do, and Chinese, Japanese and Korean
| need a font many times the size of the program's other files. A title
| in any of them would come out broken, so its card shows the logo and
| name alone.
|
*/

package socialcard

import (
	"bytes"
	_ "embed" // The font.
	"fmt"
	stdimage "image"
	"image/color"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/dimmihq/dimmi/framework/hashing"
	"github.com/dimmihq/dimmi/framework/image"
	"github.com/dimmihq/dimmi/framework/support/str"
)

/*
Width and Height are a card's size in pixels, the one link previews ask
for.
*/
const (
	Width  = 1200
	Height = 630
)

/*
The card's measures in pixels: the space around its content, the brand
strip along its foot, its logo beside a title and alone, the space
between the logo and the name, and the most lines a title takes.
*/
const (
	margin    = 80
	strip     = 20
	logoSize  = 88
	soloLogo  = 200
	logoGap   = 28
	nameSize  = 38
	titleTop  = 220
	titleFoot = Height - strip - 60
	maxLines  = 4
)

/*
design changes whenever cards are drawn another way, so every card gets
a new address.
*/
const design = "1"

/*
interSemiBold is Inter at its semibold weight, cut down to the Latin,
Greek and Cyrillic letters and common punctuation. Its license is in
OFL.txt.
*/
//go:embed inter-semibold.ttf
var interSemiBold []byte

/*
Card is what a card shows: the article's title, the help center's name,
its brand color as #rrggbb, and the path of its logo, empty for none.
*/
type Card struct {
	Title string
	Name  string
	Brand string
	Logo  string
}

/*
Version names what the card looks like: it changes when anything on the
card does.
*/
func (c Card) Version() string {
	parts := []string{design, c.Title, c.Name, c.Brand, c.Logo}

	return hashing.SHA256Hex([]byte(strings.Join(parts, "\x00")))[:16]
}

/*
Draw draws the card as a PNG, with the logo's picture, nil for none.
*/
func (c Card) Draw(logo stdimage.Image) ([]byte, error) {
	name, err := image.LoadFont(interSemiBold, nameSize)
	if err != nil {
		return nil, fmt.Errorf("card font: %w", err)
	}

	brand := brandColor(c.Brand)
	canvas := image.NewCanvas(Width, Height)
	canvas.Fill(color.White, stdimage.Rect(0, 0, Width, Height))
	canvas.Fill(brand, stdimage.Rect(0, Height-strip, Width, Height))

	p := pen{canvas: canvas, name: name, brand: brand, logo: logo}
	label, _ := drawable(name, c.Name)
	title, ok := drawable(name, c.Title)

	if ok {
		p.header(label)
		err = p.title(title)
	} else {
		p.solo(label)
	}
	if err != nil {
		return nil, err
	}

	var out bytes.Buffer
	if err := canvas.EncodePNG(&out); err != nil {
		return nil, fmt.Errorf("encode card: %w", err)
	}

	return out.Bytes(), nil
}

/*
pen draws one card's parts.
*/
type pen struct {
	canvas *image.Canvas
	name   *image.Face
	brand  color.RGBA
	logo   stdimage.Image
}

/*
header draws the logo and the help center's name along the top, over a
title. A card without a logo starts at the name.
*/
func (p pen) header(label string) {
	left := margin
	if p.logo != nil {
		p.canvas.DrawImage(p.logo, fit(p.logo.Bounds(), stdimage.Rect(left, margin, left+logoSize, margin+logoSize)))
		left += logoSize + logoGap
	}

	label = clip(p.name, label, Width-margin-left)
	p.canvas.DrawText(p.name, label, stdimage.Pt(left, margin+logoSize/2+nameSize*4/11), muted())
}

/*
solo draws the logo in the middle with the name under it, for a title
the font cannot write.
*/
func (p pen) solo(label string) {
	middle := (Height - strip) / 2
	if p.logo != nil {
		box := stdimage.Rect((Width-soloLogo)/2, middle-soloLogo/2, (Width+soloLogo)/2, middle+soloLogo/2)
		if label != "" {
			box = box.Sub(stdimage.Pt(0, nameSize))
		}
		p.canvas.DrawImage(p.logo, fit(p.logo.Bounds(), box))
		middle = box.Max.Y + 2*nameSize
	}

	label = clip(p.name, label, Width-2*margin)
	p.canvas.DrawText(p.name, label, stdimage.Pt((Width-p.name.Measure(label))/2, middle), ink())
}

/*
title draws the title at the largest size that fits it, cutting it with
an ellipsis when none does.
*/
func (p pen) title(text string) error {
	for _, size := range []int{76, 64, 54} {
		face, err := image.LoadFont(interSemiBold, float64(size))
		if err != nil {
			return fmt.Errorf("card font: %w", err)
		}

		leading := size * 6 / 5
		most := min(maxLines, (titleFoot-titleTop)/leading)
		lines := wrap(face, text, Width-2*margin)
		if len(lines) > most && size > 54 {
			continue
		}
		if len(lines) > most {
			rest := strings.Join(lines[most-1:], " ")
			lines = append(lines[:most-1], clip(face, rest, Width-2*margin))
		}
		for i, line := range lines {
			p.canvas.DrawText(face, line, stdimage.Pt(margin, titleTop+size+i*leading), ink())
		}

		return nil
	}

	return nil
}

/*
drawable returns the text as the font can write it, without the emoji
and marks it has no glyph for, and false when nothing is left or a letter
is missing.
*/
func drawable(face *image.Face, text string) (string, bool) {
	var out strings.Builder
	for _, r := range str.Clean(text) {
		switch {
		case unicode.IsSpace(r):
			out.WriteByte(' ')
		case unicode.In(r, unicode.S, unicode.C, unicode.Variation_Selector) && !face.HasGlyph(r):
		case unicode.Is(unicode.M, r) || !face.HasGlyph(r):
			return "", false
		default:
			out.WriteRune(r)
		}
	}
	clean := strings.Join(strings.Fields(out.String()), " ")

	return clean, clean != ""
}

/*
wrap breaks the text into lines no wider than the width, between words,
or inside a word too long for a line of its own.
*/
func wrap(face *image.Face, text string, width int) []string {
	var lines []string
	line := ""
	for word := range strings.FieldsSeq(text) {
		joined := strings.TrimSpace(line + " " + word)
		if face.Measure(joined) <= width {
			line = joined
			continue
		}
		if line != "" {
			lines = append(lines, line)
		}
		for face.Measure(word) > width {
			head := prefix(face, word, width)
			lines, word = append(lines, head), word[len(head):]
		}
		line = word
	}
	if line != "" {
		lines = append(lines, line)
	}

	return lines
}

/*
clip cuts the text with an ellipsis when it is wider than the width.
*/
func clip(face *image.Face, text string, width int) string {
	if face.Measure(text) <= width {
		return text
	}

	return strings.TrimRight(prefix(face, text, width-face.Measure("…")), " ,.;:-") + "…"
}

/*
prefix is the longest start of the text no wider than the width, one
character at least.
*/
func prefix(face *image.Face, text string, width int) string {
	_, end := utf8.DecodeRuneInString(text)
	for i := range text {
		if i > end && face.Measure(text[:i]) > width {
			break
		}
		end = max(end, i)
	}

	return text[:end]
}

/*
fit is the largest area of the picture's proportions inside the box, in
its middle.
*/
func fit(picture, box stdimage.Rectangle) stdimage.Rectangle {
	w, h := box.Dx(), box.Dy()
	if picture.Dx() > picture.Dy() {
		h = max(1, w*picture.Dy()/picture.Dx())
	} else {
		w = max(1, h*picture.Dx()/picture.Dy())
	}
	at := stdimage.Pt(box.Min.X+(box.Dx()-w)/2, box.Min.Y+(box.Dy()-h)/2)

	return stdimage.Rectangle{Min: at, Max: at.Add(stdimage.Pt(w, h))}
}

/*
brandColor reads a #rrggbb color, black when it is not one.
*/
func brandColor(hex string) color.RGBA {
	n, err := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 24)
	if err != nil || len(hex) != len("#rrggbb") {
		return ink()
	}

	return color.RGBA{R: uint8(n >> 16 & 0xff), G: uint8(n >> 8 & 0xff), B: uint8(n & 0xff), A: 0xff}
}

func ink() color.RGBA { return color.RGBA{R: 0x11, G: 0x18, B: 0x27, A: 0xff} }

func muted() color.RGBA { return color.RGBA{R: 0x4b, G: 0x55, B: 0x63, A: 0xff} }
