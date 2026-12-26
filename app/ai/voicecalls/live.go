/*
|--------------------------------------------------------------------------
| The Visitor's Side
|--------------------------------------------------------------------------
|
| One live holds a visitor's socket from the first word to the last. Four
| things happen at once on it: the browser's sound is read, the voice's
| events are read, the agent answers one question at a time, and the
| main loop minds the clock and the notices of other processes. Whichever
| ends first ends the call.
|
*/

package voicecalls

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/log"
	"github.com/dimmihq/dimmi/framework/websocket"

	"github.com/dimmihq/dimmi/app/actions/widget"
	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/models"
	"github.com/dimmihq/dimmi/app/support/prompts"
)

/*
How many questions, notices and endings wait for their reader.
*/
const waiting = 32

/*
farewellWait is how long a browser has to play the last words before the
call ends anyway, and joinWait how long a teammate's browser has to
arrive after they answered.
*/
const (
	farewellWait = 20 * time.Second
	joinWait     = 15 * time.Second
)

/*
live is one visitor's call. The mutex guards what the goroutines share:
who hears the visitor, what they said since their last question, whether
these are the last words, the conversation the call is written in, and
whether its timeline says that the call started. Only
the main loop reads answered: a teammate has the call and is on the way.
Only the answering loop reads unclear and failures: how many questions in
a row were not understood, or not answered. The visitor waits in the queue
since waitingSince, hushed says that the voice was hung up on, and the
holder names this socket to the queue.
*/
type live struct {
	calls *Calls
	call  models.VoiceCall
	auth  widget.Authenticated
	agent models.AiAgent
	conn  *websocket.Conn
	line  Line
	voice contracts.VoiceSession

	asks    chan contracts.VoiceEvent
	written chan notice
	notices chan notice
	left    chan time.Duration
	ended   chan string

	mu           sync.Mutex
	state        string
	heard        strings.Builder
	leaving      bool
	conversation *ids.UUID
	answered     bool
	scribe       *scribe
	begun        bool
	playback     playback

	unclear  int
	failures int

	waitingSince time.Time
	hushed       bool
	holder       ids.UUID
	lines        *string
}

/*
serveVisitor runs the call until it ends and returns why it did.
*/
func (c *Calls) serveVisitor(ctx context.Context, conn *websocket.Conn, call models.VoiceCall, holder ids.UUID) string {
	l := &live{
		calls: c, call: call, conn: conn, state: StateAgent, conversation: call.ConversationID, holder: holder,
		asks: make(chan contracts.VoiceEvent, waiting), written: make(chan notice, waiting),
		notices: make(chan notice, waiting), left: make(chan time.Duration, 1), ended: make(chan string, waiting),
	}
	if err := l.open(ctx); err != nil {
		log.From(ctx).WarnContext(ctx, "open voice call", log.Err(err))
		return EndFailed
	}
	defer l.hush()

	stop, err := c.listen(ctx, callTopic(call.ID, visitorSide), l.notices)
	if err != nil {
		log.From(ctx).WarnContext(ctx, "open voice call", log.Err(err))
		return EndFailed
	}
	defer stop()

	ctx, cancel := context.WithCancel(ctx)
	var work sync.WaitGroup
	defer func() {
		cancel()
		work.Wait()
		l.stopScribe()
	}()
	work.Go(func() { l.readBrowser(ctx) })
	if !l.silent() {
		work.Go(func() { l.readVoice(ctx) })
	}
	work.Go(func() { l.answer(ctx) })

	if l.queued() {
		l.calls.advance(ctx, call.WorkspaceID)
	} else {
		l.show(ctx, says{Type: saysState, State: StateAgent})
		if call.ConversationID != nil {
			l.begin(ctx, *call.ConversationID)
		}
		l.speak(ctx, l.greeting())
	}
	reason := l.mind(ctx)
	if reason == EndLost && l.keepsPlace(ctx) {
		return endElsewhere
	}
	c.tell(ctx, callTopic(call.ID, teammateSide), notice{Kind: noticeEnded})
	l.show(ctx, says{Type: saysState, State: StateEnded, Reason: reason})
	return reason
}

