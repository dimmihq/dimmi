/*
|--------------------------------------------------------------------------
| The MCP Server
|--------------------------------------------------------------------------
|
| dimmi's MCP server is built from its own API: an operation a token can
| call becomes a tool, alone or blended with others of its kind, described from the catalog, checked against
| the same schema, and run through the API handler itself. Operations
| that need a person at a browser are left out, each with its reason.
| The server is built the first time an agent connects, once every route
| is declared, so it always matches the API the binary serves.
|
*/

package mcpserver

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"sync"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/encryption"
	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/http/pagination"
	"github.com/dimmihq/dimmi/framework/mcp"
	"github.com/dimmihq/dimmi/framework/routing"
)

/*
ErrUndocumented marks an API operation offered as a tool without a
catalog entry.
*/
var ErrUndocumented = errors.New("mcpserver: operation has no catalog entry")

/*
Options are what the server is built from: the router whose API it
offers, the handler that serves that API, the sealer of confirmation
tokens, the clock, the error renderer and the version it reports.
Selection chooses the tools and URL is the address people open dimmi at,
which cards link to; without a selection every callable operation is a
tool. Chapters are what the guide teaches besides its own topics.
*/
type Options struct {
	Router  *routing.Router
	API     func() (fhttp.Handler, error)
	Sealer  encryption.Encrypter
	Clock   clock.Clock
	Errors  fhttp.Errors
	Version string

	Selection *Selection
	URL       string
	Chapters  []Chapter
}

/*
New builds the server: the selection's tools, or every callable
operation of the API as one, and the guide.
*/
func New(opts Options) (*mcp.Server, error) {
	doc, err := opts.Router.OpenAPI(apiPrefix)
	if err != nil {
		return nil, fmt.Errorf("read api document: %w", err)
	}

	ops, err := mcp.Operations(doc, callable(opts.Router))
	if err != nil {
		return nil, fmt.Errorf("read api operations: %w", err)
	}

	api, err := opts.API()
	if err != nil {
		return nil, fmt.Errorf("build api handler: %w", err)
	}

	offer := opts.Selection
	if offer != nil && offer.ActionsInDashboard {
		api = withoutActions(api)
	}

	tools, err := toolsOf(ops, offer)
	if err != nil {
		return nil, err
	}

	list, err := offer.list(tools)
	if err != nil {
		return nil, err
	}

	s := mcp.New(mcp.ServerOptions{
		Name: "dimmi", Title: "dimmi", Version: opts.Version, Instructions: offer.instructions(), Errors: opts.Errors,
		Confirm: approvals{sealer: opts.Sealer, clock: opts.Clock, titles: titlesOf(list)}.decide,
	})

	if err := addGuide(s, offer, opts.Chapters); err != nil {
		return nil, err
	}

	if err := offer.addCards(s, opts.URL); err != nil {
		return nil, err
	}

	for _, tool := range list {
		if err := register(s, api, tool); err != nil {
			return nil, err
		}
	}

	return s, nil
}

/*
toolsOf makes the tool of every operation, by name, in words that fit
the selection.
*/
func toolsOf(ops []mcp.Operation, offer *Selection) (map[string]built, error) {
	docs := catalog()
	endpoints := toolsByEndpoint(ops, docs)
	tools := make(map[string]built, len(ops))

	for _, op := range ops {
		doc, ok := docs[op.ID]
		if !ok {
			return nil, fmt.Errorf("%w: %s", ErrUndocumented, op.ID)
		}

		b := offer.trim(build(op, offer.trimDoc(doc), endpoints))
		tools[b.def.Name] = b
	}

	return tools, nil
}

/*
offered is a tool the server lists: one operation of the API, or a blend
of a few.
*/
type offered interface {
	/*
		definition describes the tool.
	*/
	definition() mcp.ToolDef
	/*
		input is the schema of its arguments.
	*/
	input() map[string]any
	/*
		run makes the call with arguments that passed the schema.
	*/
	run(ctx context.Context, api fhttp.Handler, args map[string]any) (any, error)
}

