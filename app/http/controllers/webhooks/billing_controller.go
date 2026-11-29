/*
|--------------------------------------------------------------------------
| Billing Webhook Controller
|--------------------------------------------------------------------------
|
| POST /webhooks/billing receives the payment gateway's events. The
| gateway's driver checks the signature; a signed event is kept and
| answered 200 at once, and a job processes it. An install that does not
| bill answers 404.
|
*/

package webhooks

import (
	"errors"
	"io"
	"strconv"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/log"

	"github.com/dimmihq/dimmi/app/billing"
)

/*
BillingController receives gateway events. Billing is nil on an install
that does not bill.
*/
type BillingController struct {
	Billing  *billing.Billing
	MaxBytes int64
	Log      log.Logger
}

/*
Events keeps a signed gateway event.
*/
func (c *BillingController) Events(w fhttp.ResponseWriter, r *fhttp.Request) {
	if c.Billing == nil {
		w.WriteHeader(fhttp.StatusNotFound)
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, c.MaxBytes+1))
	if err != nil {
		w.WriteHeader(fhttp.StatusBadRequest)
		return
	}

	if int64(len(body)) > c.MaxBytes {
		w.WriteHeader(fhttp.StatusRequestEntityTooLarge)
		return
	}

	err = c.Billing.Receive(r.Context(), r.Header, body)

	switch {
	case errors.Is(err, billing.ErrUnsigned):
		// Which headers came, never their values, so a key or secret that
		// does not match the gateway's dashboard shows in the log.
		c.Log.WarnContext(r.Context(), "billing webhook signature rejected",
			log.String("signature", strconv.FormatBool(r.Header.Get("Paystack-Signature") != "")),
			log.String("legacy_signature", strconv.FormatBool(r.Header.Get("X-Paystack-Signature") != "")))
		w.WriteHeader(fhttp.StatusUnauthorized)
	case err != nil:
		w.WriteHeader(fhttp.StatusInternalServerError)
	default:
		w.WriteHeader(fhttp.StatusOK)
	}
}
