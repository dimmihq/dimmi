/*
|--------------------------------------------------------------------------
| Verdicts The Slack Channel Asks For
|--------------------------------------------------------------------------
|
| Two questions the channel cannot answer by rules alone go to a model
| behind these interfaces: what a customer's new message in a room is,
| chatter, a new request or the continuation of an open conversation,
| and whether a draft the agent wrote gives the same answer as the reply
| a teammate sent.
|
*/

package channels

import (
	"context"
	"errors"

	"github.com/dimmihq/dimmi/framework/ids"
)

/*
ErrNoVerdict is a model's verdict that cannot come: the workspace has no
model to ask, or its month reached the spend cap. Asking again does not
help.
*/
var ErrNoVerdict = errors.New("channels: no model to ask")

/*
MessageDecider reads a top-level message a customer posted in a room,
with the room's recent conversations nobody has answered yet, and
decides what it is: chatter nobody needs to answer, a new request, or
the continuation of one of those conversations.
*/
type MessageDecider interface {
	/*
		Decide returns the decision on the message.
	*/
	Decide(ctx context.Context, in DecideInput) (Decision, error)
}

/*
DecideInput is a new message, as untrusted text, how eagerly the room
wants requests found, and the room's open conversations, newest first.
*/
type DecideInput struct {
	WorkspaceID  ids.UUID
	ConnectionID ids.UUID
	RoomID       ids.UUID
	Text         string
	Sensitivity  string
	Open         []OpenConversation
}

/*
OpenConversation is a candidate conversation: what its customers wrote
first, as untrusted text, and whether the new message's author started
it.
*/
type OpenConversation struct {
	Opening    string
	SameAuthor bool
}

/*
The kinds of decision.
*/
const (
	DecisionChatter   = "chatter"
	DecisionNew       = "new"
	DecisionContinues = "continues"
)

/*
Decision is a decider's verdict: its kind and, for a continuation, the
position in the open conversations, from 1, of the one it continues.
*/
type Decision struct {
	Kind      string
	Continues int
}

/*
DraftJudge compares a draft the agent wrote with the reply the teammate
sent instead.
*/
type DraftJudge interface {
	/*
		Agree reports whether the draft gives the same answer as the
		reply.
	*/
	Agree(ctx context.Context, in DraftComparison) (bool, error)
}

/*
DraftComparison is a draft and the reply sent instead, in their
conversation.
*/
type DraftComparison struct {
	WorkspaceID    ids.UUID
	ConversationID ids.UUID
	Draft          string
	Reply          string
}
