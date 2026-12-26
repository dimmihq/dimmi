/*
|--------------------------------------------------------------------------
| Ringing The Team
|--------------------------------------------------------------------------
|
| When the agent passes a visitor to the team, the teammates who could
| take the conversation, are set to online and have dimmi open hear the
| call ring. So do those with dimmi's app on their phone, unless they
| want quiet. The first to answer gets the call and the conversation.
| When nobody can be rung or nobody answers, the visitor hears so and
| the conversation goes on in the chat, already with the team.
|
*/

package voicecalls

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/dimmihq/dimmi/framework/broadcasting"
	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/log"

	"github.com/dimmihq/dimmi/app/actions/notifications"
	appbroadcasting "github.com/dimmihq/dimmi/app/broadcasting"
	"github.com/dimmihq/dimmi/app/models"
)

/*
The broadcasts a member's screen gets: a call to answer, and one that
no longer rings.
*/
const (
	eventRinging = "call.ringing"
	eventStopped = "call.stopped"
)

/*
What the visitor hears when no teammate picks up.
*/
const (
	nobodyThere = "Nobody on the team can take a call right now. " +
		"They have this conversation and will reply in the chat."
	nobodyPicked = "Sorry, nobody could pick up just now. The team has this conversation and will reply in the chat."
)

/*
ringing is how long the call waits for what comes next: an answer, or
the browser to play the last words.
*/
type ringing struct {
	wait time.Duration
}

/*
ring rings the team for the call, and reports false when nobody can be
rung.
*/
func (l *live) ring(ctx context.Context) bool {
	l.mu.Lock()
	state := l.state
	l.mu.Unlock()
	if state != StateAgent {
		return true
	}
	rung, err := l.rung(ctx)
	if err != nil {
		log.From(ctx).WarnContext(ctx, "ring team", log.Err(err))
		return false
	}
	if len(rung.call.RungMemberIds) == 0 {
		return false
	}
	l.become(StateRinging)
	expires := l.calls.Clock.Now().Add(l.calls.Config.RingFor)
	name := l.visitorName(ctx)
	l.calls.ringOut(ctx, rung.call.RungMemberIds, broadcasting.Message{
		Event: eventRinging, Ephemeral: true, Data: map[string]any{
			"call_id":         models.PublicID(models.PrefixVoiceCall, rung.call.ID),
			"conversation_id": models.PublicID(models.PrefixConversation, rung.conv.ID),
			"visitor":         Person{Name: name}, "expires_at": expires,
		},
	})
	go l.calls.Phones.Ring(context.WithoutCancel(ctx), rung.phones, notifications.PhoneCall{
		CallID:         models.PublicID(models.PrefixVoiceCall, rung.call.ID),
		ConversationID: models.PublicID(models.PrefixConversation, rung.conv.ID),
		WorkspaceID:    models.PublicID(models.PrefixWorkspace, rung.conv.WorkspaceID),
		Visitor:        name, ExpiresAt: expires,
	})
	l.show(ctx, says{Type: saysState, State: StateRinging})
	l.rang <- ringing{wait: l.calls.Config.RingFor}
	return true
}

/*
rungCall is a call that rings, its conversation and the phones it rings
on.
*/
type rungCall struct {
	call   models.VoiceCall
	conv   models.Conversation
	phones notifications.CallPhones
}

/*
rung picks who hears the call, and on which phones, and marks it ringing
for them. The call it returns rings nobody when nobody can be reached.
*/
func (l *live) rung(ctx context.Context) (rungCall, error) {
	var out rungCall
	if l.calls.Relay == nil || l.conversation == nil {
		return out, nil
	}
	ws := l.call.WorkspaceID
	present, err := l.calls.present(ctx, ws)
	if err != nil {
		return out, err
	}
	err = l.calls.inWorkspace(ctx, ws, func(ctx context.Context, tx *database.Tx) error {
		q := models.New(tx)
		var err error
		out.conv, err = q.FindConversation(ctx, models.FindConversationParams{WorkspaceID: ws, ID: *l.conversation})
		if err != nil {
			return fmt.Errorf("find call conversation: %w", err)
		}
		var members []ids.UUID
		members, out.phones, err = l.calls.ringable(ctx, q, out.conv, present)
		if err != nil || len(members) == 0 {
			return err
		}
		out.call, err = q.RingVoiceCall(ctx, models.RingVoiceCallParams{
			MemberIds: members, Now: l.calls.Clock.Now(), WorkspaceID: ws, ID: l.call.ID,
		})
		if err != nil {
			return fmt.Errorf("ring call: %w", err)
		}
		return nil
	})
	return out, err
}

