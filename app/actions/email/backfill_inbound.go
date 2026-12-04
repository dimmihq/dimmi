/*
|--------------------------------------------------------------------------
| Inbound Backfill
|--------------------------------------------------------------------------
|
| Some receiving providers keep the mail they received, so mail missed
| while the install was down is not lost. Every enabled source that can
| list its mail is walked. Feeding a mail through again is safe: one the
| install already holds is recognized by its id and kept once.
|
*/

package email

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/dimmihq/dimmi/framework/mailbox"

	appconfig "github.com/dimmihq/dimmi/config"
)

/*
ErrNoBackfillSource means no enabled source keeps the mail it received.
*/
var ErrNoBackfillSource = errors.New("email: no enabled source keeps received mail")

/*
BackfillInbound feeds through the mail the enabled sources received
since a time.
*/
type BackfillInbound struct {
	Sources *mailbox.Manager
	Receive *ReceiveInboundEmail
	Config  appconfig.EmailConfig
}

/*
Handle walks each enabled source that keeps its mail and returns how
many emails it fed through.

Errors: ErrNoBackfillSource, or a wrapped error from a source or from
keeping a mail, saying how far the walk got.
*/
func (a *BackfillInbound) Handle(ctx context.Context, since time.Time) (int, error) {
	count, walked := 0, false

	for _, name := range a.Config.Inbound.Drivers {
		receiver, err := a.Sources.Receiver(name)
		if err != nil {
			continue
		}

		source, ok := receiver.(mailbox.Backfiller)
		if !ok {
			continue
		}

		walked = true

		err = source.Backfill(ctx, since, func(ctx context.Context, received mailbox.Received) error {
			if _, err := a.Receive.Handle(ctx, *received.Envelope); err != nil {
				return err
			}

			count++

			return nil
		})
		if err != nil {
			return count, fmt.Errorf("%s after %d emails: %w", name, count, err)
		}
	}

	if !walked {
		return 0, ErrNoBackfillSource
	}

	return count, nil
}
