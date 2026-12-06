package channels_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/app/actions/channels"
	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/drivers/llm/fake"
)

/*
decider answers every message with scripted decisions, the last one
again once they run out, standing in for the model that reads a room's
messages. It records what it was asked.
*/
type decider struct {
	mu        sync.Mutex
	decisions []channels.Decision
	errs      []error
	asked     []channels.DecideInput
}

/*
Decide returns the next scripted decision.
*/
func (d *decider) Decide(_ context.Context, in channels.DecideInput) (channels.Decision, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.asked = append(d.asked, in)
	i := len(d.asked) - 1

	var err error
	if len(d.errs) > 0 {
		err = d.errs[min(i, len(d.errs)-1)]
	}

	if len(d.decisions) == 0 {
		return channels.Decision{}, err
	}

	return d.decisions[min(i, len(d.decisions)-1)], err
}

/*
calls returns how many times the decider was asked.
*/
func (d *decider) calls() int {
	d.mu.Lock()
	defer d.mu.Unlock()

	return len(d.asked)
}

/*
answerAll marks every conversation on the connection answered, as a
teammate's reply does.
*/
func (sc *slackCase) answerAll() {
	sc.T.Helper()

	_, err := sc.Operator().Exec(sc.T.Context(),
		"UPDATE conversations SET first_reply_at = now() WHERE channel_connection_id = $1", sc.conn.ID)
	require.NoError(sc.T, err)
}

/*
ts is the Slack timestamp of the nth test message.
*/
func ts(n int) string {
	return fmt.Sprintf("17930000%02d.000100", n)
}

