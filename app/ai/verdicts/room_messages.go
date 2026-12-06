/*
|--------------------------------------------------------------------------
| Room Messages
|--------------------------------------------------------------------------
|
| A customer's top-level message in a chat room goes to the cheap model
| with the room's recent conversations nobody has answered. It says
| whether the message is chatter, a new request, or the continuation of
| one of those conversations, and which. The message and the openings
| are untrusted and cut short, numbered from 1 in the order given. The
| instructions are verdicts/room_message.md, with
| verdicts/room_message_eager.md added for rooms that would rather catch
| every request.
|
*/

package verdicts

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/dimmihq/dimmi/app/actions/channels"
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
RoomMessages decides what customers' messages in chat rooms are.
*/
type RoomMessages struct {
	Verdicts *Verdicts
}

/*
Decide returns the model's decision on the message. A workspace with no
model or no spend left gets [channels.ErrNoVerdict], so the room does
not ask again.
*/
func (r *RoomMessages) Decide(ctx context.Context, in channels.DecideInput) (channels.Decision, error) {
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
