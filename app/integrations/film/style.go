/*
|--------------------------------------------------------------------------
| How A Video Looks
|--------------------------------------------------------------------------
|
| A style is a few choices, each with a name: what is behind the product,
| where captions go and the color things are pointed out in. The parts
| that are not the product are web pages, painted once by the browser
| that is there anyway, so every script is shaped right and the settings
| page can show a style with the same CSS.
|
*/

package film

import (
	"errors"
	"fmt"
	"html"
	"image/color"
	"slices"
	"strconv"
	"strings"
)

/*
The size of a finished video.
*/
const (
	Width  = 1920
	Height = 1080
)

/*
Where captions go: under the product, in a dark box over it, or nowhere.
The track a player can turn on is made in any case.
*/
const (
	CaptionsBelow = "below"
	CaptionsBox   = "box"
	CaptionsOff   = "off"
)

/*
What is behind the product. None fills the video with the product.
*/
const (
	BackdropSoft   = "soft"
	BackdropSunset = "sunset"
	BackdropNight  = "night"
	BackdropPaper  = "paper"
	BackdropBrand  = "brand"
	BackdropNone   = "none"
)

/*
DefaultAccent is the color things are pointed out in when none is set.
*/
const DefaultAccent = "#2563eb"

/*
ErrStyle means a style names something there is not.
*/
var ErrStyle = errors.New("film: there is no such style")

/*
Style is how a video looks. Accent is a color such as #2563eb, Language
the language of the captions, such as en, and Staging where its host is,
empty for a video without one.
*/
type Style struct {
	Backdrop string `json:"backdrop"`
	Captions string `json:"captions"`
	Accent   string `json:"accent"`
	Language string `json:"language"`
	Staging  string `json:"staging,omitempty"`

	/* Whether this is the look of the moments in which a host is beside the product. */
	beside bool
}

/*
Backdrops are all of them, the default first.
*/
func Backdrops() []string {
	return []string{BackdropSoft, BackdropSunset, BackdropNight, BackdropPaper, BackdropBrand, BackdropNone}
}

/*
CaptionPlaces are all of them, the default first.
*/
func CaptionPlaces() []string { return []string{CaptionsBelow, CaptionsBox, CaptionsOff} }

/*
Check fills in what a style leaves open and refuses what does not exist.
*/
func (s Style) Check() (Style, error) {
	s.Backdrop, s.Captions = or(s.Backdrop, BackdropSoft), or(s.Captions, CaptionsBelow)
	s.Accent, s.Language = or(s.Accent, DefaultAccent), or(s.Language, "en")

	if !slices.Contains(Backdrops(), s.Backdrop) || !slices.Contains(CaptionPlaces(), s.Captions) {
		return s, fmt.Errorf("%w: %q with captions %q", ErrStyle, s.Backdrop, s.Captions)
	}

	if s.Staging != "" && !slices.Contains(Stagings(), s.Staging) {
		return s, fmt.Errorf("%w: %q for the host", ErrStyle, s.Staging)
	}

	if _, err := parse(s.Accent); err != nil {
		return s, err
	}

	/* Nothing is under a product that fills the video. */
	if s.Backdrop == BackdropNone && s.Captions == CaptionsBelow {
		s.Captions = CaptionsBox
	}

	return s, nil
}

func or(value, otherwise string) string {
	if value == "" {
		return otherwise
	}

	return value
}

/*
parse reads a color such as #2563eb.
*/
func parse(hex string) (color.RGBA, error) {
	v, err := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 24)
	if err != nil || len(hex) != 7 {
		return color.RGBA{}, fmt.Errorf("%w: %q is not a color", ErrStyle, hex)
	}

	return color.RGBA{R: byte(v >> 16 & 255), G: byte(v >> 8 & 255), B: byte(v & 255), A: 255}, nil
}

/*
Hue tells a color by its place on the color wheel in degrees and how light
it is from 0 to 1, and whether it is too gray to have a hue.
*/
func Hue(hex string) (degrees, light float64, gray bool) {
	c, _ := parse(hex)
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
	most, least := max(r, g, b), min(r, g, b)
	light = (most + least) / 2

	if most-least < 0.12 {
		return 0, light, true
	}

	switch most {
	case r:
		degrees = 60 * (g - b) / (most - least)
	case g:
		degrees = 60*(b-r)/(most-least) + 120
	default:
		degrees = 60*(r-g)/(most-least) + 240
	}

	if degrees < 0 {
		degrees += 360
	}

	return degrees, light, false
}

/*
panel is where the product is in the video, and how round its corners.
*/
type panel struct {
	x, y, width, height int
	radius              float64
}

/*
panel leaves room for what is around the product.
*/
func (s Style) panel() panel {
	switch {
	case s.beside:
		return s.besidePanel()
	case s.Staging == StagingFront:
		return s.frontPanel()
	case s.Backdrop == BackdropNone:
		return panel{width: Width, height: Height}
	case s.Captions == CaptionsBelow:
		return panel{x: 128, y: 32, width: 1664, height: 936, radius: 16}
	default:
		return panel{x: 96, y: 54, width: 1728, height: 972, radius: 16}
	}
}

