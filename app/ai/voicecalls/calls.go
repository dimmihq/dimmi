/*
|--------------------------------------------------------------------------
| Voice Calls
|--------------------------------------------------------------------------
|
| A visitor's browser holds one socket to this install and never learns
| who provides the voice. The voice only listens and speaks: each thing
| the visitor says is saved as a normal message of the conversation and
| answered by the agent that answers its chat, so procedures, tools,
| handoffs and the spend cap hold on a call without a second version of
| them.
|
| The visitor's socket and the teammate's may be served by two different
| processes. They reach each other over the internal bus.
|
*/

package voicecalls

import (
	"context"
	"errors"
	"fmt"
	"time"

	fbroadcasting "github.com/dimmihq/dimmi/framework/broadcasting"
	"github.com/dimmihq/dimmi/framework/cache"
	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/events"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/jwt"
	"github.com/dimmihq/dimmi/framework/pubsub"
	"github.com/dimmihq/dimmi/framework/tenancy"

	"github.com/dimmihq/dimmi/app/actions/notifications"
	"github.com/dimmihq/dimmi/app/actions/widget"
	"github.com/dimmihq/dimmi/app/ai/agents"
	"github.com/dimmihq/dimmi/app/ai/pipeline"
	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/models"
	"github.com/dimmihq/dimmi/config"
)

/*
The states of a call.
*/
const (
	StateAgent    = "agent"
	StateWaiting  = "waiting"
	StateRinging  = "ringing"
	StateTeammate = "teammate"
	StateEnded    = "ended"
)

/*
Why a call ended.
*/
const (
	EndVisitor    = "visitor"
	EndTeammate   = "teammate"
	EndUnanswered = "unanswered"
	EndTimeLimit  = "time_limit"
	EndLost       = "lost"
	EndFailed     = "failed"
)

/*
Agent answers one customer message.
*/
type Agent interface {
	/*
		Run answers the message the arguments name.
	*/
	Run(ctx context.Context, args pipeline.Args) (*pipeline.Result, error)
}

/*
Poster saves what the visitor said as their message.
*/
type Poster interface {
	/*
		Handle saves the message and returns where it landed.
	*/
	Handle(ctx context.Context, in widget.MessageInput) (widget.PostedMessage, error)
}

/*
Realtime tells members' screens about calls and says who has one open.
*/
type Realtime interface {
	/*
		Publish publishes the message on every channel.
	*/
	Publish(ctx context.Context, channels []string, m fbroadcasting.Message) error

	/*
		Presence returns the connections listening on the channel.
	*/
	Presence(ctx context.Context, channel string) ([]fbroadcasting.Member, error)
}

/*
Phones rings members who have dimmi's app, open or not.
*/
type Phones interface {
	/*
		Of returns the phones that may ring now, by member.
	*/
	Of(ctx context.Context, q *models.Queries, ws ids.UUID, members []ids.UUID) (notifications.CallPhones, error)

	/*
		Ring rings the phones for the call.
	*/
	Ring(ctx context.Context, phones notifications.CallPhones, call notifications.PhoneCall)
}

/*
Calls runs voice calls. Lines finds who hears and speaks for a
workspace. Without a Relay a call never rings the team. Key signs the
tokens that open a call's sockets. Assign finds an assignee for the
conversation of a call no teammate answered. Cards says which workspaces
have a card on file; without it, as on an install that does not bill,
none needs one.
*/
type Calls struct {
	DB        *database.DB
	Clock     clock.Clock
	Cache     *cache.Store
	Bus       *pubsub.Bus
	Events    *events.Dispatcher
	Realtime  Realtime
	Directory *widget.Directory
	Agent     Agent
	Post      Poster
	Key       jwt.Key
	Config    config.AICallsConfig
	Lines     Lines
	Relay     contracts.CallRelay
	Phones    Phones
	Assign    func(ctx context.Context, ws, conversation ids.UUID) error
	Cards     contracts.CardGate
}

/*
Started is a new call and the token its socket opens with.
*/
type Started struct {
	Call  models.VoiceCall
	Token string
}

/*
Offered reports whether visitors of the widget may call.
*/
func (c *Calls) Offered(ctx context.Context, w models.WidgetSetting) (bool, error) {
	if !w.CallsEnabled {
		return false, nil
	}
	access, err := c.Access(ctx, w.WorkspaceID)
	return access.Available, err
}

