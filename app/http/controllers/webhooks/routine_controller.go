/*
|--------------------------------------------------------------------------
| Routine Webhook Controller
|--------------------------------------------------------------------------
|
| Any system can run an Operator routine by posting to its address. The
| token in the address is the whole proof, so an address that leads
| nowhere is a plain 404. A call is answered 202 once it is kept, long
| before its run ends; a sender that tries again with the same key is
| answered the same and starts nothing new.
|
*/

package webhooks

import (
	"io"

	"github.com/dimmihq/dimmi/framework/fault"
	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/log"
	"github.com/dimmihq/dimmi/framework/telemetry"

	"github.com/dimmihq/dimmi/app/ai/operator"
)

/*
maxCall bounds what a call may send.
*/
const maxCall = 1 << 20

/*
RoutineController receives the calls to routines' webhooks.
*/
type RoutineController struct {
	Operator *operator.Engine
	Push     operator.PushRun
}

/*
Store keeps the call and queues its run.
*/
func (c *RoutineController) Store(w fhttp.ResponseWriter, r *fhttp.Request) {
	telemetry.MaskPath(r.Context(), r.Pattern)

	body, err := io.ReadAll(io.LimitReader(r.Body, maxCall+1))
	if err != nil {
		w.WriteHeader(fhttp.StatusBadRequest)

		return
	}

	if len(body) > maxCall {
		w.WriteHeader(fhttp.StatusRequestEntityTooLarge)

		return
	}

	key := r.Header.Get("Webhook-Id")
	if key == "" {
		key = r.Header.Get("Idempotency-Key")
	}

	err = c.Operator.RoutineCalled(r.Context(), operator.RoutineCall{
		Token: r.PathValue("token"), Key: key, Body: body,
	}, c.Push)

	switch kind := fault.KindOf(err); {
	case err == nil:
		w.WriteHeader(fhttp.StatusAccepted)
	case kind == fault.NotFound:
		w.WriteHeader(fhttp.StatusNotFound)
	case kind == fault.Conflict:
		w.WriteHeader(fhttp.StatusConflict)
	case kind == fault.RateLimited:
		w.WriteHeader(fhttp.StatusTooManyRequests)
	default:
		log.From(r.Context()).WarnContext(r.Context(), "routine call failed", log.Err(err))
		w.WriteHeader(fhttp.StatusInternalServerError)
	}
}
