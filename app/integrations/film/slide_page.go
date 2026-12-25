package film

import (
	"encoding/base64"
	"fmt"
	"html"
	"slices"
	"strings"
)

/*
slideStyle is the CSS all slides share. The colors are filled in by the
style: ink is what words are written in, card what is behind a point.
*/
const slideStyle = `*{margin:0;box-sizing:border-box}
body{width:1920px;height:%dpx;font-family:%s;color:var(--ink);--ink:%s;--soft:%s;--card:%s;--line:%s;
--accent:%s;--on:%s;--tint:%s}
main{height:100%%;padding:64px 120px;display:flex;flex-direction:column;justify-content:center;gap:56px}
.hide{visibility:hidden}
.kicker{font-size:34px;font-weight:600;color:var(--soft);margin-bottom:18px}
h1{font-size:84px;line-height:1.08;font-weight:700;letter-spacing:-.025em;text-wrap:balance;max-width:1500px}
.title h1{font-size:128px;line-height:1.03;letter-spacing:-.035em}
.title .kicker{font-size:42px;margin-bottom:28px}
.title{text-align:center;align-items:center}
.list{display:grid;gap:22px}
main>.list:has(.point:nth-child(4)){grid-template-columns:1fr 1fr}
.point{display:flex;gap:28px;align-items:center;background:var(--card);border:1px solid var(--line);
border-radius:22px;padding:26px 36px}
.mark{flex:none;width:60px;height:60px;border-radius:50%%;background:var(--accent);color:var(--on);display:grid;
place-items:center;font-size:30px;font-weight:700}
.icon{flex:none;width:88px;height:88px;border-radius:24px;display:grid;place-items:center;color:var(--tint);
background:color-mix(in srgb,var(--tint) 13%%,transparent)}
.icon svg{width:56px;height:56px;display:block}
.title .icon{width:148px;height:148px;border-radius:40px;margin:0 auto 44px}.title .icon svg{width:96px;height:96px}
.name{font-size:43px;line-height:1.25;font-weight:650}
.text{font-size:33px;line-height:1.38;color:var(--soft);margin-top:4px;text-wrap:pretty}
.row{display:grid;grid-auto-flow:column;grid-auto-columns:1fr;gap:64px}
.row .point{flex-direction:column;align-items:flex-start;gap:26px;padding:44px 40px;position:relative}
.steps .point+.point::before{content:"";position:absolute;inset-inline-start:-44px;top:66px;width:20px;height:20px;
border-top:5px solid var(--soft);border-inline-end:5px solid var(--soft);transform:rotate(45deg)}
[dir=rtl] .steps .point+.point::before{transform:rotate(-45deg)}
.compare{gap:36px}
.compare .point{padding:56px 52px;min-height:380px}
.compare .name{font-size:58px;color:var(--tint)}.compare .text{font-size:42px;margin-top:16px}
.beside main{display:grid;grid-template-columns:600px 1fr;align-items:center;gap:72px;padding:64px 0;
padding-inline-start:104px;padding-inline-end:72px}
.beside .words{display:grid;gap:36px;align-content:center}
.beside h1{font-size:60px}
.beside .kicker{font-size:28px;margin-bottom:12px}
.beside .title h1{font-size:76px;text-align:start}
.beside .point{padding:20px 24px;gap:20px}
.beside .name{font-size:32px}.beside .text{font-size:26px}
.beside .mark{width:42px;height:42px;font-size:22px}
.beside .icon{width:64px;height:64px;border-radius:18px}.beside .icon svg{width:40px;height:40px}
.beside .title .icon{margin:0 0 28px}
.beside img{width:100%%;display:block;border-radius:18px;
box-shadow:0 0 0 1px rgba(15,23,42,.08),0 4px 12px rgba(15,23,42,.10),0 18px 50px rgba(15,23,42,.22)}`

/*
rightToLeft are the languages written from the right.
*/
const rightToLeft = "ar he fa ur"

/*
slideHeight is how much of the video a slide fills: what captions need is
left free.
*/
func (s Style) slideHeight() int {
	switch s.Captions {
	case CaptionsBelow:
		return captionsTop
	case CaptionsBox:
		return boxTop
	default:
		return Height
	}
}

/*
SlideBack is the page behind every slide.
*/
func (s Style) SlideBack() string {
	css, _ := s.behind()
	if s.Backdrop == BackdropNone {
		css = "radial-gradient(120% 120% at 15% 0%,#20242e 0%,#0d0f14 60%)"
	}

	return fmt.Sprintf(`<!doctype html><style>*{margin:0}body{width:%dpx;height:%dpx;background:%s}</style>`,
		Width, Height, css)
}

