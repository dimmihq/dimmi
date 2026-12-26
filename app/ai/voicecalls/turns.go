/*
|--------------------------------------------------------------------------
| Turns Of The Agent
|--------------------------------------------------------------------------
|
| What the visitor says becomes their message and starts the agent at
| once. The chat's own answer job is still queued for the message and
| steps aside when it finds this run, so a call that breaks mid-answer
| is answered in the chat.
|
| Questions are answered one at a time and in order. Messages the agent
| writes outside a turn, such as how a confirmed action ended, are read
| out in between.
|
*/

package voicecalls

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/log"

	"github.com/dimmihq/dimmi/app/actions/widget"
	"github.com/dimmihq/dimmi/app/ai/agents"
	"github.com/dimmihq/dimmi/app/ai/pipeline"
	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/models"
)

/*
transcriptWait is how long the exact words of a question may trail it,
and transcriptStep how often to look.
*/
const (
	transcriptWait = 900 * time.Millisecond
	transcriptStep = 50 * time.Millisecond
)

/*
handoffOutcome is the pipeline's word for a conversation passed to the
team.
*/
const handoffOutcome = "handoff"

/*
holdAfter is how long an answer may take before the voice says it is
checking.
*/
const holdAfter = 1200 * time.Millisecond

/*
notAnswered is said when the agent failed.
*/
const notAnswered = "I couldn't look that up just now. Could you say it again?"

/*
load reads the visitor behind the call and the agent that answers it.
*/
func (l *live) load(ctx context.Context) error {
	call := l.call
	resolved, err := l.calls.Directory.Find(ctx, call.WidgetID)
	if err != nil {
		return err
	}
	return l.calls.inWorkspace(ctx, call.WorkspaceID, func(ctx context.Context, tx *database.Tx) error {
		q := models.New(tx)
		if call.SessionID == nil {
			return exceptions.ErrSessionRevoked
		}
		session, err := q.FindWidgetSession(ctx, models.FindWidgetSessionParams{
			WorkspaceID: call.WorkspaceID, ID: *call.SessionID,
		})
		if err != nil {
			return fmt.Errorf("find call session: %w", err)
		}
		l.auth = widget.Authenticated{Session: session, Resolved: resolved}
		l.agent, err = agents.DefaultAnswerer(ctx, q, call.WorkspaceID)
		return err
	})
}

/*
answer takes the visitor's questions one at a time until the call ends.
*/
func (l *live) answer(ctx context.Context) {
	spoken := map[ids.UUID]bool{}
	stop := func() {}
	defer func() { stop() }() //nolint:gocritic // stop changes with the conversation.
	if l.conversation != nil {
		stop = l.follow(ctx, *l.conversation)
	}
	for {
		select {
		case <-ctx.Done():
			return
		case n := <-l.written:
			if !spoken[n.ID] && !l.withTeammate() {
				l.readOut(ctx, n.ID)
			}
		case ask := <-l.asks:
			before := l.conversation
			reply := l.held(ctx, ask)
			if l.conversation != before {
				stop()
				stop = l.follow(ctx, *l.conversation)
			}
			if reply.message != nil {
				spoken[*reply.message] = true
			}
			l.finish(ctx, ask.AskID, reply)
		}
	}
}

/*
follow listens for what the agent writes in the conversation outside a
turn.
*/
func (l *live) follow(ctx context.Context, conversation ids.UUID) func() {
	stop, err := l.calls.listen(ctx, conversationTopic(conversation), l.written)
	if err != nil {
		log.From(ctx).WarnContext(ctx, "follow call conversation", log.Err(err))
		return func() {}
	}
	return stop
}

/*
spokenReply is what the agent answered: its words, none when the customer
went on speaking, the message holding them and whether it passed the
visitor to the team.
*/
type spokenReply struct {
	text    string
	message *ids.UUID
	handoff bool
}

/*
held answers a question, and has the voice say it is checking when that
takes a while.
*/
func (l *live) held(ctx context.Context, ask contracts.VoiceEvent) spokenReply {
	done := make(chan struct{})
	var hold sync.WaitGroup
	defer hold.Wait()
	defer close(done)
	hold.Go(func() {
		wait := l.calls.Clock.NewTimer(holdAfter)
		defer wait.Stop()
		select {
		case <-done:
		case <-ctx.Done():
		case <-wait.Chan():
			if err := l.voice.Hold(ctx); err != nil && ctx.Err() == nil {
				l.fail(ctx, err)
			}
		}
	})
	return l.turn(ctx, ask)
}