/*
ringable are the members who could take the conversation and are present
or have a phone to ring, and those phones.
*/
func (c *Calls) ringable(
	ctx context.Context, q *models.Queries, conv models.Conversation, present map[string]bool,
) ([]ids.UUID, notifications.CallPhones, error) {
	able, err := q.ListRingableMembers(ctx, models.ListRingableMembersParams{
		InboxID: conv.InboxID, WorkspaceID: conv.WorkspaceID, TeamID: conv.AssigneeTeamID, Since: c.oldestLive(),
	})
	if err != nil {
		return nil, nil, fmt.Errorf("list ringable members: %w", err)
	}
	all := make([]ids.UUID, len(able))
	for i, m := range able {
		all[i] = m.ID
	}
	phones, err := c.Phones.Of(ctx, q, conv.WorkspaceID, all)
	if err != nil {
		return nil, nil, fmt.Errorf("find phones to ring: %w", err)
	}
	var out []ids.UUID
	for _, m := range able {
		if present[models.PublicID(models.PrefixUser, m.UserID)] || len(phones[m.ID]) > 0 {
			out = append(out, m.ID)
		}
	}
	return out, phones, nil
}

/*
present returns the public ids of the users with dimmi open on the
workspace.
*/
func (c *Calls) present(ctx context.Context, ws ids.UUID) (map[string]bool, error) {
	members, err := c.Realtime.Presence(ctx, appbroadcasting.WorkspaceChannel(ws))
	if err != nil {
		return nil, fmt.Errorf("read who is there: %w", err)
	}
	out := make(map[string]bool, len(members))
	for _, m := range members {
		out[m.UserID] = true
	}
	return out, nil
}

/*
ringOut tells members' screens about a call.
*/
func (c *Calls) ringOut(ctx context.Context, members []ids.UUID, m broadcasting.Message) {
	if len(members) == 0 {
		return
	}
	channels := make([]string, len(members))
	for i, id := range members {
		channels[i] = appbroadcasting.MemberChannel(id)
	}
	if err := c.Realtime.Publish(context.WithoutCancel(ctx), channels, m); err != nil {
		log.From(ctx).WarnContext(ctx, "tell members about call", log.Err(err))
	}
}

/*
stopRinging takes the call off the screens of those it rings.
*/
func (c *Calls) stopRinging(ctx context.Context, call models.VoiceCall) {
	c.ringOut(ctx, call.RungMemberIds, broadcasting.Message{
		Event: eventStopped, Ephemeral: true,
		Data: map[string]any{"call_id": models.PublicID(models.PrefixVoiceCall, call.ID)},
	})
}

/*
giveUp has the voice say that nobody picked up, and reports true when
that was said already and the call should end.
*/
func (l *live) giveUp(ctx context.Context) bool {
	l.mu.Lock()
	leaving, state := l.leaving, l.state
	l.mu.Unlock()
	if leaving {
		return true
	}
	if state == StateRinging && !l.answered {
		var call models.VoiceCall
		err := l.calls.inWorkspace(ctx, l.call.WorkspaceID, func(ctx context.Context, tx *database.Tx) error {
			var err error
			call, err = models.New(tx).StopRingingVoiceCall(ctx, models.StopRingingVoiceCallParams{
				Now: l.calls.Clock.Now(), WorkspaceID: l.call.WorkspaceID, ID: l.call.ID,
			})
			return err
		})
		if errors.Is(err, database.ErrNotFound) {
			l.answered = true
			return false
		}
		if err != nil {
			log.From(ctx).WarnContext(ctx, "stop ringing", log.Err(err))
		}
		l.calls.stopRinging(ctx, call)
	}
	l.leave()
	l.become(StateAgent)
	l.show(ctx, says{Type: saysState, State: StateAgent, Reason: EndUnanswered})
	l.speak(ctx, nobodyPicked)
	return false
}

/*
become changes who holds the call.
*/
func (l *live) become(state string) {
	l.mu.Lock()
	l.state = state
	l.mu.Unlock()
}
