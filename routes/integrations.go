/*
|--------------------------------------------------------------------------
| Integration Routes
|--------------------------------------------------------------------------
|
| The tools a workspace connects. Reading them takes settings:read;
| disconnecting one takes settings:write, and the action checks
| integrations:manage. Installing a tool and connecting one's own
| account start from the person's own browser only, never a token, since
| the provider sends that same browser back to the callback, which
| counts only in the session that started. Installing also needs a
| verified email where the install requires one.
|
| An install can also start from the provider's own site, such as the
| Slack Marketplace, signed in or not, at /slack/install. Its grant waits
| as the browser's pending installation, which that browser reads while
| still signed out and, once signed in, attaches to a workspace.
|
*/

package routes

import (
	"sync"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/routing"

	"github.com/dimmihq/dimmi/app"
	"github.com/dimmihq/dimmi/app/enums"
	v1 "github.com/dimmihq/dimmi/app/http/controllers/api/v1"
	"github.com/dimmihq/dimmi/app/http/controllers/web"
)

/*
integrationRoutes declares the integrations' API routes.
*/
func integrationRoutes(api *routing.Router, a *app.App) {
	acts := a.Actions.Integrations
	providers := &v1.IntegrationProviderController{List: acts.List}
	c := &v1.IntegrationController{List: acts.List, Disconnect: acts.Disconnect, IDs: a.IDs}

	api.Group("", func(r *routing.Router) {
		r.Middleware("csrf", "session", "auth", "workspace", "access.policy", "api.throttle")

		routing.Get(r, "/integration-providers", "integration-providers.index", providers.Index).
			Ability("settings:read")
		routing.Get(r, "/integrations", "integrations.index", c.Index).Ability("settings:read").Query(
			routing.QueryParam{Name: "filter[provider]", Description: "Only installations of this provider."},
		)
		routing.Get(r, "/integrations/{integration}", "integrations.show", c.Show).Ability("settings:read")
		routing.Delete(r, "/integrations/{integration}", "integrations.destroy", c.Destroy).
			Ability("settings:write").Status(fhttp.StatusAccepted)
	})

	installs := &v1.IntegrationInstallationController{Start: acts.StartInstallation}
	grants := &v1.IntegrationMemberGrantController{
		Start: acts.StartMemberGrant, Revoke: acts.RevokeMemberGrant, IDs: a.IDs,
	}

	api.Group("", func(r *routing.Router) {
		r.Middleware("csrf", "session", "auth:user", "workspace", "access.policy", "api.throttle")

		routing.Post(r, "/integrations/{provider}/installations", "integrations.installations.store",
			installs.Store).Internal().Middleware("verified").Status(fhttp.StatusOK)
		routing.Post(r, "/integrations/{integration}/member-grants", "integrations.member-grants.store",
			grants.Store).Internal().Status(fhttp.StatusOK)
		routing.Delete(r, "/integrations/{integration}/member-grants/{grant}",
			"integrations.member-grants.destroy", grants.Destroy).Internal().Status(fhttp.StatusNoContent)
	})

	pendingRoutes(api, a)
}

/*
pendingRoutes declares the routes of the browser's pending installation:
reading it needs only the install cookie that names it, listing where
it can go a signed-in user, and attaching it what an install from the
app needs.
*/
func pendingRoutes(api *routing.Router, a *app.App) {
	acts := a.Actions.Integrations
	pending := &v1.PendingIntegrationController{Pending: acts.Pending, List: acts.List, Cookies: a.Cookies}

	api.Group("", func(r *routing.Router) {
		r.Middleware("csrf", "session")

		routing.Get(r, "/integrations/{provider}/pending", "integrations.pending.show", pending.Show).Internal()
	})

	api.Group("", func(r *routing.Router) {
		r.Middleware("csrf", "session", "auth:user", "api.throttle")

		routing.Get(r, "/integrations/{provider}/pending/workspaces", "integrations.pending.workspaces.index",
			pending.Workspaces).Internal()
	})

	api.Group("", func(r *routing.Router) {
		r.Middleware("csrf", "session", "auth:user", "workspace", "access.policy", "api.throttle")

		routing.Post(r, "/integrations/{provider}/pending/attachments",
			"integrations.pending.attachments.store", pending.Attach).
			Internal().Middleware("verified").Status(fhttp.StatusOK)
	})
}

/*
Integrations declares the page providers send the browser back to, and
the address installs from Slack's own site start at. Every callback but
an install from the provider's site, which its install cookie proves,
runs through the signed-in user's guard, as it always has.
*/
func Integrations(a *app.App) {
	callback := &web.IntegrationOAuthCallbackController{
		Complete: a.Actions.Integrations.CompleteCallback, Cookies: a.Cookies, Errors: a.Errors,
		SignedIn: sync.OnceValues(func() ([]fhttp.Middleware, error) { return a.Kernel.Resolve("auth:user") }),
	}
	direct := &web.DirectInstallController{
		Start: a.Actions.Integrations.StartDirect, Provider: string(enums.IntegrationProviderSlack),
		Cookies: a.Cookies, Errors: a.Errors,
	}

	a.Router.Group("", func(browser *routing.Router) {
		browser.Middleware("csp", "session")

		browser.Handle(fhttp.MethodGet, "/integrations/{provider}/callback", "integrations.callback",
			fhttp.HandlerFunc(callback.Invoke))
	})

	a.Router.Group("", func(browser *routing.Router) {
		browser.Middleware("csp")

		browser.Handle(fhttp.MethodGet, "/slack/install", "integrations.slack.install",
			fhttp.HandlerFunc(direct.Invoke))
	})
}
