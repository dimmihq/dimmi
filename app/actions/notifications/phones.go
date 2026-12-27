/*
|--------------------------------------------------------------------------
| Ringing Phones
|--------------------------------------------------------------------------
|
| A phone with dimmi's app rings for a call even when the app is closed.
| That cannot wait in a queue: the push leaves at once, and a phone it
| reaches after the call stopped ringing is not told at all. A member
| who paused notifications, or is in quiet hours, is left alone.
|
*/

package notifications

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/log"
	fnotify "github.com/dimmihq/dimmi/framework/notifications"
	"github.com/dimmihq/dimmi/framework/notifications/channels/webpush"

	"github.com/dimmihq/dimmi/app/models"
)

/*
Phones rings members' phones.
*/
type Phones struct {
	Recipients *Recipients
	Clock      clock.Clock
	Notify     *fnotify.Manager
	Devices    *Devices
}

/*
CallPhones are the phones to ring, by member.
*/
type CallPhones map[ids.UUID][]webpush.Subscription

/*
PhoneCall is what a phone needs to show a call and answer it.
*/
type PhoneCall struct {
	CallID         string    `json:"call_id"`
	ConversationID string    `json:"conversation_id"`
	WorkspaceID    string    `json:"workspace_id"`
	Visitor        string    `json:"visitor,omitempty"`
	ExpiresAt      time.Time `json:"expires_at"`
}

/*
Of returns the members' phones that may ring now.
*/
func (p *Phones) Of(ctx context.Context, q *models.Queries, ws ids.UUID, members []ids.UUID) (CallPhones, error) {
	if len(members) == 0 {
		return nil, nil
	}
	rows, err := q.ListNotificationRecipients(ctx, models.ListNotificationRecipientsParams{
		WorkspaceID: ws, Ids: members,
	})
	if err != nil {
		return nil, fmt.Errorf("load members to ring: %w", err)
	}
	out := CallPhones{}
	for _, row := range rows {
		subs, err := p.Recipients.subscriptions(ctx, q, row.UserID, PurposeCalls)
		if err != nil {
			return nil, err
		}
		if len(subs) == 0 {
			continue
		}
		choices, err := LoadChoices(ctx, q, ws, row.ID)
		if err != nil {
			return nil, err
		}
		if choices.QuietReason(p.Clock.Now(), "", deref(row.Timezone)) == "" {
			out[row.ID] = subs
		}
	}
	return out, nil
}

/*
Ring rings the phones for the call and returns once each was told. One
that is gone is forgotten.
*/
func (p *Phones) Ring(ctx context.Context, phones CallPhones, call PhoneCall) {
	if len(phones) == 0 {
		return
	}
	if err := p.tell(ctx, phones, call); err != nil {
		log.From(ctx).WarnContext(ctx, "ring phones", log.Err(err))
	}
}

/*
tell pushes the call to every phone at once.
*/
func (p *Phones) tell(ctx context.Context, phones CallPhones, call PhoneCall) error {
	channel, err := p.Notify.Channel("webpush")
	if err != nil {
		return fmt.Errorf("open push channel: %w", err)
	}
	push, ok := channel.(*webpush.Channel)
	if !ok {
		return errors.New("the push channel cannot ring phones")
	}
	payload, err := json.Marshal(call)
	if err != nil {
		return fmt.Errorf("encode call push: %w", err)
	}
	msg := webpush.Message{
		Payload: payload, TTL: max(call.ExpiresAt.Sub(p.Clock.Now()), time.Second), Urgency: webpush.UrgencyHigh,
	}
	var (
		told sync.WaitGroup
		mu   sync.Mutex
		errs []error
	)
	for _, subs := range phones {
		for _, sub := range subs {
			told.Go(func() {
				err := push.Push(ctx, sub, msg)
				if errors.Is(err, webpush.ErrGone) {
					err = p.Devices.Gone(ctx, sub.Endpoint)
				}
				mu.Lock()
				defer mu.Unlock()
				errs = append(errs, err)
			})
		}
	}
	told.Wait()
	return errors.Join(errs...)
}
