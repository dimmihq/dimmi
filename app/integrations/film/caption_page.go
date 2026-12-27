/*
|--------------------------------------------------------------------------
| How Captions Look
|--------------------------------------------------------------------------
|
| Captions stand well above the lower edge, where a player's own controls
| would cover them, in words that are read at a glance on a small
| picture. What the video shows is kept above them: the camera and the
| recorder both ask here how much of the product that leaves. A workspace
| picks the font, the size and the colors, so they fit its brand.
|
*/

package film

import (
	"cmp"
	"embed"
	"encoding/base64"
	"fmt"
	"html"
	"slices"
	"strings"
)

/*
The row captions under the product start at, the one the box over it ends
at, the one a slide may fill the video to above a box, and the one that
what matters stays above, with room to breathe over two lines.
*/
const (
	captionsTop = 968
	boxBottom   = 924
	boxTop      = 790
	showsAbove  = 760
)

/*
How large captions are.
*/
const (
	CaptionSmall  = "small"
	CaptionMedium = "medium"
	CaptionLarge  = "large"
)

/*
The colors of captions when none are set, and what stands for no box
behind the words.
*/
const (
	DefaultCaptionColor = "#ffffff"
	DefaultCaptionBox   = "#0a0e18"
	NoCaptionBox        = "none"
)

/*
CaptionSizes are all of them, the default first.
*/
func CaptionSizes() []string { return []string{CaptionMedium, CaptionSmall, CaptionLarge} }

/*
CaptionFont is a typeface for captions. A script it does not have is set
in the one every video uses.
*/
type CaptionFont struct {
	Key  string
	Name string
}

/*
CaptionFonts are all of them, the default first.
*/
func CaptionFonts() []CaptionFont {
	return []CaptionFont{
		{"inter", "Inter"},
		{"poppins", "Poppins"},
		{"montserrat", "Montserrat"},
		{"nunito", "Nunito"},
		{"lora", "Lora"},
	}
}

/*
The typefaces the recorder's machine does not have, as Fontsource serves
them, each with its license.
*/
//go:embed fonts/*.woff2
var fontFiles embed.FS

/*
faces is the CSS that brings a typeface with the page, and its name in
front of the ones every video has.
*/
func faces(key string) (css, family string) {
	i := slices.IndexFunc(CaptionFonts(), func(f CaptionFont) bool { return f.Key == key })
	if i < 0 {
		return "", fonts
	}

	name := CaptionFonts()[i].Name

	for part, covers := range map[string]string{
		"latin":     "U+0000-00FF,U+0131,U+0152-0153,U+02BB-02BC,U+02C6,U+02DA,U+02DC,U+2000-206F,U+20AC,U+2122",
		"latin-ext": "U+0100-0130,U+0132-0151,U+0154-02BA,U+1E00-1E9F,U+1EF2-1EFF",
	} {
		raw, err := fontFiles.ReadFile("fonts/" + key + "-" + part + ".woff2")
		if err != nil {
			return "", fonts
		}

		css += fmt.Sprintf(`@font-face{font-family:%q;font-weight:100 900;unicode-range:%s;`+
			`src:url(data:font/woff2;base64,%s) format("woff2")}`, name, covers, base64.StdEncoding.EncodeToString(raw))
	}

	return css, fmt.Sprintf("%q,%s", name, fonts)
}

/*
checkCaptions fills in how captions look and refuses what does not exist.
*/
func (s Style) checkCaptions() (Style, error) {
	s.CaptionFont = cmp.Or(s.CaptionFont, CaptionFonts()[0].Key)
	s.CaptionSize = cmp.Or(s.CaptionSize, CaptionMedium)
	s.CaptionColor = cmp.Or(s.CaptionColor, DefaultCaptionColor)
	s.CaptionBox = cmp.Or(s.CaptionBox, DefaultCaptionBox)

	known := slices.ContainsFunc(CaptionFonts(), func(f CaptionFont) bool { return f.Key == s.CaptionFont })
	if !known || !slices.Contains(CaptionSizes(), s.CaptionSize) {
		return s, fmt.Errorf("%w: captions in %q, %q", ErrStyle, s.CaptionFont, s.CaptionSize)
	}

	if _, err := parse(s.CaptionColor); err != nil {
		return s, err
	}

	if s.CaptionBox == NoCaptionBox {
		return s, nil
	}

	_, err := parse(s.CaptionBox)

	return s, err
}

