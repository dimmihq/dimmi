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
errorOutcome is the pipeline's word for a turn that broke. It passes the
conversation to the team too.
*/
const errorOutcome = "error"

/*
holdAfter is how long an answer may take before the voice says it is
checking, and holdAgainAfter how long until it says it still is.
*/
const (
	holdAfter      = 1200 * time.Millisecond
	holdAgainAfter = 9 * time.Second
)

/*
What is said when the agent failed, once and again, and when the voice
could not make out the visitor, once, twice and more often in a row.
*/
const (
	notAnswered   = "Sorry, I couldn't get that just now. Could you say it again?"
	stillFailing  = "Sorry, this still isn't working on my side. Try again in a moment, or write to us in this chat."
	notUnderstood = "Sorry, I didn't catch that. Could you say it again?"
	stillUnclear  = "I still can't hear you clearly. Could you say it a little slower, closer to the microphone?"
	tooUnclear    = "I'm sorry, the sound isn't clear enough for me. You can also type it in this chat."
)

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
went on speaking, the message holding them, whether it passed the visitor
to the team and whether it failed.
*/
type spokenReply struct {
	text    string
	message *ids.UUID
	handoff bool
	failed  bool
}

/*
misheard is what to say to a question the voice could not make out. A
machine still wrote words down for it, but wrong ones, so they are
dropped and neither saved nor answered. When nobody spoke, an answer the
noise cut off is said again.
*/
func (l *live) misheard(ctx context.Context, hearing contracts.VoiceHearing) string {
	_ = l.words(ctx, "")
	l.keepReading(ctx, string(hearing), contracts.VoiceEvent{})
	if hearing == contracts.VoiceHearingNothing {
		return l.unheard()
	}
	l.unclear++
	switch l.unclear {
	case 1:
		return notUnderstood
	case 2: //nolint:mnd // The second time in a row.
		return stillUnclear
	}
	return tooUnclear
}

/*
failed is what to say when the agent could not answer.
*/
func (l *live) failed() string {
	l.failures++
	if l.failures == 1 {
		return notAnswered
	}
	return stillFailing
}

/*
held answers a question, and has the voice say it is checking when that
takes a while, and again when it takes long.
*/
func (l *live) held(ctx context.Context, ask contracts.VoiceEvent) spokenReply {
	if l.queued() {
		l.note(ctx, ask)
		return spokenReply{}
	}
	if ask.Hearing == contracts.VoiceHearingUnclear || ask.Hearing == contracts.VoiceHearingNothing {
		return spokenReply{text: l.misheard(ctx, ask.Hearing)}
	}
	l.unclear = 0
	l.answers("")
	done := make(chan struct{})
	var hold sync.WaitGroup
	defer hold.Wait()
	defer close(done)
	hold.Go(func() {
		voice, ok := l.voice.(contracts.VoiceHolder)
		if !ok {
			return
		}
		wait := l.calls.Clock.NewTimer(holdAfter)
		defer wait.Stop()
		for said := 0; ; said++ {
			select {
			case <-done:
				return
			case <-ctx.Done():
				return
			case <-wait.Chan():
			}
			if err := voice.Hold(ctx, said); err != nil && ctx.Err() == nil && !l.silent() {
				l.fail(ctx, err)
			}
			wait.Reset(holdAgainAfter)
		}
	})
	reply := l.turn(ctx, ask)
	if reply.failed {
		reply.text = l.failed()
		return reply
	}
	l.failures = 0
	l.answers(reply.text)
	return reply
}

/*
note saves what the visitor says while the team is asked for. The team
reads it, and nobody answers it out loud.
*/
func (l *live) note(ctx context.Context, ask contracts.VoiceEvent) {
	text := l.words(ctx, ask.Text)
	if text == "" || ask.Hearing == contracts.VoiceHearingUnclear || ask.Hearing == contracts.VoiceHearingNothing {
		return
	}
	if _, err := l.save(ctx, text); err != nil {
		log.From(ctx).WarnContext(ctx, "save spoken message", log.Err(err))
	}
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
		return spokenReply{failed: true}
	}
	res, err := l.run(ctx, posted)
	if err != nil {
		log.From(ctx).WarnContext(ctx, "answer spoken message", log.Err(err))
		return spokenReply{failed: true}
	}
	handoff := res.Outcome == handoffOutcome || res.SkipReason == "handed_off" ||
		res.Outcome == errorOutcome && res.AnswerID != nil
	if res.AnswerID == nil {
		return spokenReply{handoff: handoff}
	}
	reply, err := l.body(ctx, *res.AnswerID)
	if err != nil {
		log.From(ctx).WarnContext(ctx, "read spoken reply", log.Err(err))
		return spokenReply{failed: true, handoff: handoff}
	}
	return spokenReply{text: plain(reply), message: res.AnswerID, handoff: handoff}
}

/*
words are what the visitor said since their last question, waiting a
moment for a transcript that trails it, or else the voice's own account.
A transcript in another script than the account was heard in the wrong
language, so the account counts then too.
*/
func (l *live) words(ctx context.Context, account string) string {
	for waited := time.Duration(0); ; waited += transcriptStep {
		l.mu.Lock()
		heard := strings.TrimSpace(l.heard.String())
		if heard != "" || waited >= transcriptWait {
			l.heard.Reset()
			l.mu.Unlock()
			if heard == "" || foreign(heard, account) {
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
	l.begin(ctx, landed)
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
finish speaks a turn's reply, and puts the visitor in the queue when the
agent passed them on. The reply says so when they have to wait, or that
nobody can take the call, and is then the last thing said.
*/
func (l *live) finish(ctx context.Context, askID string, reply spokenReply) {
	text := reply.text
	if reply.handoff {
		switch s := l.enter(ctx); s.State {
		case StateAgent:
			why := nobodyThere
			if s.Full {
				why = teamFull
			}
			text = strings.TrimSpace(text + " " + why)
			l.leave()
			l.left <- farewellWait
		case StateWaiting:
			text = strings.TrimSpace(text + " " + holdOn)
		}
	}
	if l.silent() {
		return
	}
	if err := l.voice.Reply(ctx, askID, text); err != nil && ctx.Err() == nil && !l.silent() {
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
