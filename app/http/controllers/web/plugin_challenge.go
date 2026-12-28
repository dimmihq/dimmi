/*
|--------------------------------------------------------------------------
| Plugin Challenge
|--------------------------------------------------------------------------
|
| OpenAI lists a plugin only after it finds its token on the server the
| plugin connects to. The token is public and proves nothing else. An
| install without one answers 404.
|
*/

package web

import (
	"io"

	fhttp "github.com/dimmihq/dimmi/framework/http"
)

/*
PluginChallengeController answers with Token, the one OpenAI gave.
*/
type PluginChallengeController struct {
	Token string
}

/*
Show sends the token alone, as plain text.
*/
func (c *PluginChallengeController) Show(w fhttp.ResponseWriter, _ *fhttp.Request) {
	if c.Token == "" {
		w.WriteHeader(fhttp.StatusNotFound)

		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = io.WriteString(w, c.Token)
}