/*
captionSize is the size of the letters in pixels.
*/
func (s Style) captionSize() int {
	switch s.CaptionSize {
	case CaptionSmall:
		return 37
	case CaptionLarge:
		return 52
	default:
		return 44
	}
}

/*
captionSpan is where captions are from left to right: over the middle of
the video, or of the product as far as the host leaves it free.
*/
func (s Style) captionSpan(host string) (left, width int) {
	switch host {
	case HostBeside:
		p := s.besidePanel()

		return p.x, p.width
	case HostFront:
		return 0, 1400
	case HostCorner:
		at := s.hostAt(HostCorner)
		left = at.x + at.width

		return left, Width - left
	case HostPanel:
		return 0, panelFrom
	default:
		return 0, Width
	}
}

/*
boxed is the CSS of words over the product. Without a box behind them,
an outline and a shadow keep them apart from any page.
*/
func (s Style) boxed() string {
	c, _ := parse(s.CaptionColor)

	if s.CaptionBox == NoCaptionBox {
		edge := "#0a0e18"
		if brightness(c) < darkText {
			edge = "#fff"
		}

		return fmt.Sprintf("color:%s;font-weight:700;letter-spacing:.015em;paint-order:stroke fill;"+
			"-webkit-text-stroke:%dpx %s;filter:drop-shadow(0 2px 6px rgba(0,0,0,.35))",
			s.CaptionColor, s.captionSize()/7, edge)
	}

	b, _ := parse(s.CaptionBox)

	return fmt.Sprintf("color:%s;background:rgba(%d,%d,%d,.9);border-radius:16px;padding:.32em .75em;"+
		"box-shadow:0 6px 24px rgba(10,14,24,.22)", s.CaptionColor, b.R, b.G, b.B)
}

/*
over reports whether captions lie over the product.
*/
func (s Style) over() bool { return s.Captions == CaptionsBox }

/*
shows is how much of the product, from its top, stays clear of captions:
one for all of it.
*/
func (s Style) shows() float64 {
	p := s.panel()
	if !s.over() {
		return 1
	}

	return min(float64(showsAbove-p.y)/float64(p.height), 1)
}

/*
snug makes the box as wide as the words in it. A text that breaks into
lines is otherwise given all the room there is.
*/
const snug = `<script>document.fonts.ready.then(() => {
  const box = document.querySelector("p"), words = document.createRange(), look = getComputedStyle(box);
  words.selectNodeContents(box);
  const around = parseFloat(look.paddingLeft) + parseFloat(look.paddingRight);
  box.style.width = Math.ceil(words.getBoundingClientRect().width + around + 1) + "px";
});</script>`

/*
CaptionPage is the page with one caption on it and nothing behind.
*/
func (s Style) CaptionPage(c Caption) string {
	place := fmt.Sprintf("top:%dpx;height:%dpx;align-items:center", captionsTop, Height-captionsTop)
	size, look := min(s.captionSize(), 44), "color:#0f172a"

	if _, light := s.behind(); light {
		look = "color:#fff"
	}

	if s.over() || c.Over {
		place = fmt.Sprintf("top:0;height:%dpx;align-items:end", boxBottom)
		size, look = s.captionSize(), s.boxed()
	}

	css, family := faces(s.CaptionFont)
	left, width := s.captionSpan(c.host)

	return strings.Join([]string{
		`<!doctype html><html lang="` + html.EscapeString(s.Language) + `"><meta charset="utf-8">`,
		"<style>" + css + "*{margin:0}",
		fmt.Sprintf(`body{width:%dpx;height:%dpx;font:600 %dpx/1.28 %s}`, Width, Height, size, family),
		fmt.Sprintf(`div{position:absolute;left:%dpx;width:%dpx;display:flex;justify-content:center;%s}`,
			left, width, place),
		fmt.Sprintf(`p{max-width:%dpx;box-sizing:border-box;text-align:center;text-wrap:balance;%s}</style>`,
			min(width-80, 1600), look),
		fmt.Sprintf(`<div><p dir="auto">%s</p></div>`, html.EscapeString(c.Text)), snug,
	}, "")
}
