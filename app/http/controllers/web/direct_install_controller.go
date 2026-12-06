/*
|--------------------------------------------------------------------------
| Direct Install Controller
|--------------------------------------------------------------------------
|
| GET /slack/install is the address a tool's own site sends people to,
| such as the Slack Marketplace's install button or an Add to Slack
| button: it sends the browser straight on to the provider's consent
| page, signed in or not. The attempt belongs to the browser through a
| fresh install cookie, which outlives signing in or signing up. A
| server without the provider's shared app answers as if the address
| did not exist.
|
| A browser with an install still waiting keeps its cookie. Another
| site linking here cannot start over that install: the browser goes
| back to finish the one waiting. Opened from this site or typed in, the
| address starts again under the same cookie.
|
*/

package web

import (
	fhttp "github.com/dimmihq/dimmi/framework/http"

	"github.com/dimmihq/dimmi/app/actions/integrations"
	appauth "github.com/dimmihq/dimmi/app/auth"
)

/*
DirectInstallController starts installs from a provider's site.
*/
type DirectInstallController struct {
	Start    *integrations.StartDirectInstall
	Provider string
	Cookies  appauth.Cookies
	Errors   fhttp.Errors
}

/*
Invoke starts the attempt and sends the browser to the provider.
*/
func (c *DirectInstallController) Invoke(w fhttp.ResponseWriter, r *fhttp.Request) {
	token := c.Cookies.InstallToken(r)
	waiting := token != "" && c.Start.Waiting(r.Context(), c.Provider, token)

	if waiting && !fromHere(r) {
		redirect(w, integrations.FinishPage(c.Provider))

		return
	}

	if !waiting {
		token = integrations.NewBrowserToken()
	}

	authURL, err := c.Start.Handle(r.Context(), c.Provider, token)
	if err != nil {
		c.Errors.Render(w, r, err)

		return
	}

	if !waiting {
		setCookie(w, c.Cookies.InstallCookie(token, integrations.PendingTTL))
	}

	redirect(w, authURL)
}

/*
fromHere reports whether the browser says the request came from this
site or from the person typing or bookmarking the address.
*/
func fromHere(r *fhttp.Request) bool {
	switch r.Header.Get("Sec-Fetch-Site") {
	case "same-origin", "same-site", "none":
		return true
	default:
		return false
	}
}
