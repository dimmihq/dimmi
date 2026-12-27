/*
|--------------------------------------------------------------------------
| A Caller Who Waits
|--------------------------------------------------------------------------
|
| The visitor's side of the queue. Their server shows them each new
| standing, tells the queue every few seconds that they are still there,
| and hangs up on the voice, which costs money for as long as it is
| connected, once it said its last word. A visitor whose connection
| breaks keeps their place for a minute and may come back to it.
|
*/

package voicecalls

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/log"

	"github.com/dimmihq/dimmi/app/actions/widget"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/models"
)

/*
hushAfter is how long the voice stays for its words about the wait, and
hushQuiet how long it must have been silent, before it is hung up on.
*/
const (
	hushAfter = 8 * time.Second
	hushQuiet = 3 * time.Second
)

/*
recorded is the language of the waiting lines in resources/widget/lines.
*/
const recorded = "en"

/*
endElsewhere is why a server lets go of a call that is not over: the
visitor came back to it on another socket.
*/
const endElsewhere = "elsewhere"

/*
What the visitor hears as they start to wait.
*/
const (
	holdOn = "Everyone on the team is on another call. Stay on the line and keep your place, " +
		"and I'll connect you as soon as someone is free."
	teamFull = "Too many people are waiting for the team right now. " +
		"They have this conversation and will reply in the chat."
)

/*
enter puts the visitor in the queue and returns where they stand. A
visitor who is past the agent already stays where they are.
*/
func (l *live) enter(ctx context.Context) standing {
	l.mu.Lock()
	state := l.state
	l.mu.Unlock()
	if state != StateAgent {
		return standing{State: state}
	}
	nobody := standing{State: StateAgent}
	if l.calls.Relay == nil || l.conversation == nil {
		return nobody
	}
	s, err := l.calls.enter(ctx, l.call, l.holder)
	if err != nil {
		log.From(ctx).WarnContext(ctx, "queue voice call", log.Err(err))
		return nobody
	}
	if s.State != StateAgent {
		l.become(s.State)
		l.pass(notice{Kind: noticeStanding, Standing: &s})
	}
	return s
}

/*
pass hands the main loop a notice. A full loop misses it, and learns the
same from the queue's next turn.
*/
func (l *live) pass(n notice) {
	select {
	case l.notices <- n:
	default:
	}
}

/*
queued reports whether the visitor waits for a teammate or rings one.
*/
func (l *live) queued() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.state == StateWaiting || l.state == StateRinging
}

/*
stand acts on where the visitor stands now, and returns how long the
call rings, zero when it does not.
*/
func (l *live) stand(ctx context.Context, s standing) time.Duration {
	if l.answered || !l.queued() {
		return 0
	}
	switch s.State {
	case StateAgent:
		return l.giveUp(ctx)
	case StateRinging:
		l.become(StateRinging)
		l.show(ctx, says{Type: saysState, State: StateRinging})
		return max(s.Until.Sub(l.calls.Clock.Now()), time.Millisecond)
	case StateWaiting:
		l.become(StateWaiting)
		l.mu.Lock()
		if l.waitingSince.IsZero() {
			l.waitingSince = l.calls.Clock.Now()
		}
		l.mu.Unlock()
		l.show(ctx, says{
			Type: saysState, State: StateWaiting, Place: s.Place, Wait: s.Wait, Voice: l.waitingVoice(ctx),
		})
	}
	return 0
}

/*
waitingVoice is where the messenger finds the recorded lines that tell
the visitor their place, such as "en/warm": the language they most likely
speak and the voice the agent has. It is empty for a language without
recordings, whose callers read their place.
*/
func (l *live) waitingVoice(ctx context.Context) string {
	if l.lines == nil {
		lines := ""
		if spoken := l.calls.languages(ctx, l.call, nil); len(spoken) > 0 && spoken[0] == recorded {
			lines = recorded + "/" + string(widget.CallsVoice(l.auth.Resolved.Widget))
		}
		l.lines = &lines
	}
	return *l.lines
}

/*
stay tells the queue that the visitor is still there and walks it, now
or when its next turn is due.
*/
func (l *live) stay(ctx context.Context, now bool) {
	if l.answered || !l.queued() {
		return
	}
	l.hushWhenQuiet()
	ws := l.call.WorkspaceID
	err := l.calls.inWorkspace(ctx, ws, func(ctx context.Context, tx *database.Tx) error {
		_, err := models.New(tx).HoldVoiceCallPlace(ctx, models.HoldVoiceCallPlaceParams{
			Now: l.calls.Clock.Now(), WorkspaceID: ws, ID: l.call.ID, HolderID: l.holder,
		})
		return err
	})
	switch {
	case errors.Is(err, database.ErrNotFound):
		l.catchUp(ctx)
	case err != nil:
		log.From(ctx).WarnContext(ctx, "keep place in call queue", log.Err(err))
	case now:
		l.calls.advance(ctx, ws)
	default:
		l.calls.advanceInTurn(ctx, ws)
	}
}

