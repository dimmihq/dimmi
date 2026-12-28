/*
|--------------------------------------------------------------------------
| Card Font
|--------------------------------------------------------------------------
|
| The cards that Claude and ChatGPT show are written in dimmi's typeface.
| They run in a sandbox with no origin of its own, so the font is open to
| every origin. It is public, like the page that asks for it.
|
*/

package web

import (
	fhttp "github.com/dimmihq/dimmi/framework/http"
)

/*
CardFontController sends Font, a WOFF2 file.
*/
type CardFontController struct {
	Font []byte
}

/*
Show sends the font, which clients may keep for a month.
*/
func (c *CardFontController) Show(w fhttp.ResponseWriter, _ *fhttp.Request) {
	w.Header().Set("Content-Type", "font/woff2")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Cross-Origin-Resource-Policy", "cross-origin")
	w.Header().Set("Cache-Control", "public, max-age=2592000")
	_, _ = w.Write(c.Font)
}