func TestSlackRoomDecisions(t *testing.T) {
	t.Parallel()

	t.Run("a message the model calls a continuation joins that conversation, whoever wrote it", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)
		d := &decider{decisions: []channels.Decision{
			{Kind: channels.DecisionNew}, {Kind: channels.DecisionContinues, Continues: 1},
		}}
		sc.App.Actions.Slack.Channel.Decider = d

		sc.deliver(message(supportRoom, "U0CUSTOMER", ts(1), "CSV export fails with error 500"))
		sc.Clock.Travel(20 * time.Minute)
		sc.deliver(message(supportRoom, "U0OTHER", ts(2), "Same here, my export breaks too"))

		convs := sc.conversations()
		require.Len(t, convs, 1)
		assert.Len(t, sc.messages(convs[0]), 2)
		require.Equal(t, 2, d.calls())
		assert.Empty(t, d.asked[0].Open, "the first message sees nothing open")
		assert.Equal(t, "Same here, my export breaks too", d.asked[1].Text)
		assert.Equal(t, []channels.OpenConversation{{Opening: "CSV export fails with error 500"}}, d.asked[1].Open)
	})

	t.Run("the model is told which open conversation the author started", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)
		d := &decider{decisions: []channels.Decision{{Kind: channels.DecisionNew}}}
		sc.App.Actions.Slack.Channel.Decider = d

		sc.deliver(message(supportRoom, "U0CUSTOMER", ts(1), "CSV export fails"))
		sc.deliver(message(supportRoom, "U0CUSTOMER", ts(2), "forgot to say, it's the EU account"))

		require.Equal(t, 2, d.calls())
		assert.Equal(t, []channels.OpenConversation{{Opening: "CSV export fails", SameAuthor: true}}, d.asked[1].Open)
	})

	t.Run("chatter opens nothing", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)
		chatter := []channels.Decision{{Kind: channels.DecisionChatter}}
		sc.App.Actions.Slack.Channel.Decider = &decider{decisions: chatter}

		sc.deliver(message(supportRoom, "U0CUSTOMER", ts(1), "see you all at the meetup tonight"))

		assert.Empty(t, sc.conversations())
	})

	t.Run("a new request opens its own conversation", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)
		sc.App.Actions.Slack.Channel.Decider = &decider{decisions: []channels.Decision{{Kind: channels.DecisionNew}}}

		sc.deliver(message(supportRoom, "U0CUSTOMER", ts(1), "CSV export fails"))
		sc.deliver(message(supportRoom, "U0CUSTOMER", ts(2), "Also, how do I add a teammate?"))

		assert.Len(t, sc.conversations(), 2)
	})

	t.Run("answered conversations are no longer offered", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)
		d := &decider{decisions: []channels.Decision{{Kind: channels.DecisionNew}}}
		sc.App.Actions.Slack.Channel.Decider = d

		sc.deliver(message(supportRoom, "U0CUSTOMER", ts(1), "CSV export fails"))
		sc.answerAll()
		sc.deliver(message(supportRoom, "U0CUSTOMER", ts(2), "And the import too"))

		require.Equal(t, 2, d.calls())
		assert.Empty(t, d.asked[1].Open)
	})

	t.Run("a number outside the list opens a new conversation", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)
		sc.App.Actions.Slack.Channel.Decider = &decider{decisions: []channels.Decision{
			{Kind: channels.DecisionNew}, {Kind: channels.DecisionContinues, Continues: 4},
		}}

		sc.deliver(message(supportRoom, "U0CUSTOMER", ts(1), "CSV export fails"))
		sc.deliver(message(supportRoom, "U0OTHER", ts(2), "Same here"))

		assert.Len(t, sc.conversations(), 2)
	})

	t.Run("a failing decider leaves the message to open its own conversation", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)
		d := &decider{errs: []error{errors.New("timeout")}}
		sc.App.Actions.Slack.Channel.Decider = d

		sc.deliver(message(supportRoom, "U0CUSTOMER", ts(1), "CSV export fails"))

		assert.Equal(t, 1, d.calls())
		assert.Len(t, sc.conversations(), 1)
	})

	t.Run("a workspace without a model opens a conversation for every message", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)
		d := &decider{errs: []error{channels.ErrNoVerdict}}
		sc.App.Actions.Slack.Channel.Decider = d

		sc.deliver(message(supportRoom, "U0CUSTOMER", ts(1), "CSV export fails"))
		sc.deliver(message(supportRoom, "U0CUSTOMER", ts(2), "with error 500"))

		assert.Equal(t, 2, d.calls())
		assert.Len(t, sc.conversations(), 2)
	})

	t.Run("a room that waits for a mention opens a conversation of the mention, unasked", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)
		sc.setRoom(supportRoom, "shared", "mention")
		d := &decider{decisions: []channels.Decision{{Kind: channels.DecisionChatter}}}
		sc.App.Actions.Slack.Channel.Decider = d

		sc.deliver(message(supportRoom, "U0CUSTOMER", ts(1), "<@U0BOT> the export fails"))

		assert.Equal(t, 0, d.calls())
		assert.Len(t, sc.conversations(), 1)
	})

	t.Run("a room's eagerness reaches the model", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)
		sc.setSetting("request_sensitivity", "aggressive")
		d := &decider{decisions: []channels.Decision{{Kind: channels.DecisionNew}}}
		sc.App.Actions.Slack.Channel.Decider = d

		sc.deliver(message(supportRoom, "U0CUSTOMER", ts(1), "the export seems off"))

		require.Equal(t, 1, d.calls())
		assert.Equal(t, "aggressive", d.asked[0].Sensitivity)
	})

	t.Run("without a decision model the workspace's model decides and records a classify run", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)
		withAgent(sc).Script(
			fake.Step{
				Text:  `{"choice": "new", "confidence": "high"}`,
				Usage: contracts.LLMUsage{InputTokens: 90, Reported: true},
			},
			fake.Step{
				Text:  `{"choice": "continues_1", "confidence": "high"}`,
				Usage: contracts.LLMUsage{InputTokens: 120, Reported: true},
			},
		)

		sc.deliver(message(supportRoom, "U0CUSTOMER", ts(1), "CSV export fails with error 500"))
		sc.deliver(message(supportRoom, "U0OTHER", ts(2), "Same, export broken here"))

		assert.Len(t, sc.conversations(), 1)

		var runs int
		require.NoError(t, sc.Operator().QueryRow(t.Context(),
			"SELECT count(*) FROM ai_runs WHERE workspace_id = $1 AND kind = 'classify' AND status = 'completed'",
			sc.Workspace.Workspace.ID).Scan(&runs))
		assert.Equal(t, 2, runs)
	})
}
