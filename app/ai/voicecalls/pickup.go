/*
|--------------------------------------------------------------------------
| Picking Up
|--------------------------------------------------------------------------
|
| A teammate answers over the API, which gives them the call, the
| conversation and a token for their own socket. Their sound and the
| visitor's then go between the two browsers through the relay; the
| sockets carry only what sets that up and the sound the transcript is
| written from.
|
*/

package voicecalls

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sync"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/log"
	"github.com/dimmihq/dimmi/framework/websocket"

	"github.com/dimmihq/dimmi/app/actions/conversations"
	"github.com/dimmihq/dimmi/app/actions/widget"
	"github.com/dimmihq/dimmi/app/auth/authz"
	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/models"
)

/*
startedEvent, answeredEvent and endedEvent are the call's rows in the
conversation's timeline.
*/
const (
	startedEvent  = "call.started"
	answeredEvent = "call.answered"
	endedEvent    = "call.ended"
)

/*
Answer gives a waiting or ringing call to the member, with the
conversation it is about, and returns the token their socket opens with.
It need not ring for them.

Errors: [exceptions.ErrCallTaken] when the call is not waiting any more
or the member may not see the conversation.
*/
func (c *Calls) Answer(ctx context.Context, m authz.Membership, id ids.UUID) (Started, error) {
	var call models.VoiceCall
	err := c.inWorkspace(ctx, m.Workspace.ID, func(ctx context.Context, tx *database.Tx) error {
		q := models.New(tx)
		var err error
		call, err = q.AnswerVoiceCall(ctx, models.AnswerVoiceCallParams{
			MemberID: m.Member.ID, Now: c.Clock.Now(), WorkspaceID: m.Workspace.ID, ID: id,
			SeenSince: c.Clock.Now().Add(-keepPlace),
		})
		if errors.Is(err, database.ErrNotFound) {
			return exceptions.ErrCallTaken
		}
		if err != nil {
			return fmt.Errorf("answer call: %w", err)
		}
		return c.take(ctx, tx, m, call)
	})
	if err != nil {
		return Started{}, err
	}
	c.stopRinging(ctx, call)
	c.announce(ctx, call)
	c.tell(ctx, callTopic(call.ID, visitorSide), notice{Kind: noticeAnswered, ID: m.Member.ID})
	c.advance(ctx, call.WorkspaceID)
	token, err := c.issue(call, side{member: &m.Member.ID})
	return Started{Call: call, Token: token}, err
}

/*
take assigns the call's conversation to the member who answered, keeping
its team, and notes the answer in the timeline.
*/
func (c *Calls) take(ctx context.Context, tx *database.Tx, m authz.Membership, call models.VoiceCall) error {
	if call.ConversationID == nil {
		return exceptions.ErrCallTaken
	}
	w, err := conversations.NewWriter(ctx, tx, conversations.Services{Events: c.Events, Clock: c.Clock}, m)
	if err != nil {
		return err
	}
	conv, err := w.Q.FindConversation(ctx, models.FindConversationParams{
		WorkspaceID: call.WorkspaceID, ID: *call.ConversationID,
	})
	if err != nil {
		return fmt.Errorf("find call conversation: %w", err)
	}
	rung := slices.Contains(call.RungMemberIds, m.Member.ID)
	if !rung && !conversations.VisibleScope(m).Contains(conv) {
		return exceptions.ErrCallTaken
	}
	conv, _, err = w.Assign(ctx, conv, conversations.Assignment{Member: &m.Member.ID, Team: conv.AssigneeTeamID})
	if err != nil {
		return err
	}
	return w.Record(ctx, conv, answeredEvent, map[string]any{
		"call_id": models.PublicID(models.PrefixVoiceCall, call.ID),
	})
}

