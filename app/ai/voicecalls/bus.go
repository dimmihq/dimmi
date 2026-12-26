/*
|--------------------------------------------------------------------------
| Notices Between Processes
|--------------------------------------------------------------------------
|
| What the process holding one side of a call must learn from another:
| that a teammate answered or where the visitor stands in the queue, that the agent wrote
| something outside a turn, what the other browser says about the
| connection they are setting up, and that the call is over. A lost
| notice costs at most a call that rings to its end.
|
*/

package voicecalls

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/log"
	"github.com/dimmihq/dimmi/framework/pubsub"

	appevents "github.com/dimmihq/dimmi/app/events"
)

/*
The kinds of notice.
*/
const (
	noticeAnswered = "answered"
	noticeStanding = "standing"
	noticeJoined   = "joined"
	noticeSignal   = "signal"
	noticeMessage  = "message"
	noticeEnded    = "ended"
)

/*
notice is one thing another process says. Data is a browser's signal,
passed on unread, ID the message or member it is about, and Standing
where the visitor stands in the queue.
*/
type notice struct {
	Kind     string          `json:"kind"`
	ID       ids.UUID        `json:"id"`
	Data     json.RawMessage `json:"data,omitempty"`
	Standing *standing       `json:"standing,omitempty"`
}

/*
callTopic is what one side of a call listens on.
*/
func callTopic(call ids.UUID, side string) string {
	return "voice_call:" + call.String() + ":" + side
}

/*
conversationTopic is where the agent's messages of a conversation are
announced to a call going on in it.
*/
func conversationTopic(conversation ids.UUID) string {
	return "voice_call_conversation:" + conversation.String()
}

/*
tell sends a notice. A failure is logged: every notice also heals by a
timeout.
*/
func (c *Calls) tell(ctx context.Context, topic string, n notice) {
	raw, err := json.Marshal(n)
	if err == nil {
		err = c.Bus.Publish(context.WithoutCancel(ctx), topic, raw)
	}
	if err != nil {
		log.From(ctx).WarnContext(ctx, "tell call", log.Err(err))
	}
}

/*
listen passes the topic's notices to the channel until the context ends.
A full channel drops the notice rather than hold up the bus.
*/
func (c *Calls) listen(ctx context.Context, topic string, to chan<- notice) (pubsub.Unsubscribe, error) {
	stop, err := c.Bus.Subscribe(ctx, topic, func(payload []byte) {
		var n notice
		if json.Unmarshal(payload, &n) != nil {
			return
		}
		select {
		case to <- n:
		default:
		}
	})
	if err != nil {
		return nil, fmt.Errorf("listen to call: %w", err)
	}
	return stop, nil
}

/*
AgentWrote announces a message the agent wrote, so a call going on in its
conversation can read out what came outside a turn, such as how a
confirmed action ended.
*/
func (c *Calls) AgentWrote(ctx context.Context, e appevents.MessageCreated) error {
	if e.Type == "message" && e.AuthorType == "agent" {
		c.tell(ctx, conversationTopic(e.ConversationID), notice{Kind: noticeMessage, ID: e.MessageID})
	}
	return nil
}