/*
catchUp learns what became of a call that left the queue, in case the
notice of it was lost.
*/
func (l *live) catchUp(ctx context.Context) {
	call, err := l.calls.find(ctx, l.call.WorkspaceID, l.call.ID)
	if err != nil {
		log.From(ctx).WarnContext(ctx, "catch up with call", log.Err(err))
		return
	}
	switch {
	case !l.holds(call):
		l.end(endElsewhere)
	case call.State == StateTeammate:
		l.pass(notice{Kind: noticeAnswered, ID: *call.MemberID})
	case call.State == StateAgent:
		l.pass(notice{Kind: noticeStanding, Standing: &standing{State: StateAgent}})
	case call.State == StateEnded:
		l.end(EndLost)
	}
}

/*
holds reports whether this socket still has the visitor.
*/
func (l *live) holds(call models.VoiceCall) bool {
	return call.HolderID == nil || *call.HolderID == l.holder
}

/*
hushWhenQuiet hangs up on the voice once it told a visitor who waits
about it.
*/
func (l *live) hushWhenQuiet() {
	now := l.calls.Clock.Now()
	l.mu.Lock()
	quiet := l.state == StateWaiting && now.Sub(l.waitingSince) >= hushAfter && now.Sub(l.playback.until) >= hushQuiet
	l.mu.Unlock()
	if quiet {
		l.hush()
	}
}

/*
hush hangs up on the voice for good.
*/
func (l *live) hush() {
	l.mu.Lock()
	open := !l.hushed
	l.hushed = true
	l.mu.Unlock()
	if open {
		_ = l.voice.Close()
	}
}

/*
silent reports whether the voice was hung up on.
*/
func (l *live) silent() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.hushed
}

/*
keepsPlace reports whether a visitor whose connection broke may come
back to their place, and holds it for them.
*/
func (l *live) keepsPlace(ctx context.Context) bool {
	if l.answered || !l.queued() {
		return false
	}
	ctx = context.WithoutCancel(ctx)
	ws := l.call.WorkspaceID
	var call models.VoiceCall
	err := l.calls.inWorkspace(ctx, ws, func(ctx context.Context, tx *database.Tx) error {
		var err error
		call, err = models.New(tx).LoseVoiceCall(ctx, models.LoseVoiceCallParams{
			Now: l.calls.Clock.Now(), WorkspaceID: ws, ID: l.call.ID, HolderID: l.holder,
		})
		return err
	})
	if err != nil {
		if !errors.Is(err, database.ErrNotFound) {
			log.From(ctx).WarnContext(ctx, "keep place of lost caller", log.Err(err))
			return false
		}
		call, err = l.calls.find(ctx, ws, l.call.ID)
		return err == nil && !l.holds(call)
	}
	l.calls.stopRinging(ctx, call)
	l.calls.advance(ctx, ws)
	return true
}

/*
finishLost ends a call whose visitor did not come back in time.
*/
func (c *Calls) finishLost(ctx context.Context, call models.VoiceCall, holder ids.UUID) {
	ctx = context.WithoutCancel(ctx)
	_ = sleep(ctx, c.Clock, keepPlace)
	now, err := c.find(ctx, call.WorkspaceID, call.ID)
	if err != nil {
		log.From(ctx).WarnContext(ctx, "end lost call", log.Err(err))
		return
	}
	if now.HolderID != nil && *now.HolderID == holder {
		c.finish(ctx, call, EndLost)
	}
}

/*
Resume lets a visitor whose connection broke back to their place, with a
new token for their socket.

Errors: [exceptions.ErrCallOver] when they no longer wait.
*/
func (c *Calls) Resume(ctx context.Context, auth widget.Authenticated, id ids.UUID) (Started, error) {
	call, err := c.find(ctx, auth.Session.WorkspaceID, id)
	if err != nil && !errors.Is(err, errToken) {
		return Started{}, err
	}
	if err != nil || call.ContactID != auth.Session.ContactID || !c.waits(call) {
		return Started{}, exceptions.ErrCallOver
	}
	if err := c.Cache.Delete(ctx, openedKey(call, side{})); err != nil {
		return Started{}, fmt.Errorf("reopen call: %w", err)
	}
	token, err := c.issue(call, side{})
	return Started{Call: call, Token: token}, err
}

/*
waits reports whether the caller is in the queue and heard of lately.
*/
func (c *Calls) waits(call models.VoiceCall) bool {
	return (call.State == StateWaiting || call.State == StateRinging) &&
		call.SeenAt != nil && c.Clock.Now().Sub(*call.SeenAt) < keepPlace
}

/*
comeBack takes the visitor's place over from the socket they lost.
*/
func (l *live) comeBack(ctx context.Context) error {
	now := l.calls.Clock.Now()
	return l.calls.inWorkspace(ctx, l.call.WorkspaceID, func(ctx context.Context, tx *database.Tx) error {
		_, err := models.New(tx).ResumeVoiceCall(ctx, models.ResumeVoiceCallParams{
			HolderID: l.holder, Now: now, WorkspaceID: l.call.WorkspaceID, ID: l.call.ID,
			SeenSince: now.Add(-keepPlace),
		})
		if err != nil {
			return fmt.Errorf("resume call: %w", err)
		}
		return nil
	})
}
