/*
|--------------------------------------------------------------------------
| Continuations
|--------------------------------------------------------------------------
|
| A chat room that groups by meaning asks the cheap model whether a new
| top-level message continues one of the room's recent open
| conversations, and which. The message and what each conversation's
| customers wrote first are untrusted and cut short, numbered from 1 in
| the order given, and the answer is that number or 0 for none. A number
| outside the list is no match. The instructions are
| verdicts/continuation.md.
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
	maxContinuationRunes = 1200
	maxOpeningRunes      = 600
)

/*
Continuations matches chat messages with the conversations they
continue, for rooms that group by meaning.
*/
type Continuations struct {
	Verdicts *Verdicts
}

/*
Match returns the model's verdict on the message. A workspace with no
model or no spend left gets [channels.ErrNoVerdict], so the room falls
back without asking again.
*/
func (c *Continuations) Match(ctx context.Context, in channels.MatchInput) (channels.MatchVerdict, error) {
	if len(in.Openings) == 0 {
		return channels.MatchVerdict{}, nil
	}

	schema, err := json.Marshal(map[string]any{
		"type": "object", "additionalProperties": false, "required": []string{"continues"},
		"properties": map[string]any{
			"continues": map[string]any{"type": "integer", "minimum": 0, "maximum": len(in.Openings)},
		},
	})
	if err != nil {
		return channels.MatchVerdict{}, fmt.Errorf("write continuation schema: %w", err)
	}

	var b strings.Builder

	b.WriteString("New message:\n" + cut(in.Text, maxContinuationRunes) + "\n\nOpen conversations:\n")

	for i, opening := range in.Openings {
		fmt.Fprintf(&b, "[%d] %s\n", i+1, strings.ReplaceAll(cut(opening, maxOpeningRunes), "\n", " "))
	}

	var verdict struct {
		Continues int `json:"continues"`
	}

	err = c.Verdicts.ask(ctx, question{
		workspaceID: in.WorkspaceID, kind: "classify", system: prompts.Task(taskContinuation, nil),
		text: b.String(), schemaName: "continuation_verdict", schema: schema,
	}, &verdict)
	if errors.Is(err, ErrNoModel) || errors.Is(err, ErrCapped) {
		return channels.MatchVerdict{}, fmt.Errorf("%w: %w", channels.ErrNoVerdict, err)
	}

	if err != nil {
		return channels.MatchVerdict{}, err
	}

	if verdict.Continues < 0 || verdict.Continues > len(in.Openings) {
		return channels.MatchVerdict{}, nil
	}

	return channels.MatchVerdict{Continues: verdict.Continues}, nil
}
