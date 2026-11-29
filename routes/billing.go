/*
|--------------------------------------------------------------------------
| Billing Routes
|--------------------------------------------------------------------------
|
| A workspace's billing on dimmi Cloud: its account and currency, and the
| card check that saves a card. They are internal to the dashboard. The
| payment gateway's events arrive at /webhooks/billing, signed by the
| gateway. On an install that does not bill, they answer that billing is
| unavailable.
|
*/

package routes

import (
	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/routing"

	"github.com/dimmihq/dimmi/app"
	v1 "github.com/dimmihq/dimmi/app/http/controllers/api/v1"
	"github.com/dimmihq/dimmi/app/http/controllers/webhooks"
)

/*
billingWebhookBytes caps a gateway event's body.
*/
const billingWebhookBytes = 1 << 20

/*
billingRoutes declares the workspace's billing routes. Only a person
signed in to the dashboard reaches them, never an access token: paying
dimmi is the dashboard's job, not an integration's.
*/
func billingRoutes(workspace *routing.Router, a *app.App) {
	workspace.Middleware("csrf", "session", "auth:user", "workspace", "access.policy", "api.throttle")

	c := &v1.BillingController{Billing: a.Billing, IDs: a.IDs}

	routing.Get(workspace, "/billing", "billing.show", c.Show).Internal().Ability("billing:read")
	routing.Patch(workspace, "/billing", "billing.update", c.Update).Internal().Ability("billing:write")
	routing.Post(workspace, "/billing/card-checks", "billing.card-checks.store", c.StoreCardCheck).
		Internal().Ability("billing:write").Status(fhttp.StatusCreated)
	routing.Post(workspace, "/billing/card-check-confirmations", "billing.card-check-confirmations.store",
		c.StoreCardCheckConfirmation).Internal().Ability("billing:write").Status(fhttp.StatusOK)
	routing.Get(workspace, "/billing/usage", "billing.usage.show", c.ShowUsage).Internal().Ability("billing:read")
	routing.Get(workspace, "/billing/invoices", "billing.invoices.index", c.IndexInvoices).Internal().
		Ability("billing:read")
	routing.Get(workspace, "/billing/invoices/{invoice}", "billing.invoices.show", c.ShowInvoice).Internal().
		Ability("billing:read")
	routing.Get(workspace, "/billing/invoices/{invoice}/pdf", "billing.invoices.pdf.show", c.ShowInvoicePDF).
		Internal().Ability("billing:read")
	routing.Post(workspace, "/billing/invoices/{invoice}/payments", "billing.invoices.payments.store",
		c.StoreInvoicePayment).Internal().Ability("billing:write").Status(fhttp.StatusOK)
	routing.Patch(workspace, "/billing/cards/{card}", "billing.cards.update", c.UpdateCard).Internal().
		Ability("billing:write")
	routing.Delete(workspace, "/billing/cards/{card}", "billing.cards.destroy", c.DestroyCard).Internal().
		Ability("billing:write")
}

/*
billingWebhookRoutes declares where the payment gateway sends events.
*/
func billingWebhookRoutes(a *app.App) {
	c := &webhooks.BillingController{Billing: a.Billing, MaxBytes: billingWebhookBytes, Log: a.Log}

	a.Router.Handle(fhttp.MethodPost, "/webhooks/billing", "webhooks.billing.events", fhttp.HandlerFunc(c.Events))
}
