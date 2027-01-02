/*
|--------------------------------------------------------------------------
| OAuth Routes
|--------------------------------------------------------------------------
|
| Agents and their apps sign in through OAuth. The server's own endpoints
| live at the application's root: its metadata, the token, revocation
| and registration endpoints. Protected resource metadata tells an MCP
| client that finds /mcp locked where to sign in. The person approves
| or refuses an app on the authorization page, backed by the consent API
| on their own session, and sees and disconnects their apps from the API
| too.
|
*/

package routes

import (
	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/mcp"
	"github.com/dimmihq/dimmi/framework/routing"

	"github.com/dimmihq/dimmi/app"
	"github.com/dimmihq/dimmi/app/actions/oauthapps"
	appauth "github.com/dimmihq/dimmi/app/auth"
	v1 "github.com/dimmihq/dimmi/app/http/controllers/api/v1"
	"github.com/dimmihq/dimmi/app/mcpserver"
)

/*
mcpResourcePath is where the protected resource metadata of /mcp lives.
*/
const mcpResourcePath = "/.well-known/oauth-protected-resource" + mcpPath

/*
mcpOpenAIResourcePath is where the protected resource metadata of
/mcp/openai lives.
*/
const mcpOpenAIResourcePath = "/.well-known/oauth-protected-resource" + mcpOpenAIPath

/*
mcpAllResourcePath is where the protected resource metadata of /mcp/all
lives.
*/
const mcpAllResourcePath = "/.well-known/oauth-protected-resource" + mcpAllPath

/*
OAuth declares the OAuth server's endpoints and the protected resource
metadata.
*/
func OAuth(a *app.App) {
	a.Authorizer.Routes(a.Router)

	everyday := resource(a, mcpPath, append(mcpserver.Everyday().Scopes, appauth.OfflineAccess))
	a.Router.Handle(fhttp.MethodGet, mcpResourcePath, "oauth.resource.mcp", everyday)
	a.Router.Handle(fhttp.MethodGet, "/.well-known/oauth-protected-resource", "oauth.resource", everyday)
	a.Router.Handle(fhttp.MethodGet, mcpOpenAIResourcePath, "oauth.resource.mcp-openai",
		resource(a, mcpOpenAIPath, append(mcpserver.OpenAI().Scopes, appauth.OfflineAccess)))
	a.Router.Handle(fhttp.MethodGet, mcpAllResourcePath, "oauth.resource.mcp-all",
		resource(a, mcpAllPath, appauth.OAuthScopes()))
}

/*
resource serves the metadata of the MCP server at path, which asks for
the scopes its tools need and no more.
*/
func resource(a *app.App, path string, scopes []string) fhttp.Handler {
	return mcp.ProtectedResourceHandler(mcp.ResourceMetadata{
		Resource: a.Application.Config.App.URL + path, AuthorizationServer: a.Authorizer.Issuer(),
		Scopes: scopes, Name: "dimmi",
	})
}

/*
oauthAppRoutes declares the consent API and the person's connected
apps, on their own session.
*/
func oauthAppRoutes(api *routing.Router, a *app.App) {
	c := &v1.OAuthAppController{
		Authorize: &oauthapps.Authorize{DB: a.DB, Server: a.Authorizer, Defaults: a.ConnectionInitializers},
		Connected: &oauthapps.Connected{DB: a.DB, Server: a.Authorizer},
		IDs:       a.IDs,
	}

	api.Group("", func(user *routing.Router) {
		user.Middleware("csrf", "session", "auth:user", "api.throttle")
		user.Internal()

		routing.Get(user, "/oauth/authorization", "oauth.authorization.show", c.Show)
		routing.Post(user, "/oauth/authorizations", "oauth.authorizations.store", c.Store).Status(fhttp.StatusOK)
		routing.Get(user, "/user/connected-apps", "user.connected-apps.index", c.Index)
		routing.Delete(user, "/user/connected-apps/{app}", "user.connected-apps.destroy", c.Destroy).
			Status(fhttp.StatusNoContent)
	})
}
