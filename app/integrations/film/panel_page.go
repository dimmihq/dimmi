/*
|--------------------------------------------------------------------------
| The Panel Beside The Host
|--------------------------------------------------------------------------
|
| What a host lists stands in a panel beside them, in the color of the
| video. It has the words of a slide and fewer of them: a title and its
| points, which come in as the host gets to each.
|
*/

package film

import (
	"fmt"
	"html"
	"math"
	"slices"
	"strings"
)

/*
panelStyle is the CSS of the words in a panel. The colors are filled in by
the style.
*/
const panelStyle = `*{margin:0;box-sizing:border-box}
body{width:1920px;height:1080px;font-family:%s;color:%s}
main{position:absolute;left:%dpx;top:0;width:%dpx;height:1080px;padding:96px 56px 96px 64px;display:flex;
flex-direction:column;justify-content:center;gap:52px}
.hide{visibility:hidden}
.kicker{font-size:25px;font-weight:600;letter-spacing:.09em;text-transform:uppercase;opacity:.78;margin-bottom:22px}
h1{font-size:62px;line-height:1.1;font-weight:650;letter-spacing:-.025em;text-wrap:balance;overflow-wrap:break-word}
.list{display:grid;gap:34px}
.point{display:flex;gap:24px}
.mark{flex:none;width:14px;height:14px;margin-top:17px;background:currentColor}
.steps .mark{width:auto;height:auto;margin:0;background:none;font-size:37px;line-height:1.3;font-weight:600;opacity:.7}
.name{font-size:37px;line-height:1.3;font-weight:600;text-wrap:pretty;overflow-wrap:anywhere}
.text{font-size:28px;line-height:1.4;opacity:.84;margin-top:6px;text-wrap:pretty}`

/*
Backdrop is the color of the wall behind a host who takes turns with the
product: a quiet tone of the color of the video, so that the panel stands
out from it and skin looks like skin.
*/
func Backdrop(accent string) string {
	const (
		much = 0.15
		gray = 190
	)

	c, err := parse(accent)
	if err != nil {
		c, _ = parse(DefaultAccent)
	}

	/* The rest is a gray without a hue, or a blue wall would turn violet. */
	tone := func(v uint8) uint8 { return uint8(math.Round(float64(v)*much + gray*(1-much))) }

	return fmt.Sprintf("#%02x%02x%02x", tone(c.R), tone(c.G), tone(c.B))
}

/*
PanelBack is the page behind the words of every panel.
*/
func (s Style) PanelBack() string {
	return fmt.Sprintf(`<!doctype html><style>*{margin:0}body{width:%dpx;height:%dpx;`+
		`background:linear-gradient(160deg,rgba(255,255,255,.07),rgba(0,0,0,.07)),%s}</style>`, Width, Height, s.Accent)
}

/*
PanelPage is the page with one part of a slide as a panel shows it, counted
as SlidePage does.
*/
func (s Style) PanelPage(slide Slide, part int) string {
	only := func(n int) string {
		if n == part {
			return ""
		}

		return " hide"
	}

	var points strings.Builder

	for i, p := range slide.Points {
		mark := box("mark", "")
		if slide.Layout == LayoutSteps {
			mark = box("mark", fmt.Sprintf("%d.", i+1))
		}

		points.WriteString(box("point"+only(i+1), mark+box("", tagged("name", p.Title)+tagged("text", p.Text))))
	}

	ink := "#fff"
	if c, _ := parse(s.Accent); brightness(c) >= darkText {
		ink = "#0f172a"
	}

	direction := "ltr"
	if slices.Contains(strings.Fields(rightToLeft), s.Language) {
		direction = "rtl"
	}

	return strings.Join([]string{
		`<!doctype html><html lang="` + html.EscapeString(s.Language) + `" dir="` + direction + `">`,
		`<meta charset="utf-8">`,
		"<style>" + fmt.Sprintf(panelStyle, fonts, ink, panelFrom, Width-panelFrom) + "</style>",
		`<main class="` + html.EscapeString(slide.Layout) + `">`,
		box(only(0), tagged("kicker", slide.Kicker)+`<h1 dir="auto">`+html.EscapeString(slide.Title)+"</h1>"),
		box("list "+slide.Layout, points.String()), "</main>", fitted,
	}, "")
}