/*
Decline stops the call ringing for the member for good, and has the
queue ring the next one.
*/
func (c *Calls) Decline(ctx context.Context, m authz.Membership, id ids.UUID) error {
	var call models.VoiceCall
	err := c.inWorkspace(ctx, m.Workspace.ID, func(ctx context.Context, tx *database.Tx) error {
		var err error
		call, err = models.New(tx).DeclineVoiceCall(ctx, models.DeclineVoiceCallParams{
			MemberID: m.Member.ID, Now: c.Clock.Now(), WorkspaceID: m.Workspace.ID, ID: id,
		})
		return err
	})
	if errors.Is(err, database.ErrNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("decline call: %w", err)
	}
	c.stopRinging(ctx, models.VoiceCall{ID: call.ID, RungMemberIds: []ids.UUID{m.Member.ID}})
	if len(call.RungMemberIds) == 0 {
		c.advance(ctx, call.WorkspaceID)
	}
	return nil
}

/*
handOver moves the visitor from the agent to the teammate who joined.
*/
func (l *live) handOver(ctx context.Context, member ids.UUID) {
	l.become(StateTeammate)
	l.hush()
	servers, err := l.calls.Relay.Servers(ctx, l.calls.Config.MaxLength)
	if err != nil {
		l.fail(ctx, err)
		return
	}
	writer := l.calls.startScribe(ctx, l.call, l.expects(ctx), func(ctx context.Context, text string) error {
		_, err := l.save(ctx, text)
		return err
	})
	l.mu.Lock()
	l.scribe = writer
	l.mu.Unlock()
	l.show(ctx, says{
		Type: saysState, State: StateTeammate, Servers: servers,
		Teammate: &Person{Name: widget.FirstName(l.calls.memberName(ctx, l.call.WorkspaceID, member))},
	})
}

/*
stopScribe writes down the visitor's last words with a teammate.
*/
func (l *live) stopScribe() {
	l.mu.Lock()
	writer := l.scribe
	l.scribe = nil
	l.mu.Unlock()
	writer.stop()
}

/*
serveTeammate runs the teammate's side until either side hangs up.
*/
func (c *Calls) serveTeammate(ctx context.Context, conn *websocket.Conn, call models.VoiceCall, member ids.UUID) {
	ctx, cancel := context.WithTimeout(ctx, c.Config.MaxLength)
	defer cancel()
	notices := make(chan notice, waiting)
	stop, err := c.listen(ctx, callTopic(call.ID, teammateSide), notices)
	if err != nil {
		log.From(ctx).WarnContext(ctx, "open teammate side", log.Err(err))
		return
	}
	defer stop()
	servers, err := c.Relay.Servers(ctx, c.Config.MaxLength)
	if err != nil {
		log.From(ctx).WarnContext(ctx, "open teammate side", log.Err(err))
		return
	}

	name := c.memberName(ctx, call.WorkspaceID, member)
	who := conversations.Actor{Type: string(enums.AuthorTypeMember), ID: member, Name: name}
	expects := contracts.VoiceExpectation{Languages: c.languages(ctx, call, &member), Names: c.names(ctx, call)}
	writer := c.startScribe(ctx, call, expects, func(ctx context.Context, text string) error {
		return c.appendMember(ctx, call, who, text)
	})
	var work sync.WaitGroup
	defer func() {
		cancel()
		c.tell(ctx, callTopic(call.ID, visitorSide), notice{Kind: noticeEnded})
		work.Wait()
		writer.stop()
	}()
	_ = write(ctx, conn, says{Type: saysState, State: StateTeammate, Servers: servers})
	c.tell(ctx, callTopic(call.ID, visitorSide), notice{Kind: noticeJoined, ID: member})
	work.Go(func() {
		defer cancel()
		read(ctx, conn, func(pcm []byte) { writer.hear(ctx, pcm) }, func(data json.RawMessage) {
			c.tell(ctx, callTopic(call.ID, visitorSide), notice{Kind: noticeSignal, Data: data})
		})
	})
	relayNotices(ctx, conn, notices)
}

/*
relayNotices passes the visitor's signals to the teammate until the call
is over.
*/
func relayNotices(ctx context.Context, conn *websocket.Conn, notices <-chan notice) {
	for {
		select {
		case <-ctx.Done():
			return
		case n := <-notices:
			switch n.Kind {
			case noticeSignal:
				_ = write(ctx, conn, says{Type: saysSignal, Data: n.Data})
			case noticeEnded:
				_ = write(ctx, conn, says{Type: saysState, State: StateEnded})
				return
			}
		}
	}
}
