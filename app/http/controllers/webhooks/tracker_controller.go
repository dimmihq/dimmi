/*
|--------------------------------------------------------------------------
| Engineering Tool Controller
|--------------------------------------------------------------------------
|
| Each tracker names its own delivery address: an app-wide one for the
| apps dimmi registered, or one ending in the installation whose
| endpoint the workspace created, since each signs with its own secret.
| A body larger than any delivery is refused before anything reads it;
| a bad signature is 401 and an address naming nothing 404. Everything
| else is answered 200 once applied, so a tool retries a failure.
|
*/

package webhooks

import (
	"errors"
	"io"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/log"

	"github.com/dimmihq/dimmi/app/actions/issues"
	"github.com/dimmihq/dimmi/app/integrations/trackers"
	"github.com/dimmihq/dimmi/app/models"
)

/*
maxDelivery bounds a tool's delivery.
*/
const maxDelivery = 2 << 20

/*
TrackerController receives engineering tools' deliveries.
*/
type TrackerController struct {
	Issues *issues.Issues
	IDs    *ids.Registry
}

/*
Receive returns the handler for the tracker's deliveries, reading the
installation where its address names it.
*/
func (c *TrackerController) Receive(t trackers.Tracker) fhttp.HandlerFunc {
	provider, hook := t.Provider(), t.Webhook()

	return func(w fhttp.ResponseWriter, r *fhttp.Request) {
		var installation string

		switch hook.Installation {
		case trackers.InstallationQuery:
			installation = r.URL.Query().Get("installation")
		case trackers.InstallationPath:
			installation = r.PathValue("installation")
		}

		c.serve(w, r, provider, installation)
	}
}

/*
serve reads the delivery within the bound and hands it to the action.
*/
func (c *TrackerController) serve(w fhttp.ResponseWriter, r *fhttp.Request, provider, installation string) {
	body, err := io.ReadAll(io.LimitReader(r.Body, maxDelivery+1))
	if err != nil {
		w.WriteHeader(fhttp.StatusBadRequest)

		return
	}

	if len(body) > maxDelivery {
		w.WriteHeader(fhttp.StatusRequestEntityTooLarge)

		return
	}

	d := issues.Delivery{Provider: provider, Signed: trackers.Signed{Header: r.Header, Body: body}}

	if installation != "" {
		id, err := c.IDs.Decode(string(models.PrefixIntegrationInstallation), installation)
		if err != nil {
			w.WriteHeader(fhttp.StatusNotFound)

			return
		}

		d.InstallationID = &id
	}

	switch err := c.Issues.Receive(r.Context(), d); {
	case err == nil:
		w.WriteHeader(fhttp.StatusOK)
	case errors.Is(err, issues.ErrUnsigned):
		w.WriteHeader(fhttp.StatusUnauthorized)
	case errors.Is(err, issues.ErrUnknownTool):
		w.WriteHeader(fhttp.StatusNotFound)
	default:
		log.From(r.Context()).WarnContext(r.Context(), "tool delivery failed", log.String("provider", provider),
			log.Err(err))
		w.WriteHeader(fhttp.StatusInternalServerError)
	}
}