/*
behind is the CSS of what is behind the product, and whether words on it
are light.
*/
func (s Style) behind() (css string, light bool) {
	switch s.Backdrop {
	case BackdropSunset:
		return "linear-gradient(135deg,#ffe4d6 0%,#ffd1dc 48%,#e3d4ff 100%)", false
	case BackdropNight:
		return "radial-gradient(120% 120% at 15% 0%,#33416b 0%,#172038 48%,#0b1020 100%)", true
	case BackdropPaper:
		return "#eef0f3", false
	case BackdropBrand:
		c, _ := parse(s.Accent)

		return "linear-gradient(135deg,rgba(255,255,255,.16),rgba(0,0,0,.14))," + s.Accent, brightness(c) < darkText
	case BackdropNone:
		return "#000", true
	default:
		return "radial-gradient(90% 90% at 100% 0%,#dbe7ff 0%,transparent 70%)," +
			"radial-gradient(90% 90% at 0% 100%,#ece4ff 0%,transparent 70%),#e6eefb", false
	}
}

/*
From darkText on, words on a color are dark.
*/
const darkText = 150

/*
brightness is how bright a color looks, by the eye's own weights: green
looks brightest, blue darkest.
*/
func brightness(c color.RGBA) float64 {
	return 0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)
}

/*
fonts are what captions are set in. Each script falls to the first one
that has it.
*/
const fonts = `Inter,"Noto Sans","Noto Sans CJK SC","Noto Sans CJK JP","Noto Sans CJK KR",` +
	`"Noto Sans Arabic","Noto Sans Devanagari",sans-serif`

/*
BackPage is the page behind the product, with the product's shadow.
*/
func (s Style) BackPage() string {
	css, _ := s.behind()
	boxes := s.panel().box()

	if s.beside {
		boxes += s.hostAt(HostBeside).box()
	}

	return fmt.Sprintf(`<!doctype html><style>*{margin:0}body{width:%dpx;height:%dpx;background:%s}`+
		`div{position:absolute;background:#fff;`+
		`box-shadow:0 0 0 1px rgba(15,23,42,.08),0 4px 12px rgba(15,23,42,.10),0 18px 50px rgba(15,23,42,.22)}`+
		`</style>%s`, Width, Height, css, boxes)
}

/*
box is the element something is laid on, for its shadow.
*/
func (p panel) box() string {
	return fmt.Sprintf(`<div style="left:%dpx;top:%dpx;width:%dpx;height:%dpx;border-radius:%.0fpx"></div>`,
		p.x, p.y, p.width, p.height, p.radius)
}

/*
The rows captions start at, under the product and in a box over it.
*/
const (
	captionsTop = 968
	boxTop      = 874
)

/*
CaptionPage is the page with one caption on it and nothing behind.
*/
func (s Style) CaptionPage(c Caption) string {
	place, look := fmt.Sprintf("top:%dpx;height:%dpx", captionsTop, Height-captionsTop), "color:#0f172a"
	if _, light := s.behind(); light {
		look = "color:#fff"
	}

	if s.Captions == CaptionsBox || c.Over {
		place = fmt.Sprintf("top:%dpx;height:120px;align-items:end", boxTop)
		look = "color:#fff;background:rgba(10,14,24,.82);border-radius:14px;padding:14px 28px"
	}

	return fmt.Sprintf(`<!doctype html><html lang="%s"><meta charset="utf-8"><style>*{margin:0}`+
		`body{width:%dpx;height:%dpx;font:500 37px/1.28 %s}`+
		`div{position:absolute;left:0;width:100%%;display:flex;justify-content:center;align-items:center;%s}`+
		`p{max-width:1500px;text-align:center;text-wrap:balance;%s}</style><div><p dir="auto">%s</p></div>`,
		html.EscapeString(s.Language), Width, Height, fonts, place, look, html.EscapeString(c.Text))
}

/*
PointerPage is the page with the mouse pointer, pointerFine times its
size so it stays sharp at any place between two pixels.
*/
func PointerPage() string {
	return fmt.Sprintf(`<!doctype html><style>*{margin:0}svg{display:block}</style>`+
		`<svg width="%d" height="%d" viewBox="0 0 28 36">`+
		`<filter id="s" x="-40%%" y="-40%%" width="180%%" height="180%%">`+
		`<feDropShadow dx="0" dy="1" stdDeviation="1" flood-opacity=".45"/></filter>`+
		`<path filter="url(#s)" d="M3 3V25L8.3 20 12 28.5 16 26.7 12.3 18.5H19.5Z" fill="#141418" stroke="#fff" `+
		`stroke-width="1.7" stroke-linejoin="round" paint-order="stroke"/></svg>`,
		pointerWidth*pointerFine, pointerHeight*pointerFine)
}

/*
The pointer's size in the video, how many times finer it is painted, and
where in it the tip is.
*/
const (
	pointerWidth  = 49
	pointerHeight = 63
	pointerFine   = 4
	pointerTip    = 5.0
)
