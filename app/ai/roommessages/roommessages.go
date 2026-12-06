/*
|--------------------------------------------------------------------------
| Room Messages
|--------------------------------------------------------------------------
|
| A customer's top-level message in a chat room is one choice for the
| decision service: the open conversation it continues, a new
| conversation, or none, when it needs nothing. Which model answers,
| and what happens when one fails, is the service's business. The
| message and the openings are untrusted and cut short, numbered from 1
| in the order given. The question is decisions/room_message.md, with
| decisions/room_message_new.md and decisions/room_message_continues.md
| describing the paths.
|
| A room that would rather catch every request opens a conversation for
| any message the model is not highly sure needs nothing.
|
*/

package roommessages

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/dimmihq/dimmi/app/actions/channels"
	"github.com/dimmihq/dimmi/app/ai/aidecision"
	"github.com/dimmihq/dimmi/app/support/prompts"
)

/*
The most of the new message, and of each conversation's opening, the
model reads.
*/
const (
	maxMessageRunes = 1200
	maxOpeningRunes = 600
)

/*
continuesPath prefixes the path of each open conversation.
*/
const continuesPath = "continues_"

/*
Decider is the [channels.MessageDecider] over the decision service.
*/
type Decider struct {
	Decisions aidecision.Service
}

/*
Decide returns the decision on the message. A workspace with no model to
ask gets [channels.ErrNoVerdict].
*/
func (d *Decider) Decide(ctx context.Context, in channels.DecideInput) (channels.Decision, error) {
	options := []aidecision.Option{{
		ID: channels.DecisionNew, Label: "A new conversation",
		Description: prompts.Task("decisions/room_message_new", nil),
	}}

	for i := range in.Open {
		n := strconv.Itoa(i + 1)
		options = append(options, aidecision.Option{
			ID: continuesPath + n, Label: "Continues conversation [" + n + "]",
			Description: prompts.Task("decisions/room_message_continues", prompts.Vars{"number": n}),
		})
	}

	chosen, err := d.Decisions.Choose(ctx, aidecision.Choice{
		Subject:      aidecision.Subject{WorkspaceID: in.WorkspaceID, Context: text(in)},
		Instructions: prompts.Task("decisions/room_message", nil),
		Options:      options,
	})
	if errors.Is(err, aidecision.ErrNoModel) {
		return channels.Decision{}, fmt.Errorf("%w: %w", channels.ErrNoVerdict, err)
	}

	if err != nil {
		return channels.Decision{}, err
	}

	return decisionOf(chosen, in.Sensitivity), nil
}

/*
decisionOf reads the path chosen as the room's decision: none is
chatter, unless the room would rather catch every request and the model
was not highly sure.
*/
func decisionOf(chosen aidecision.Chosen, sensitivity string) channels.Decision {
	if n, found := strings.CutPrefix(chosen.OptionID, continuesPath); found {
		number, err := strconv.Atoi(n)
		if err == nil {
			return channels.Decision{Kind: channels.DecisionContinues, Continues: number}
		}
	}

	if chosen.OptionID == "" {
		if sensitivity == "aggressive" && chosen.Confidence != aidecision.ConfidenceHigh {
			return channels.Decision{Kind: channels.DecisionNew}
		}

		return channels.Decision{Kind: channels.DecisionChatter}
	}

	return channels.Decision{Kind: channels.DecisionNew}
}

/*
text is the new message and the open conversations, as the model reads
them.
*/
func text(in channels.DecideInput) string {
	var b strings.Builder

	b.WriteString("New message:\n" + cut(in.Text, maxMessageRunes) + "\n\nOpen conversations:\n")

	if len(in.Open) == 0 {
		b.WriteString("(none)\n")
	}

	for i, conv := range in.Open {
		who := "someone else"
		if conv.SameAuthor {
			who = "the same author"
		}

		fmt.Fprintf(&b, "[%d] (started by %s) %s\n", i+1, who,
			strings.ReplaceAll(cut(conv.Opening, maxOpeningRunes), "\n", " "))
	}

	return b.String()
}

/*
cut returns at most limit runes of the text.
*/
func cut(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}

	return string(runes[:limit])
}
