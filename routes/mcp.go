/*
|--------------------------------------------------------------------------
| MCP Route
|--------------------------------------------------------------------------
|
| AI agents reach dimmi at /mcp with an OAuth access token from signing
| in, or a personal access token: the credentials the REST API takes.
| The server behind it offers every API operation the token allows as a
| tool and runs each call through the API itself, so an agent can do
| exactly what the token's owner could through the API, and nothing more. Only the application's own origin
| may call it from a browser.
|
| /mcp/support is the same server with only the tools of daily support
| work. The dimmi plugin for Claude and ChatGPT connects to it. Plugin
| stores hold its address, so it never moves.
|
*/

package routes

import (
	"net/http"

	fauth "github.com/dimmihq/dimmi/framework/auth"
	"github.com/dimmihq/dimmi/framework/mcp"

	"github.com/dimmihq/dimmi/app"
	appauth "github.com/dimmihq/dimmi/app/auth"
	"github.com/dimmihq/dimmi/app/http/controllers/web"
	"github.com/dimmihq/dimmi/app/mcpserver"
)

/*
Where the server with every tool lives, and the one for support work.
*/
const (
	mcpPath        = "/mcp"
	mcpSupportPath = "/mcp/support"
)

/*
openAIChallengePath is where OpenAI reads the token that proves who runs
this server, before it lists a plugin that connects to it.
*/
const openAIChallengePath = "/.well-known/openai-apps-challenge"

/*
mcpMaxBody caps one MCP message, generous for any tool's arguments.
*/
const mcpMaxBody = 1 << 20

/*
MCP declares the MCP endpoints.
*/
func MCP(a *app.App) {
	a.Router.Describe(mcpserver.DescribeAPI)
	a.Router.Handle(http.MethodPost, mcpPath, "mcp.store", mcpHandler(a, mcpResourcePath, nil))
	a.Router.Handle(http.MethodPost, mcpSupportPath, "mcp.support.store",
		mcpHandler(a, mcpSupportResourcePath, mcpserver.Support()))

	challenge := &web.PluginChallengeController{Token: a.Config.Plugins.OpenAIChallenge}
	a.Router.Handle(http.MethodGet, openAIChallengePath, "plugins.openai-challenge", http.HandlerFunc(challenge.Show))
}

/*
mcpHandler serves the selection's tools, every tool without one, to
callers with a token, and points the rest at the metadata.
*/
func mcpHandler(a *app.App, metadataPath string, selection *mcpserver.Selection) http.Handler {
	tokens := fauth.BearerGuard(
		&appauth.TokenGuard{DB: a.DB, Tokens: a.Tokens},
		&appauth.OAuthGuard{DB: a.DB, Server: a.Authorizer.Resolver()},
	)
	build := func() (*mcp.Server, error) {
		return mcpserver.New(mcpserver.Options{
			Router: a.Router, Sealer: a.Encrypter, Clock: a.Clock, Errors: a.Errors, Version: a.Version,
			Selection: selection,
			API: func() (http.Handler, error) {
				routes, err := a.Router.Handler()
				if err != nil {
					return nil, err
				}

				return a.Kernel.Handler(routes), nil
			},
		})
	}

	return mcpserver.Handler(build, mcp.Options{
		MaxBody: mcpMaxBody, Auth: tokens, AllowedOrigins: []string{a.Application.Config.App.URL},
		ResourceMetadata: a.Application.Config.App.URL + metadataPath,
	}, a.Errors)
}