/*
open loads who is calling and which agent answers, and starts the voice
unless the visitor comes back to their place in the queue.
*/
func (l *live) open(ctx context.Context) error {
	if err := l.load(ctx); err != nil {
		return err
	}
	if l.calls.waits(l.call) {
		l.state, l.hushed, l.begun = StateWaiting, true, true
		return l.comeBack(ctx)
	}
	line, err := l.calls.Lines.For(ctx, l.call.WorkspaceID)
	if err != nil {
		return err
	}
	if line.Voice == nil {
		return exceptions.ErrCallsUnavailable
	}
	l.line = line
	voice, err := line.Voice.Open(ctx, contracts.VoiceRequest{
		Style: widget.CallsVoice(l.auth.Resolved.Widget),
		Instructions: prompts.Task("calls/voice", prompts.Vars{
			"agent_name": l.agent.Name, "company": l.company(),
		}),
		Reading: prompts.Task("calls/read", nil),
		Expect:  l.expects(ctx),
	})
	if err != nil {
		return fmt.Errorf("open voice: %w", err)
	}
	l.voice = voice
	return nil
}

/*
company is who the visitor called.
*/
func (l *live) company() string {
	if l.agent.ProductName != nil && *l.agent.ProductName != "" {
		return *l.agent.ProductName
	}
	return l.auth.Resolved.Workspace.Name
}

/*
greeting opens the call. It says the visitor is talking to an AI.
*/
func (l *live) greeting() string {
	return "Hi, this is " + l.agent.Name + ", the AI agent at " + l.company() + ". How can I help?"
}

/*
mind watches the clock and the notices until the call ends. The time a
visitor waits doesn't count to the length of their call.
*/
func (l *live) mind(ctx context.Context) string {
	limit := l.calls.Clock.NewTimer(l.calls.Config.MaxLength)
	defer limit.Stop()
	patience := l.calls.Clock.NewTimer(l.calls.Config.MaxLength)
	patience.Stop()
	defer patience.Stop()
	turns := l.calls.Clock.NewTimer(turnEvery)
	defer turns.Stop()

	for {
		select {
		case <-ctx.Done():
			return EndLost
		case reason := <-l.ended:
			return reason
		case <-limit.Chan():
			return EndTimeLimit
		case <-patience.Chan():
			if wait := l.ranOut(ctx); wait > 0 {
				patience.Reset(wait)
			}
		case <-turns.Chan():
			l.stay(ctx, false)
			turns.Reset(turnEvery)
		case wait := <-l.left:
			patience.Reset(wait)
		case n := <-l.notices:
			if n.Kind == noticeJoined {
				patience.Stop()
				limit.Reset(l.calls.Config.MaxLength)
			}
			if wait := l.notice(ctx, n); wait > 0 {
				patience.Reset(wait)
			}
			if l.queued() {
				limit.Stop()
			}
		}
	}
}

/*
ranOut acts on the end of a wait, and returns how long to wait next: a
call that rang too long moves on to the next teammate, and one nobody
came to is given up.
*/
func (l *live) ranOut(ctx context.Context) time.Duration {
	if l.queued() && !l.answered {
		l.stay(ctx, true)
		return 0
	}
	return l.giveUp(ctx)
}

/*
notice acts on what another process says, and returns how long to wait
for what must follow, zero for nothing.
*/
func (l *live) notice(ctx context.Context, n notice) time.Duration {
	switch n.Kind {
	case noticeAnswered:
		l.answered = true
		return joinWait
	case noticeStanding:
		if n.Standing != nil {
			return l.stand(ctx, *n.Standing)
		}
	case noticeJoined:
		l.handOver(ctx, n.ID)
	case noticeSignal:
		l.show(ctx, says{Type: saysSignal, Data: n.Data})
	case noticeEnded:
		l.end(EndTeammate)
	}
	return 0
}

