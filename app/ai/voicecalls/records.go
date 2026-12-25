/*
|--------------------------------------------------------------------------
| What A Call Leaves
|--------------------------------------------------------------------------
|
| The rows a call writes as it goes: what it spent, the words of the
| teammate on it, and how it ended.
|
*/

package voicecalls

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/log"

	"github.com/dimmihq/dimmi/app/actions/conversations"
	"github.com/dimmihq/dimmi/app/ai/agents"
	"github.com/dimmihq/dimmi/app/ai/pipeline"
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/models"
)

/*
spokenMetadata marks a message that was said, not typed.
*/
var spokenMetadata = json.RawMessage(`{"spoken":true}`) //nolint:gochecknoglobals // A constant JSON body.

/*
find reads a call.
*/
func (c *Calls) find(ctx context.Context, ws, id ids.UUID) (models.VoiceCall, error) {
	var call models.VoiceCall
	err := c.inWorkspace(ctx, ws, func(ctx context.Context, tx *database.Tx) error {
		var err error
		call, err = models.New(tx).FindVoiceCall(ctx, models.FindVoiceCallParams{WorkspaceID: ws, ID: id})
		return err
	})
	if errors.Is(err, database.ErrNotFound) {
		return call, errToken
	}
	if err != nil {
		return call, fmt.Errorf("find call: %w", err)
	}
	return call, nil
}

/*
spend adds what the voice cost to the call and to the month the
workspace's spend cap counts.
*/
func (c *Calls) spend(ctx context.Context, call models.VoiceCall, micros int64) {
	if micros <= 0 {
		return
	}
	ctx = context.WithoutCancel(ctx)
	err := c.inWorkspace(ctx, call.WorkspaceID, func(ctx context.Context, tx *database.Tx) error {
		q, now := models.New(tx), c.Clock.Now()
		err := q.AddVoiceCallCost(ctx, models.AddVoiceCallCostParams{
			CostMicros: micros, Now: now, WorkspaceID: call.WorkspaceID, ID: call.ID,
		})
		if err != nil {
			return fmt.Errorf("add call cost: %w", err)
		}
		agent, err := agents.DefaultAnswerer(ctx, q, call.WorkspaceID)
		if err != nil {
			return err
		}
		return pipeline.AddTaskSpend(ctx, tx, agent, pipeline.TaskSpend{At: now, Cost: micros})
	})
	if err != nil {
		log.From(ctx).ErrorContext(ctx, "record call cost", log.Err(err))
	}
}

/*
appendMember writes a teammate's spoken words as their message. The
visitor heard them, so the message counts as sent.
*/
func (c *Calls) appendMember(ctx context.Context, call models.VoiceCall, who conversations.Actor, text string) error {
	return c.inWorkspace(ctx, call.WorkspaceID, func(ctx context.Context, tx *database.Tx) error {
		w, conv, err := c.writer(ctx, tx, call)
		if err != nil {
			return err
		}
		sent := string(enums.DeliveryStatusSent)
		_, _, err = w.As(who).Append(ctx, conv, conversations.NewMessage{
			Type: string(enums.MessageTypeMessage), Body: text, DeliveryStatus: &sent, Metadata: spokenMetadata,
		})
		return err
	})
}

/*
writer returns a writer for the call's conversation, acting as the
system.
*/
func (c *Calls) writer(
	ctx context.Context, tx *database.Tx, call models.VoiceCall,
) (*conversations.Writer, models.Conversation, error) {
	w := &conversations.Writer{
		Q: models.New(tx), Tx: tx, Events: c.Events, Now: c.Clock.Now(),
		Actor: conversations.Actor{Type: string(enums.AuthorTypeSystem)},
	}
	conv, err := w.Q.FindConversation(ctx, models.FindConversationParams{
		WorkspaceID: call.WorkspaceID, ID: *call.ConversationID,
	})
	if err != nil {
		return w, conv, fmt.Errorf("find call conversation: %w", err)
	}
	return w, conv, nil
}

/*
finish ends the call once, takes it off ringing screens and notes it in
the conversation's timeline.
*/
func (c *Calls) finish(ctx context.Context, call models.VoiceCall, reason string) {
	ctx = context.WithoutCancel(ctx)
	var rang models.VoiceCall
	err := c.inWorkspace(ctx, call.WorkspaceID, func(ctx context.Context, tx *database.Tx) error {
		ended, err := models.New(tx).EndVoiceCall(ctx, models.EndVoiceCallParams{
			Now: c.Clock.Now(), EndReason: &reason, WorkspaceID: call.WorkspaceID, ID: call.ID,
		})
		if errors.Is(err, database.ErrNotFound) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("end call: %w", err)
		}
		rang = ended
		if ended.ConversationID == nil {
			return nil
		}
		w, conv, err := c.writer(ctx, tx, ended)
		if err != nil {
			return err
		}
		return w.Record(ctx, conv, endedEvent, map[string]any{
			"call_id": models.PublicID(models.PrefixVoiceCall, ended.ID), "reason": reason,
			"duration_seconds": int64(ended.EndedAt.Sub(ended.StartedAt).Seconds()),
		})
	})
	if err != nil {
		log.From(ctx).ErrorContext(ctx, "end call", log.Err(err))
	}
	c.stopRinging(ctx, rang)
}

/*
memberName returns the member's name, empty when it can't be read.
*/
func (c *Calls) memberName(ctx context.Context, ws, member ids.UUID) string {
	var name string
	err := c.inWorkspace(ctx, ws, func(ctx context.Context, tx *database.Tx) error {
		members, err := conversations.Members(ctx, models.New(tx), ws, []ids.UUID{member})
		name = members[member].User.Name
		return err
	})
	if err != nil {
		log.From(ctx).WarnContext(ctx, "read member on call", log.Err(err))
	}
	return name
}

/*
visitorName returns the visitor's name, empty when they gave none.
*/
func (l *live) visitorName(ctx context.Context) string {
	var name string
	err := l.calls.inWorkspace(ctx, l.call.WorkspaceID, func(ctx context.Context, tx *database.Tx) error {
		contact, err := models.New(tx).FindContact(ctx, models.FindContactParams{
			WorkspaceID: l.call.WorkspaceID, ID: l.call.ContactID,
		})
		if err != nil {
			return fmt.Errorf("find caller: %w", err)
		}
		if contact.Name != nil {
			name = *contact.Name
		}
		return nil
	})
	if err != nil {
		log.From(ctx).WarnContext(ctx, "read caller", log.Err(err))
	}
	return name
}

/*
sleep waits on the clock, and returns the context's error when it ends
first.
*/
func sleep(ctx context.Context, c clock.Clock, d time.Duration) error {
	select {
	case <-c.After(d):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