/*
Access says whether the workspace may turn calls on: a key gives it a
voice, dimmi did not block its calls by hand in the database, and it has
a card on file when dimmi pays for the voice. A workspace on its own key
needs no card, since its provider bills it.
*/
func (c *Calls) Access(ctx context.Context, ws ids.UUID) (widget.CallsAccess, error) {
	var none widget.CallsAccess
	line, err := c.Lines.For(ctx, ws)
	if err != nil || line.Voice == nil {
		return none, err
	}
	var blocked bool
	err = c.inWorkspace(ctx, ws, func(ctx context.Context, tx *database.Tx) error {
		blocked, err = models.New(tx).WorkspaceCallsBlocked(ctx, ws)
		return err
	})
	if err != nil {
		return none, fmt.Errorf("read calls block: %w", err)
	}
	if blocked {
		return none, nil
	}
	if c.Cards == nil || line.Own {
		return widget.CallsAccess{Available: true}, nil
	}
	has, err := c.Cards.HasCard(ctx, ws)
	if err != nil {
		return none, err
	}
	return widget.CallsAccess{Available: has, NeedsCard: !has}, nil
}

/*
Start opens a call for the visitor, continuing one of their
conversations when it names one.

Errors: [exceptions.ErrCallsUnavailable] when the widget offers no calls
or the agent may not answer, [exceptions.ErrCallsBusy] when too many are
going on, or [exceptions.ErrWidgetConversationNotFound].
*/
func (c *Calls) Start(ctx context.Context, auth widget.Authenticated, conversation *ids.UUID) (Started, error) {
	offered, err := c.Offered(ctx, auth.Resolved.Widget)
	if err != nil {
		return Started{}, err
	}
	if !offered {
		return Started{}, exceptions.ErrCallsUnavailable
	}
	line, err := c.Lines.For(ctx, auth.Session.WorkspaceID)
	if err != nil {
		return Started{}, err
	}

	var call models.VoiceCall
	err = c.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		q := models.New(tx)
		if err := c.mayStart(ctx, q, auth); err != nil {
			return err
		}
		if err := ownConversation(ctx, q, auth, conversation); err != nil {
			return err
		}
		provider, model := line.Voice.Provider()
		var err error
		call, err = q.CreateVoiceCall(ctx, models.CreateVoiceCallParams{
			WorkspaceID: auth.Session.WorkspaceID, WidgetID: auth.Resolved.Widget.ID,
			ContactID: auth.Session.ContactID, SessionID: &auth.Session.ID, ConversationID: conversation,
			Provider: provider, Model: model, OwnKey: line.Own, Now: c.Clock.Now(),
		})
		if err != nil {
			return fmt.Errorf("create call: %w", err)
		}
		return nil
	})
	if err != nil {
		return Started{}, err
	}

	token, err := c.issue(call, side{})
	return Started{Call: call, Token: token}, err
}

/*
mayStart checks that the agent answers and that the workspace and the
visitor have room for another call.
*/
func (c *Calls) mayStart(ctx context.Context, q *models.Queries, auth widget.Authenticated) error {
	agent, err := agents.DefaultAnswerer(ctx, q, auth.Session.WorkspaceID)
	if errors.Is(err, agents.ErrNoAgent) {
		return exceptions.ErrCallsUnavailable
	}
	if err != nil {
		return err
	}
	capped, err := pipeline.SpendCapped(ctx, q, c.Clock.Now(), agent)
	if err != nil {
		return err
	}
	if !agent.Enabled || capped {
		return exceptions.ErrCallsUnavailable
	}
	live, err := q.CountLiveVoiceCalls(ctx, models.CountLiveVoiceCallsParams{
		WorkspaceID: auth.Session.WorkspaceID, ContactID: auth.Session.ContactID, Since: c.oldestLive(),
	})
	if err != nil {
		return fmt.Errorf("count live calls: %w", err)
	}
	if live.Workspace >= c.Config.MaxAtOnce || live.Visitor >= visitorCalls {
		return exceptions.ErrCallsBusy
	}
	return nil
}

/*
visitorCalls is how many calls one visitor may have open. The second
lets them call again at once after losing the first.
*/
const visitorCalls = 2

/*
oldestLive is when the oldest call that can still be going on started.
One left open by a process that died stops counting after it.
*/
func (c *Calls) oldestLive() time.Time {
	return c.Clock.Now().Add(-c.Config.MaxLength - time.Minute)
}

/*
ownConversation checks that a named conversation is the visitor's.
*/
func ownConversation(ctx context.Context, q *models.Queries, auth widget.Authenticated, id *ids.UUID) error {
	if id == nil {
		return nil
	}
	_, err := q.FindWidgetConversation(ctx, widget.ScopeOf(auth, *id))
	if errors.Is(err, database.ErrNotFound) {
		return exceptions.ErrWidgetConversationNotFound
	}
	if err != nil {
		return fmt.Errorf("find call conversation: %w", err)
	}
	return nil
}

/*
inWorkspace runs a read or write inside the call's workspace.
*/
func (c *Calls) inWorkspace(
	ctx context.Context, ws ids.UUID, run func(ctx context.Context, tx *database.Tx) error,
) error {
	return c.DB.Transaction(tenancy.With(ctx, ws.String()), run)
}
