/*
|--------------------------------------------------------------------------
| MCP Route
|--------------------------------------------------------------------------
|
| AI agents reach dimmi at /mcp with an OAuth access token from signing
| in, or a personal access token: the credentials the REST API takes.
| It offers the tools of a team's daily work and runs each call through
| the API itself, so an agent can do exactly what the token's owner
| could through the API, and nothing more. Only the application's own
| origin may call it from a browser. The dimmi plugin for Claude
| connects to it, and the store holds its address, so it never moves.
|
| /mcp/openai is the same work for ChatGPT, cut into the smaller tools
| OpenAI's store asks for. Its listing holds that address.
|
| /mcp/all is the same server with every API operation as a tool, for
| agents that set a workspace up and clients that search their tools.
|
*/

package routes

import (
	"net/http"

	fauth "github.com/dimmihq/dimmi/framework/auth"
	"github.com/dimmihq/dimmi/framework/mcp"

	"github.com/dimmihq/dimmi/app"
	"github.com/dimmihq/dimmi/app/ai/operator"
	appauth "github.com/dimmihq/dimmi/app/auth"
	"github.com/dimmihq/dimmi/app/http/controllers/web"
	"github.com/dimmihq/dimmi/app/mcpserver"
)

/*
Where the server with the everyday tools lives, the one with the same
work for ChatGPT, and the one with a tool for every operation.
*/
const (
	mcpPath       = "/mcp"
	mcpOpenAIPath = "/mcp/openai"
	mcpAllPath    = "/mcp/all"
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
	a.Router.Handle(http.MethodPost, mcpPath, "mcp.store", mcpHandler(a, mcpResourcePath, mcpserver.Everyday()))
	a.Router.Handle(http.MethodPost, mcpOpenAIPath, "mcp.openai.store",
		mcpHandler(a, mcpOpenAIResourcePath, mcpserver.OpenAI()))
	a.Router.Handle(http.MethodPost, mcpAllPath, "mcp.all.store", mcpHandler(a, mcpAllResourcePath, nil))

	font := &web.CardFontController{Font: mcpserver.CardFont}
	a.Router.Handle(http.MethodGet, mcpserver.CardFontPath, "mcp.font", http.HandlerFunc(font.Show))

	challenge := &web.PluginChallengeController{Token: a.Config.Plugins.OpenAIChallenge}
	a.Router.Handle(http.MethodGet, openAIChallengePath, "plugins.openai-challenge", http.HandlerFunc(challenge.Show))
}

/*
mcpHandler serves the selection's tools, or every one without it, to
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
			Selection: selection, URL: a.Application.Config.App.URL, Chapters: guideChapters(),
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

/*
guideChapters teach an agent to write what a schema cannot describe.
*/
func guideChapters() []mcpserver.Chapter {
	return []mcpserver.Chapter{
		{
			Topic: "workflows", Useful: "every trigger, step and path a workflow may have, before writing one",
			Text: operator.WorkflowGuide(),
		},
		{
			Topic: "series", Useful: "every step and path a series may have, before writing one",
			Text: operator.SeriesGuide(),
		},
		{
			Topic: "screenshots",
			Useful: "pictures of the product for help articles: what must be set up, how to ask Operator and what " +
				"to tell the person, before writing a how-to article",
			Text: mcpserver.MediaGuide(),
		},
	}
}
