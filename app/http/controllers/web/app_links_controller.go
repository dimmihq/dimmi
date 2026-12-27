/*
|--------------------------------------------------------------------------
| App Links
|--------------------------------------------------------------------------
|
| The files Apple and Google read to learn that the dimmi app may open
| links to this server, so a link in an email or a chat goes to the app
| on a phone that has it. Only the install that publishes the app has
| something to say here. Any other answers 404.
|
*/

package web

import (
	"encoding/json"

	fhttp "github.com/dimmihq/dimmi/framework/http"

	"github.com/dimmihq/dimmi/config"
)

/*
AppLinksController serves both files from the app's identity in Config.
*/
type AppLinksController struct {
	Config config.PhonePushConfig
}

/*
Apple names the pages an iPhone opens in the app: conversations and
tickets. Every other page stays in the browser.
*/
func (c *AppLinksController) Apple(w fhttp.ResponseWriter, _ *fhttp.Request) {
	apple := c.Config.Apple
	if apple.TeamID == "" {
		w.WriteHeader(fhttp.StatusNotFound)
		return
	}
	sendJSON(w, map[string]any{"applinks": map[string]any{"details": []any{map[string]any{
		"appIDs":     []string{apple.TeamID + "." + apple.AppID},
		"components": []any{map[string]string{"/": "/d/*/conv_*"}, map[string]string{"/": "/d/*/tkt_*"}},
	}}}})
}

/*
Google names the Android app. The app itself says which pages it opens.
*/
func (c *AppLinksController) Google(w fhttp.ResponseWriter, _ *fhttp.Request) {
	google := c.Config.Google
	if len(google.Certificates) == 0 {
		w.WriteHeader(fhttp.StatusNotFound)
		return
	}
	sendJSON(w, []any{map[string]any{
		"relation": []string{"delegate_permission/common.handle_all_urls"},
		"target": map[string]any{
			"namespace": "android_app", "package_name": google.AppID, "sha256_cert_fingerprints": google.Certificates,
		},
	}})
}

func sendJSON(w fhttp.ResponseWriter, body any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(body)
}