/*
readBrowser passes the visitor's sound on until they hang up.
*/
func (l *live) readBrowser(ctx context.Context) {
	bye := read(ctx, l.conn, func(pcm []byte) { l.hear(ctx, pcm) }, func(data json.RawMessage) {
		l.calls.tell(ctx, callTopic(l.call.ID, teammateSide), notice{Kind: noticeSignal, Data: data})
	})
	if bye {
		l.end(l.goodbye())
		return
	}
	l.end(EndLost)
}

/*
goodbye is why a visitor's hang-up ends the call: a browser hangs up by
itself once it played the last words of a call nobody picked up.
*/
func (l *live) goodbye() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.leaving {
		return EndUnanswered
	}
	return EndVisitor
}

/*
hear gives sound to whoever listens now: the scribe once a teammate holds
the call, and the voice before that. While a teammate's phone rings the
voice still listens, so that the visitor can speak over it.
*/
func (l *live) hear(ctx context.Context, pcm []byte) {
	l.mu.Lock()
	state, writer, leaving := l.state, l.scribe, l.leaving
	l.mu.Unlock()
	switch {
	case state == StateTeammate:
		writer.hear(ctx, pcm)
	case !leaving && !l.silent():
		if err := l.voice.Hear(ctx, pcm); err != nil && ctx.Err() == nil && !l.silent() {
			l.fail(ctx, err)
		}
	}
}

/*
readVoice acts on the voice's events until it ends.
*/
func (l *live) readVoice(ctx context.Context) {
	for {
		e, err := l.voice.Next(ctx)
		if err != nil {
			if ctx.Err() == nil && !l.silent() {
				l.fail(ctx, err)
			}
			return
		}
		l.event(ctx, e)
	}
}

/*
event acts on one event of the voice.
*/
func (l *live) event(ctx context.Context, e contracts.VoiceEvent) {
	switch e.Kind {
	case contracts.VoiceEventAudio:
		if !l.withTeammate() {
			l.plays(e.Audio)
			_ = l.conn.Write(ctx, websocket.Binary, e.Audio)
		}
	case contracts.VoiceEventInterrupted:
		l.cutOff()
		l.show(ctx, says{Type: saysInterrupted})
	case contracts.VoiceEventHeard:
		l.mu.Lock()
		l.heard.WriteString(e.Text)
		l.mu.Unlock()
	case contracts.VoiceEventAsked:
		select {
		case l.asks <- e:
		case <-ctx.Done():
		}
	case contracts.VoiceEventUsed:
		l.calls.spend(ctx, l.call, l.line.Voice.Prices().Cost(e.Usage))
	case contracts.VoiceEventTurnDone:
		l.lastWords(ctx)
	case contracts.VoiceEventRead:
		l.keepReading(ctx, string(e.End), e)
	case contracts.VoiceEventSaid:
	}
}

/*
lastWords tells the browser that the words it plays now are the last.
*/
func (l *live) lastWords(ctx context.Context) {
	l.mu.Lock()
	leaving := l.leaving
	l.mu.Unlock()
	if leaving {
		l.show(ctx, says{Type: saysClosing, Reason: EndUnanswered})
	}
}

/*
withTeammate reports whether a teammate holds the call.
*/
func (l *live) withTeammate() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.state == StateTeammate
}

/*
speak has the voice say something the visitor did not ask for, unless it
was hung up on.
*/
func (l *live) speak(ctx context.Context, text string) {
	if l.silent() {
		return
	}
	if err := l.voice.Say(ctx, text); err != nil && ctx.Err() == nil && !l.silent() {
		l.fail(ctx, err)
	}
}

/*
show sends the browser a message. One that is gone is noticed by its
reader.
*/
func (l *live) show(ctx context.Context, m says) {
	_ = write(ctx, l.conn, m)
}

/*
fail ends the call because its voice broke.
*/
func (l *live) fail(ctx context.Context, err error) {
	if !errors.Is(err, io.EOF) {
		log.From(ctx).WarnContext(ctx, "voice call broke", log.Err(err))
	}
	l.end(EndFailed)
}

/*
end ends the call for the reason; the first one counts.
*/
func (l *live) end(reason string) {
	select {
	case l.ended <- reason:
	default:
	}
}