/*
turn saves a question and has the agent answer it.
*/
func (l *live) turn(ctx context.Context, ask contracts.VoiceEvent) spokenReply {
	text := l.words(ctx, ask.Text)
	if text == "" {
		return spokenReply{}
	}
	posted, err := l.save(ctx, text)
	if err != nil {
		log.From(ctx).WarnContext(ctx, "save spoken message", log.Err(err))
		return spokenReply{text: notAnswered}
	}
	res, err := l.run(ctx, posted)
	if err != nil {
		log.From(ctx).WarnContext(ctx, "answer spoken message", log.Err(err))
		return spokenReply{text: notAnswered}
	}
	handoff := res.Outcome == handoffOutcome || res.SkipReason == "handed_off"
	if res.AnswerID == nil {
		return spokenReply{handoff: handoff}
	}
	reply, err := l.body(ctx, *res.AnswerID)
	if err != nil {
		log.From(ctx).WarnContext(ctx, "read spoken reply", log.Err(err))
		return spokenReply{text: notAnswered, handoff: handoff}
	}
	return spokenReply{text: plain(reply), message: res.AnswerID, handoff: handoff}
}

/*
words are what the visitor said since their last question, waiting a
moment for a transcript that trails it, or else the voice's own account.
*/
func (l *live) words(ctx context.Context, account string) string {
	for waited := time.Duration(0); ; waited += transcriptStep {
		l.mu.Lock()
		heard := strings.TrimSpace(l.heard.String())
		if heard != "" || waited >= transcriptWait {
			l.heard.Reset()
			l.mu.Unlock()
			if heard == "" {
				return strings.TrimSpace(account)
			}
			return heard
		}
		l.mu.Unlock()
		if sleep(ctx, l.calls.Clock, transcriptStep) != nil {
			return ""
		}
	}
}

/*
save posts the words as the visitor's message, and names the
conversation they landed in when the call had none.
*/
func (l *live) save(ctx context.Context, text string) (widget.PostedMessage, error) {
	posted, err := l.calls.Post.Handle(ctx, widget.MessageInput{
		Auth: l.auth, Conversation: l.conversation, ClientID: ids.New().String(), Body: text, Spoken: true,
	})
	if err != nil {
		return posted, err
	}
	landed := posted.Conversation.ID
	if l.conversation != nil && *l.conversation == landed {
		return posted, nil
	}
	l.mu.Lock()
	l.conversation = &landed
	l.mu.Unlock()
	l.show(ctx, says{Type: saysConversation, Conversation: models.PublicID(models.PrefixConversation, landed)})
	return posted, l.calls.inWorkspace(ctx, l.call.WorkspaceID, func(ctx context.Context, tx *database.Tx) error {
		return models.New(tx).SetVoiceCallConversation(ctx, models.SetVoiceCallConversationParams{
			ConversationID: &landed, Now: l.calls.Clock.Now(), WorkspaceID: l.call.WorkspaceID, ID: l.call.ID,
		})
	})
}

/*
runTries is how often to look again while another run holds the message.
*/
const runTries = 30

/*
run has the agent answer the message.
*/
func (l *live) run(ctx context.Context, posted widget.PostedMessage) (*pipeline.Result, error) {
	args := pipeline.Args{
		WorkspaceID: l.call.WorkspaceID, ConversationID: posted.Conversation.ID, TriggerMessageID: posted.Message.ID,
		Kind: "conversation", QueuedAt: l.calls.Clock.Now(), Spoken: true,
	}
	for try := 1; ; try++ {
		res, err := l.calls.Agent.Run(ctx, args)
		if !errors.Is(err, pipeline.ErrInFlight) || try == runTries {
			return res, err
		}
		if err := sleep(ctx, l.calls.Clock, time.Second); err != nil {
			return nil, err
		}
	}
}

/*
body reads a message of the conversation.
*/
func (l *live) body(ctx context.Context, id ids.UUID) (string, error) {
	var text string
	err := l.calls.inWorkspace(ctx, l.call.WorkspaceID, func(ctx context.Context, tx *database.Tx) error {
		m, err := models.New(tx).FindMessage(ctx, models.FindMessageParams{
			WorkspaceID: l.call.WorkspaceID, ConversationID: *l.conversation, ID: id,
		})
		if err != nil {
			return fmt.Errorf("find spoken message: %w", err)
		}
		if m.Body != nil {
			text = *m.Body
		}
		return nil
	})
	return text, err
}

/*
readOut speaks a message the agent wrote outside a turn.
*/
func (l *live) readOut(ctx context.Context, id ids.UUID) {
	text, err := l.body(ctx, id)
	if err != nil {
		log.From(ctx).WarnContext(ctx, "read out message", log.Err(err))
		return
	}
	if text = plain(text); text != "" {
		l.speak(ctx, text)
	}
}

/*
finish speaks a turn's reply, and rings the team when the agent passed
the visitor on. When nobody can be rung the reply says so and is the
last thing said.
*/
func (l *live) finish(ctx context.Context, askID string, reply spokenReply) {
	text := reply.text
	if reply.handoff && !l.ring(ctx) {
		text = strings.TrimSpace(text + " " + nobodyThere)
		l.leave()
		l.rang <- ringing{wait: farewellWait}
	}
	if err := l.voice.Reply(ctx, askID, text); err != nil && ctx.Err() == nil {
		l.fail(ctx, err)
	}
}

/*
leave marks what is said next as the last words.
*/
func (l *live) leave() {
	l.mu.Lock()
	l.leaving = true
	l.mu.Unlock()
}
