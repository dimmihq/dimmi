/*
|--------------------------------------------------------------------------
| Mailbox Webhook Routes
|--------------------------------------------------------------------------
|
| One route per enabled inbound source that takes webhook deliveries,
| named after the source: /webhooks/mailbox/{source}/inbound. A source
| whose provider needs more after the path, such as a last "mime"
| segment, says so itself. A source that is not enabled has no route.
|
| A mailer whose provider reports what became of sent mail, bounces and
| complaints, gets a route of its own: /webhooks/mail/{mailer}/events.
| A mailer whose configuration turns no webhook on has none.
|
*/

package routes

import (
	"maps"
	"slices"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/mail"
	"github.com/dimmihq/dimmi/framework/mailbox"

	"github.com/dimmihq/dimmi/app"
	"github.com/dimmihq/dimmi/app/http/controllers/webhooks"
)

/*
mailboxRoutes declares a route per enabled receiving source, and the
event routes of the mailers.
*/
func mailboxRoutes(a *app.App) {
	controller := &webhooks.MailboxController{
		Sources: a.Mailbox, Receive: a.Actions.ReceiveInboundEmail, Health: a.Actions.InboundHealth,
		Budget: a.Actions.InboundBudget, Metrics: a.Actions.InboundMetrics, Config: a.Config.Channels.Email,
		Log: a.Log, Errors: a.Errors,
	}

	for _, source := range a.Config.Channels.Email.Inbound.Drivers {
		receiver, err := a.Mailbox.Receiver(source)
		if err != nil {
			continue
		}

		path := "/webhooks/mailbox/" + source + "/inbound"
		if suffixer, ok := receiver.(mailbox.WebhookSuffixer); ok && suffixer.WebhookSuffix() != "" {
			path += "/" + suffixer.WebhookSuffix()
		}

		a.Router.Handle(fhttp.MethodPost, path, "webhooks.mailbox."+source+".inbound", controller.Store(source))
	}

	mailEventRoutes(a)
}

/*
mailEventRoutes declares where each mailer's provider reports bounces
and complaints, for the mailers that have such a webhook.
*/
func mailEventRoutes(a *app.App) {
	mailers := a.Application.Config.Mail.Mailers

	for _, name := range slices.Sorted(maps.Keys(mailers)) {
		mailer, err := a.Mail.Mailer(name)
		if err != nil {
			continue
		}

		receiver, ok := mail.EventsOf(mailer)
		if !ok {
			continue
		}

		controller := &webhooks.MailEventsController{
			Events: receiver, Transport: mailers[name].String("driver"), Record: a.Actions.RecordDeliveryEvent,
			Log: a.Log,
		}

		a.Router.Handle(fhttp.MethodPost, "/webhooks/mail/"+name+"/events", "webhooks.mail."+name+".events",
			fhttp.HandlerFunc(controller.Store))
	}
}