/*
SlidePage is the page with one part of a slide and nothing behind it:
part zero is the title with what stands beside it, and part n the nth
point. Every part is where it is on the whole slide. Picture is the
recorded screen the slide shows as a JPEG, empty for none.
*/
func (s Style) SlidePage(slide Slide, part int, picture []byte) string {
	only := func(n int) string {
		if n == part {
			return ""
		}

		return " hide"
	}

	var points strings.Builder

	for i, p := range slide.Points {
		mark := drawing(p.Icon)
		if mark == "" && slide.Layout != LayoutCompare {
			mark = fmt.Sprintf(`<div class="mark">%d</div>`, i+1)
		}

		points.WriteString(box("point"+only(i+1), mark+box("", tagged("name", p.Title)+tagged("text", p.Text))))
	}

	icon := ""
	if slide.Layout == LayoutTitle {
		icon = drawing(slide.Icon)
	}

	head := box(only(0), icon+tagged("kicker", slide.Kicker)+`<h1 dir="auto">`+html.EscapeString(slide.Title)+"</h1>")

	list := ""
	if len(slide.Points) > 0 {
		list = box(arrangement(slide.Layout), points.String())
	}

	body, beside := head+list, ""
	if len(picture) > 0 {
		beside = "beside"
		shown := `<img src="data:image/jpeg;base64,` + base64.StdEncoding.EncodeToString(picture) + `">`
		body = box("words", body) + box(only(0), shown)
	}

	direction := "ltr"
	if slices.Contains(strings.Fields(rightToLeft), s.Language) {
		direction = "rtl"
	}

	return `<!doctype html><html lang="` + html.EscapeString(s.Language) + `" dir="` + direction +
		`"><meta charset="utf-8"><style>` + s.slideCSS() + `</style><body class="` + beside + `"><main class="` +
		slide.Layout + `">` + body + "</main>" + fitted
}

/*
fitted makes a slide that holds more than there is room for smaller as a
whole. Every part of it is painted with the same words, so all of them
shrink alike.
*/
const fitted = `<script>document.fonts.ready.then(() => {
  const main = document.querySelector("main"), parts = Array.from(main.children, (el) => el.getBoundingClientRect());
  const tall = Math.max(...parts.map((r) => r.bottom)) - Math.min(...parts.map((r) => r.top)) + 72;
  if (tall > main.clientHeight) main.style.transform = "scale(" + main.clientHeight / tall + ")";
});</script>`

/*
drawing is an icon by its name, nothing when there is none.
*/
func drawing(icon string) string {
	paths := icons()[icon]
	if paths == "" {
		return ""
	}

	return box("icon", `<svg viewBox="0 0 256 256" fill="currentColor">`+paths+"</svg>")
}

/*
arrangement is how points are laid out.
*/
func arrangement(layout string) string {
	if layout == LayoutSteps || layout == LayoutCompare {
		return "row " + layout
	}

	return "list"
}

/*
tagged is a line of a slide, nothing when it is empty.
*/
func tagged(class, text string) string {
	if strings.TrimSpace(text) == "" {
		return ""
	}

	return `<div class="` + class + `" dir="auto">` + html.EscapeString(text) + "</div>"
}

/*
box puts a part of the page in an element of its own.
*/
func box(class, inside string) string { return `<div class="` + class + `">` + inside + "</div>" }

/*
slideCSS fills the style's colors in.
*/
func (s Style) slideCSS() string {
	ink, soft, card, line := "#0f172a", "rgba(15,23,42,.68)", "rgba(255,255,255,.78)", "rgba(15,23,42,.07)"
	if _, light := s.behind(); light {
		ink, soft, card, line = "#fff", "rgba(255,255,255,.76)", "rgba(255,255,255,.10)", "rgba(255,255,255,.16)"
	}

	accent, on, tint := s.Accent, "#fff", ink
	if c, _ := parse(s.Accent); brightness(c) >= darkText {
		on = "#0f172a"
	} else if ink != "#fff" {
		tint = accent
	}

	/* The accent cannot be seen on itself. */
	if s.Backdrop == BackdropBrand {
		accent, on, tint = ink, s.Accent, ink
	}

	return fmt.Sprintf(slideStyle, s.slideHeight(), fonts, ink, soft, card, line, accent, on, tint)
}