/*
titlesOf are the tools' titles by name, which an approval is asked by.
*/
func titlesOf(list []offered) map[string]string {
	titles := make(map[string]string, len(list))
	for _, tool := range list {
		titles[tool.definition().Name] = tool.definition().Title
	}

	return titles
}

/*
definition describes the tool.
*/
func (b built) definition() mcp.ToolDef {
	return b.def
}

/*
input is the schema of the tool's arguments.
*/
func (b built) input() map[string]any {
	return b.schema
}

/*
run makes the operation's request and renders its answer. A page size
the API refuses as too large is asked again at the largest it allows.
*/
func (b built) run(ctx context.Context, api fhttp.Handler, args map[string]any) (any, error) {
	request := b.names.request(args)

	a, err := call(ctx, api, b.op, request)
	if err != nil {
		return nil, err
	}

	if most, ok := largestPage(a, request[pageSize]); ok {
		request[pageSize] = most

		if a, err = call(ctx, api, b.op, request); err != nil {
			return nil, err
		}
	}

	if a.Status >= fhttp.StatusBadRequest {
		return nil, refusal(b, args, a)
	}

	return render(b.doc, b.def.Name, a), nil
}

/*
largestPage is the page size to ask for instead when the API refused
the one sent for being above its largest.
*/
func largestPage(a mcp.Response, sent any) (string, bool) {
	if a.Status != fhttp.StatusBadRequest {
		return "", false
	}

	body := asMap(a.Decoded())
	most, known := body["max"].(float64)
	size, err := strconv.ParseFloat(fmt.Sprint(sent), 64)

	if body["code"] != pagination.ErrInvalidLimit.Code() || !known || err != nil || size <= most {
		return "", false
	}

	return strconv.Itoa(int(most)), true
}

/*
register adds one tool.
*/
func register(s *mcp.Server, api fhttp.Handler, tool offered) error {
	def := tool.definition()

	err := mcp.SchemaTool(s, def, tool.input(), func(ctx context.Context, args map[string]any) (any, error) {
		delete(args, confirmArgument)

		return tool.run(ctx, api, args)
	})
	if err != nil {
		return fmt.Errorf("register %s: %w", def.Name, err)
	}

	return nil
}

/*
callable keeps the operations an agent can complete with a token: those
open to every credential, access tokens included, that need neither a
recently confirmed password, a file upload nor a person at a browser.
An operation kept for the person's own browser or app is left out, so
no agent sees a tool it could never use.
*/
func callable(router *routing.Router) func(mcp.Operation) bool {
	routes := map[string]*routing.Route{}
	for _, route := range router.Routes() {
		routes[route.Name()] = route
	}

	skip := excluded()

	return func(op mcp.Operation) bool {
		route, ok := routes[op.ID]
		if !ok {
			return false
		}

		if _, out := skip[op.ID]; out || op.Upload {
			return false
		}

		names := route.MiddlewareNames()

		return slices.Contains(names, "auth") && !slices.Contains(names, "auth:user") &&
			!slices.Contains(names, "password.confirm")
	}
}

/*
Handler serves the server over HTTP once it is built, building it on the
first request. Each request keeps what every call must repeat of it.
*/
func Handler(build func() (*mcp.Server, error), opts mcp.Options, errs fhttp.Errors) fhttp.Handler {
	var (
		once    sync.Once
		handler fhttp.Handler
		failure error
	)

	return fhttp.HandlerFunc(func(w fhttp.ResponseWriter, r *fhttp.Request) {
		once.Do(func() {
			s, err := build()
			if err != nil {
				failure = err

				return
			}

			handler = s.HTTPHandler(opts)
		})

		if failure != nil {
			errs.Render(w, r, failure)

			return
		}

		handler.ServeHTTP(w, r.WithContext(withOrigin(r.Context(), r)))
	})
}
