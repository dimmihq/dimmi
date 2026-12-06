/*
|--------------------------------------------------------------------------
| Room Messages
|--------------------------------------------------------------------------
|
| A customer's top-level message in a chat room goes, with the room's
| recent conversations nobody has answered, to the install's decision
| model, or to the workspace's cheap model on an install without one.
| It says whether the message is chatter, a new request, or the
| continuation of one of those conversations, and which. The message
| and the openings are untrusted and cut short, numbered from 1 in the
| order given. The decision model reads
| verdicts/room_message_question.md with one option per answer, the
| cheap model verdicts/room_message.md; rooms that would rather catch
| every request add verdicts/room_message_eager.md to either.
|
*/

package verdicts

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/dimmihq/dimmi/app/actions/channels"
	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/support/prompts"
)

/*
The most of the new message, and of each conversation's opening, the
model reads.
*/
const (
	maxRoomMessageRunes = 1200
	maxOpeningRunes     = 600
)

/*
ErrNoDecision is a decision model's answer that names none of the
options.
*/
var ErrNoDecision = errors.New("verdicts: the decision model chose no option")

/*
roomQuestion names the one question the decision model is asked, and
continuesOption prefixes the option of each open conversation.
*/
const (
	roomQuestion    = "message"
	continuesOption = "continues_"
)

/*
RoomMessages decides what customers' messages in chat rooms are.
Decision is the install's decision model, nil without one; Verdicts
asks the workspace's cheap model then.
*/
type RoomMessages struct {
	Decision contracts.Decider
	Verdicts *Verdicts
}

/*
Decide returns the decision on the message: the decision model's, or
the cheap model's on an install without one. A workspace with no model
or no spend left gets [channels.ErrNoVerdict], so the room does not ask
again.
*/
func (r *RoomMessages) Decide(ctx context.Context, in channels.DecideInput) (channels.Decision, error) {
	if r.Decision != nil {
		return r.byDecision(ctx, in)
	}

	return r.byModel(ctx, in)
}

/*
byDecision asks the decision model which option fits the message.
*/
func (r *RoomMessages) byDecision(ctx context.Context, in channels.DecideInput) (channels.Decision, error) {
	choices := map[string]string{
		channels.DecisionChatter: prompts.Task(taskRoomChatter, nil),
		channels.DecisionNew:     prompts.Task(taskRoomNew, nil),
	}

	for i := range in.Open {
		n := strconv.Itoa(i + 1)
		choices[continuesOption+n] = prompts.Task(taskRoomContinues, prompts.Vars{"number": n})
	}

	ask := prompts.Task(taskRoomQuestion, nil)
	if in.Sensitivity == "aggressive" {
		ask += "\n\n" + prompts.Task(taskRoomEager, nil)
	}

	res, err := r.Decision.Decide(ctx, contracts.DecisionRequest{
		State: "<untrusted>\n" + strings.ReplaceAll(roomMessageText(in), "</untrusted>", "") + "\n</untrusted>",
		Questions: map[string]contracts.DecisionQuestion{roomQuestion: {
			Type: contracts.DecisionChoice, Instructions: ask, Choices: choices,
		}},
	})
	if err != nil {
		return channels.Decision{}, fmt.Errorf("ask the decision model: %w", err)
	}

	answer, ok := res.Answers[roomQuestion]
	if !ok {
		return channels.Decision{}, ErrNoDecision
	}

	if n, found := strings.CutPrefix(answer.Choice, continuesOption); found {
		number, err := strconv.Atoi(n)
		if err != nil {
			return channels.Decision{}, ErrNoDecision
		}

		return channels.Decision{Kind: channels.DecisionContinues, Continues: number}, nil
	}

	if _, ok := choices[answer.Choice]; !ok {
		return channels.Decision{}, ErrNoDecision
	}

	return channels.Decision{Kind: answer.Choice}, nil
}

/*
byModel asks the workspace's cheap model, held to a schema.
*/
func (r *RoomMessages) byModel(ctx context.Context, in channels.DecideInput) (channels.Decision, error) {
	schema, err := json.Marshal(map[string]any{
		"type": "object", "additionalProperties": false, "required": []string{"kind", "continues"},
		"properties": map[string]any{
			"kind": map[string]any{
				"type": "string",
				"enum": []string{channels.DecisionChatter, channels.DecisionNew, channels.DecisionContinues},
			},
			"continues": map[string]any{
				"type":        "integer",
				"description": "The number of the conversation the message continues, or 0.",
			},
		},
	})
	if err != nil {
		return channels.Decision{}, fmt.Errorf("write room message schema: %w", err)
	}

	system := prompts.Task(taskRoomMessage, nil)
	if in.Sensitivity == "aggressive" {
		system += "\n\n" + prompts.Task(taskRoomEager, nil)
	}

	var verdict struct {
		Kind      string `json:"kind"`
		Continues int    `json:"continues"`
	}

	err = r.Verdicts.ask(ctx, question{
		workspaceID: in.WorkspaceID, kind: "classify", system: system, text: roomMessageText(in),
		schemaName: "room_message_decision", schema: schema,
	}, &verdict)
	if errors.Is(err, ErrNoModel) || errors.Is(err, ErrCapped) {
		return channels.Decision{}, fmt.Errorf("%w: %w", channels.ErrNoVerdict, err)
	}

	if err != nil {
		return channels.Decision{}, err
	}

	return channels.Decision{Kind: verdict.Kind, Continues: verdict.Continues}, nil
}

/*
roomMessageText is the new message and the open conversations, as the
model reads them.
*/
func roomMessageText(in channels.DecideInput) string {
	var b strings.Builder

	b.WriteString("New message:\n" + cut(in.Text, maxRoomMessageRunes) + "\n\nOpen conversations:\n")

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
