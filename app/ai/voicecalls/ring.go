/*
|--------------------------------------------------------------------------
| Ringing The Team
|--------------------------------------------------------------------------
|
| The queue decides whose turn it is to answer a visitor. The call rings
| on every screen they have dimmi open on, and on their phones with
| dimmi's app unless they want quiet. Whoever answers gets the call and
| the conversation. When nobody can be rung or nobody answers, the
| visitor hears so and the conversation goes on in the chat, already
| with the team.
|
*/

package voicecalls

import (
	"context"
	"fmt"
	"time"

	"github.com/dimmihq/dimmi/framework/broadcasting"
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
ringTeam rings the call on the screens and phones of those it rings for.
*/
func (c *Calls) ringTeam(ctx context.Context, r rungCall, expires time.Time) {
	call := notifications.PhoneCall{
		CallID:         models.PublicID(models.PrefixVoiceCall, r.call.ID),
		ConversationID: models.PublicID(models.PrefixConversation, *r.call.ConversationID),
		WorkspaceID:    models.PublicID(models.PrefixWorkspace, r.call.WorkspaceID),
		Visitor:        r.visitor, ExpiresAt: expires,
	}
	c.ringOut(ctx, r.call.RungMemberIds, broadcasting.Message{
		Event: eventRinging, Ephemeral: true, Data: map[string]any{
			"call_id": call.CallID, "conversation_id": call.ConversationID,
			"visitor": Person{Name: r.visitor}, "expires_at": expires,
		},
	})
	go c.Phones.Ring(context.WithoutCancel(ctx), r.phones, call)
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
giveUp has the voice say that nobody picked up, and returns how long a
browser has to play it. A visitor who waited without the voice reads it
instead, and the call ends at once.
*/
func (l *live) giveUp(ctx context.Context) time.Duration {
	l.mu.Lock()
	leaving := l.leaving
	l.mu.Unlock()
	if leaving || l.silent() {
		l.end(EndUnanswered)
		return 0
	}
	l.leave()
	l.become(StateAgent)
	l.show(ctx, says{Type: saysState, State: StateAgent, Reason: EndUnanswered})
	l.speak(ctx, nobodyPicked)
	return farewellWait
}

/*
become changes who holds the call.
*/
func (l *live) become(state string) {
	l.mu.Lock()
	l.state = state
	l.mu.Unlock()
}
