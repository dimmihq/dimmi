/*
|--------------------------------------------------------------------------
| SES Delivery Events
|--------------------------------------------------------------------------
|
| A mailer whose section names events topics has a webhook: its
| configuration set publishes bounces and complaints to one of those SNS
| topics, which posts them here. A post is trusted only when SNS signed
| it for one of the mailer's topics, and a subscription is confirmed the
| moment SNS asks.
|
*/

package ses

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/dimmihq/dimmi/framework/aws/sesevents"
	"github.com/dimmihq/dimmi/framework/mail"
)

/*
Events reads the bounces and complaints SES publishes through SNS.
*/
type Events struct {
	reader *sesevents.Reader
}

/*
Events returns the mailer's events receiver, and false when its section
names no events topic.
*/
func (m *Mailer) Events() (mail.EventReceiver, bool) {
	if len(m.opts.EventsTopicARNs) == 0 {
		return nil, false
	}

	return &Events{reader: sesevents.New(m.http, m.opts.EventsTopicARNs)}, true
}

/*
MaxEventBytes is the largest post read: SNS posts at most 256 KB.
*/
func (e *Events) MaxEventBytes() int64 {
	return sesevents.MaxBytes
}

/*
ReceiveEvents reads one SNS post. A complaint whose feedback says the
mail was wanted names nobody.
*/
func (e *Events) ReceiveEvents(ctx context.Context, _ http.Header, body []byte) ([]mail.DeliveryEvent, error) {
	event, err := e.reader.Receive(ctx, body)
	if errors.Is(err, sesevents.ErrRejected) {
		return nil, fmt.Errorf("%w: %w", mail.ErrEventsRejected, err)
	}

	if err != nil || event == nil {
		return nil, err
	}

	out := mail.DeliveryEvent{
		MessageID: event.MessageID, Complaint: event.Kind == sesevents.KindComplaint, Permanent: event.Permanent,
	}

	if !event.NotSpam {
		for _, r := range event.Recipients {
			out.Recipients = append(out.Recipients, mail.EventRecipient{
				Address: r.Address, Status: r.Status, Diagnostic: r.Diagnostic,
			})
		}
	}

	return []mail.DeliveryEvent{out}, nil
}
