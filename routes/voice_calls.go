/*
|--------------------------------------------------------------------------
| Voice Call Routes
|--------------------------------------------------------------------------
|
| A visitor starts a call and a teammate answers one over the API. Both
| then open the call's socket, which stands outside the API: its token
| alone says who opens it.
|
*/

package routes

import (
	"net/http"
	"strings"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/routing"

	"github.com/dimmihq/dimmi/app"
	"github.com/dimmihq/dimmi/app/ai/voicecalls"
	v1 "github.com/dimmihq/dimmi/app/http/controllers/api/v1"
	"github.com/dimmihq/dimmi/app/http/controllers/widget"
)

/*
CallSockets declares the address both sides of a call connect to.
*/
func CallSockets(a *app.App) {
	a.Router.Handle(fhttp.MethodGet, voicecalls.Path, "connection.call", http.HandlerFunc(a.Actions.AI.Calls.ServeHTTP))
}

/*
widgetCallRoutes declares the route a visitor starts a call on.
*/
func widgetCallRoutes(visitor *routing.Router, a *app.App) {
	calls := &widget.CallController{Calls: a.Actions.AI.Calls, IDs: a.IDs, BaseURL: baseURLOf(a)}
	routing.Post(visitor, "/calls", "widget.calls.store", calls.Store).Status(fhttp.StatusCreated)
}

/*
voiceCallRoutes declares the routes a teammate sees who waits and
answers a call on.
*/
func voiceCallRoutes(workspace *routing.Router, a *app.App) {
	calls := &v1.VoiceCallsController{
		Calls: a.Actions.AI.Calls, IDs: a.IDs, Base: strings.TrimRight(a.Application.Config.App.URL, "/"),
	}
	routing.Get(workspace, "/calls/waiting", "calls.waiting.index", calls.Waiting).Internal().
		Ability("conversations:read")
	routing.Post(workspace, "/calls/{call}/answers", "calls.answers.store", calls.Answer).Internal().
		Ability("conversations:write").Status(fhttp.StatusCreated)
	routing.Post(workspace, "/calls/{call}/declines", "calls.declines.store", calls.Decline).Internal().
		Ability("conversations:write").Status(fhttp.StatusNoContent)
}
