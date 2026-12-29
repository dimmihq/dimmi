/*
|--------------------------------------------------------------------------
| Routine Webhook Route
|--------------------------------------------------------------------------
|
| Where other systems run an Operator routine that was given an address.
| The secret token ending it is the proof.
|
*/

package routes

import (
	fhttp "github.com/dimmihq/dimmi/framework/http"

	"github.com/dimmihq/dimmi/app"
	"github.com/dimmihq/dimmi/app/actions/operatorchat"
	aijobs "github.com/dimmihq/dimmi/app/ai/jobs"
	"github.com/dimmihq/dimmi/app/http/controllers/webhooks"
)

/*
routineWebhookRoutes declares where routines are called.
*/
func routineWebhookRoutes(a *app.App) {
	c := &webhooks.RoutineController{Operator: a.Actions.OperatorAgent.Engine, Push: aijobs.PushRoutineRun(a.Queue)}

	a.Router.Handle(fhttp.MethodPost, operatorchat.WebhookPath+"{token}", "webhooks.operator.routines",
		fhttp.HandlerFunc(c.Store))
}
