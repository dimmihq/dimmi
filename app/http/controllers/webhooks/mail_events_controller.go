/*
|--------------------------------------------------------------------------
| Mail Events Controller
|--------------------------------------------------------------------------
|
| POST /webhooks/mail/{mailer}/events is where a mailer's provider hands
| over what became of sent mail. The mailer's own receiver checks the
| post and reads it; a bounce or a complaint is then recorded on the
| email it is about, and everything else is answered and dropped.
|
| Providers retry anything but success, so a post that cannot be trusted
| is refused for good and a failure to record asks for another try.
|
*/

package webhooks

import (
	"errors"
	"io"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/log"
	"github.com/dimmihq/dimmi/framework/mail"

	"github.com/dimmihq/dimmi/app/actions/email"
)

/*
MailEventsController receives one mailer's delivery events. Transport
is the mailer's driver, which sent emails record.
*/
type MailEventsController struct {
	Events    mail.EventReceiver
	Transport string
	Record    *email.RecordDeliveryEvent
	Log       log.Logger
}

/*
Store reads one post and records the bounces and complaints in it.
*/
func (c *MailEventsController) Store(w fhttp.ResponseWriter, r *fhttp.Request) {
	limit := c.Events.MaxEventBytes()

	body, err := io.ReadAll(io.LimitReader(r.Body, limit+1))
	if err != nil || int64(len(body)) > limit {
		w.WriteHeader(fhttp.StatusRequestEntityTooLarge)

		return
	}

	events, err := c.Events.ReceiveEvents(r.Context(), r.Header, body)
	for i := 0; err == nil && i < len(events); i++ {
		err = c.Record.Handle(r.Context(), c.deliveryEvent(events[i]))
	}

	switch {
	case err == nil:
		w.WriteHeader(fhttp.StatusOK)
	case errors.Is(err, mail.ErrEventsRejected):
		w.WriteHeader(fhttp.StatusUnauthorized)
	default:
		c.Log.ErrorContext(r.Context(), "record mail event", log.String("transport", c.Transport), log.Err(err))
		w.WriteHeader(fhttp.StatusServiceUnavailable)
	}
}

/*
deliveryEvent turns a provider's event into the report the email
channel records.
*/
func (c *MailEventsController) deliveryEvent(e mail.DeliveryEvent) email.DeliveryEvent {
	out := email.DeliveryEvent{
		Transport: c.Transport, ProviderMessageID: e.MessageID, Complaint: e.Complaint, Permanent: e.Permanent,
	}

	for _, r := range e.Recipients {
		out.Recipients = append(out.Recipients, email.DeliveryEventRecipient{
			Address: r.Address, Status: r.Status, Diagnostic: r.Diagnostic,
		})
	}

	return out
}
