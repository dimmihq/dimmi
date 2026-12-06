/*
|--------------------------------------------------------------------------
| Integration OAuth Callback Controller
|--------------------------------------------------------------------------
|
| GET /integrations/{provider}/callback is where a provider sends the
| browser back after an install or a teammate's grant. It only counts in
| the browser session that started the attempt. The browser lands on
| the page it came from, with the installation it connected or the code
| of what went wrong; a callback that cannot count at all, expired,
| reused or opened elsewhere, shows a page asking to start again.
|
| An install started from the provider's own site is bound to the
| browser's install cookie instead, and may come back signed out: its
| grant waits as a pending installation, and the browser lands on the
| page that attaches it to a workspace. Every other attempt finishes
| only for the signed-in user, through the same guard as before.
|
*/

package web

import (
	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/session"

	"github.com/dimmihq/dimmi/app/actions/integrations"
	appauth "github.com/dimmihq/dimmi/app/auth"
)

/*
IntegrationOAuthCallbackController finishes installs and grants.
SignedIn returns the middleware every attempt but an install from the
provider's site runs through: the signed-in user's guard.
*/
type IntegrationOAuthCallbackController struct {
	Complete *integrations.CompleteCallback
	Cookies  appauth.Cookies
	SignedIn func() ([]fhttp.Middleware, error)
	Errors   fhttp.Errors
}

/*
Invoke finishes the attempt and sends the browser on.
*/
func (c *IntegrationOAuthCallbackController) Invoke(w fhttp.ResponseWriter, r *fhttp.Request) {
	provider := r.PathValue("provider")

	token := c.Cookies.InstallToken(r)
	if token != "" && c.Complete.OAuth.Bound(r.Context(), provider, integrations.DirectBinding(token),
		r.URL.Query().Get("state")) {
		c.direct(w, r, token)

		return
	}

	middleware, err := c.SignedIn()
	if err != nil {
		c.Errors.Render(w, r, err)

		return
	}

	fhttp.Chain(fhttp.HandlerFunc(c.finish), middleware...).ServeHTTP(w, r)
}

/*
finish completes an attempt in the browser session that started it.
*/
func (c *IntegrationOAuthCallbackController) finish(w fhttp.ResponseWriter, r *fhttp.Request) {
	var binding string
	if s, ok := session.From(r.Context()); ok {
		binding = s.ID().String()
	}

	result, err := c.Complete.Handle(r.Context(), integrations.CallbackInput{
		Provider: r.PathValue("provider"), Binding: binding, Query: r.URL.Query(),
	})
	if err != nil {
		c.Errors.Render(w, r, err)

		return
	}

	redirect(w, result.Location())
}

/*
direct completes an install started from the provider's site in the
browser the install cookie names, keeping the cookie for as long as the
grant waits, or dropping it when nothing waits.
*/
func (c *IntegrationOAuthCallbackController) direct(w fhttp.ResponseWriter, r *fhttp.Request, token string) {
	result, err := c.Complete.Handle(r.Context(), integrations.CallbackInput{
		Provider: r.PathValue("provider"), Binding: integrations.DirectBinding(token), Browser: token,
		Query: r.URL.Query(),
	})
	if err != nil {
		c.Errors.Render(w, r, err)

		return
	}

	lifetime := integrations.PendingTTL
	if !result.Pending {
		lifetime = 0
	}

	setCookie(w, c.Cookies.InstallCookie(token, lifetime))
	redirect(w, result.Location())
}
