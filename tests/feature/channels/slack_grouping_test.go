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
matcher answers every message with scripted verdicts, the last one
again once they run out, standing in for the model that groups by
meaning. It records what it was asked.
*/
type matcher struct {
	mu       sync.Mutex
	verdicts []channels.MatchVerdict
	errs     []error
	asked    []channels.MatchInput
}

/*
Match returns the next scripted verdict.
*/
func (m *matcher) Match(_ context.Context, in channels.MatchInput) (channels.MatchVerdict, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.asked = append(m.asked, in)
	i := len(m.asked) - 1

	var err error
	if len(m.errs) > 0 {
		err = m.errs[min(i, len(m.errs)-1)]
	}

	if len(m.verdicts) == 0 {
		return channels.MatchVerdict{}, err
	}

	return m.verdicts[min(i, len(m.verdicts)-1)], err
}

/*
calls returns how many times the matcher was asked.
*/
func (m *matcher) calls() int {
	m.mu.Lock()
	defer m.mu.Unlock()

	return len(m.asked)
}

/*
setSupportSettings replaces the support room's settings with the JSON
object.
*/
func (sc *slackCase) setSupportSettings(settings string) {
	sc.T.Helper()

	_, err := sc.Operator().Exec(sc.T.Context(),
		"UPDATE channel_rooms SET settings = $1::jsonb WHERE channel_connection_id = $2 AND external_id = $3",
		settings, sc.conn.ID, supportRoom)
	require.NoError(sc.T, err)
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

func TestSlackGroupingByTime(t *testing.T) {
	t.Parallel()

	t.Run("a room's own window joins one person's messages an hour apart", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)
		sc.setSupportSettings(`{"grouping": "time_window", "group_window_seconds": 7200}`)

		sc.deliver(message(supportRoom, "U0CUSTOMER", ts(1), "The export fails"))
		sc.Clock.Travel(time.Hour)
		sc.deliver(message(supportRoom, "U0CUSTOMER", ts(2), "Still failing this morning"))

		convs := sc.conversations()
		require.Len(t, convs, 1)
		assert.Len(t, sc.messages(convs[0]), 2)
	})

	t.Run("without a window of its own the room joins messages two minutes apart only", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)
		sc.setSupportSettings(`{"grouping": "time_window"}`)

		sc.deliver(message(supportRoom, "U0CUSTOMER", ts(1), "The export fails"))
		sc.Clock.Travel(time.Hour)
		sc.deliver(message(supportRoom, "U0CUSTOMER", ts(2), "Still failing this morning"))

		assert.Len(t, sc.conversations(), 2)
	})

	t.Run("an any-author window joins different people until the team answers", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)
		sc.setSupportSettings(`{"grouping": "time_window", "group_any_author_seconds": 3600}`)

		sc.deliver(message(supportRoom, "U0CUSTOMER", ts(1), "The export fails"))
		sc.Clock.Travel(30 * time.Minute)
		sc.deliver(message(supportRoom, "U0OTHER", ts(2), "Same for me"))

		convs := sc.conversations()
		require.Len(t, convs, 1)
		assert.Len(t, sc.messages(convs[0]), 2)

		sc.answerAll()
		sc.deliver(message(supportRoom, "U0OTHER", ts(3), "And the import too"))

		assert.Len(t, sc.conversations(), 2, "a reply from the team ends the group")
	})

	t.Run("an any-author window that passed opens a new conversation", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)
		sc.setSupportSettings(`{"grouping": "time_window", "group_any_author_seconds": 600}`)

		sc.deliver(message(supportRoom, "U0CUSTOMER", ts(1), "The export fails"))
		sc.Clock.Travel(time.Hour)
		sc.deliver(message(supportRoom, "U0OTHER", ts(2), "Same for me"))

		assert.Len(t, sc.conversations(), 2)
	})

	t.Run("a mention room groups by time once it chooses to", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)
		sc.setRoom(supportRoom, "shared", "mention")
		sc.setSupportSettings(`{"grouping": "time_window"}`)

		sc.deliver(message(supportRoom, "U0CUSTOMER", ts(1), "<@U0BOT> the export fails"))
		sc.deliver(message(supportRoom, "U0CUSTOMER", ts(2), "<@U0BOT> with error 500"))

		assert.Len(t, sc.conversations(), 1)
	})
}

func TestSlackGroupingPerMessage(t *testing.T) {
	t.Parallel()

	sc := connectedCase(t)
	sc.setSupportSettings(`{"grouping": "per_message"}`)

	sc.deliver(message(supportRoom, "U0CUSTOMER", ts(1), "The export fails"))
	sc.deliver(message(supportRoom, "U0CUSTOMER", ts(2), "with error 500"))

	assert.Len(t, sc.conversations(), 2)
}

func TestSlackGroupingByMeaning(t *testing.T) {
	t.Parallel()

	t.Run("a message the model says continues a conversation joins it, whoever wrote it", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)
		sc.setSupportSettings(`{"grouping": "meaning"}`)
		m := &matcher{verdicts: []channels.MatchVerdict{{Continues: 1}}}
		sc.App.Actions.Slack.Channel.Matcher = m

		sc.deliver(message(supportRoom, "U0CUSTOMER", ts(1), "CSV export fails with error 500"))
		assert.Equal(t, 0, m.calls(), "a room with nothing open asks nothing")

		sc.Clock.Travel(20 * time.Minute)
		sc.deliver(message(supportRoom, "U0OTHER", ts(2), "Same here, my export breaks too"))

		convs := sc.conversations()
		require.Len(t, convs, 1)
		assert.Len(t, sc.messages(convs[0]), 2)
		require.Equal(t, 1, m.calls())
		assert.Equal(t, "Same here, my export breaks too", m.asked[0].Text)
		assert.Equal(t, []string{"CSV export fails with error 500"}, m.asked[0].Openings)
	})

	t.Run("a message the model says continues nothing opens its own conversation", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)
		sc.setSupportSettings(`{"grouping": "meaning"}`)
		sc.App.Actions.Slack.Channel.Matcher = &matcher{verdicts: []channels.MatchVerdict{{Continues: 0}}}

		sc.deliver(message(supportRoom, "U0CUSTOMER", ts(1), "CSV export fails"))
		sc.deliver(message(supportRoom, "U0CUSTOMER", ts(2), "Also, how do I add a teammate?"))

		assert.Len(t, sc.conversations(), 2)
	})

	t.Run("a failing model is asked again, then the room groups by time", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)
		sc.setSupportSettings(`{"grouping": "meaning"}`)
		m := &matcher{errs: []error{errors.New("timeout")}}
		sc.App.Actions.Slack.Channel.Matcher = m

		sc.deliver(message(supportRoom, "U0CUSTOMER", ts(1), "CSV export fails"))
		sc.deliver(message(supportRoom, "U0CUSTOMER", ts(2), "with error 500"))
		assert.Equal(t, 2, m.calls())
		assert.Len(t, sc.conversations(), 1, "the same person within two minutes joins")

		sc.deliver(message(supportRoom, "U0OTHER", ts(3), "Same for me"))
		assert.Len(t, sc.conversations(), 2)
	})

	t.Run("a workspace without a model is asked once and groups by time", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)
		sc.setSupportSettings(`{"grouping": "meaning"}`)
		m := &matcher{errs: []error{channels.ErrNoVerdict}}
		sc.App.Actions.Slack.Channel.Matcher = m

		sc.deliver(message(supportRoom, "U0CUSTOMER", ts(1), "CSV export fails"))
		sc.deliver(message(supportRoom, "U0CUSTOMER", ts(2), "with error 500"))

		assert.Equal(t, 1, m.calls())
		assert.Len(t, sc.conversations(), 1)
	})

	t.Run("the AI trigger lets requests through and the grouping places them", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)
		sc.setRoom(supportRoom, "shared", "ai")
		sc.setSupportSettings(`{"grouping": "meaning"}`)
		sc.App.Actions.Slack.Channel.Classifier = classifier{verdict: channels.RequestVerdict{
			Kind: "request", Confidence: 0.9,
		}}
		sc.App.Actions.Slack.Channel.Matcher = &matcher{verdicts: []channels.MatchVerdict{{Continues: 1}}}

		sc.deliver(message(supportRoom, "U0CUSTOMER", ts(1), "CSV export fails"))
		sc.deliver(message(supportRoom, "U0OTHER", ts(2), "Export broken for us as well"))

		assert.Len(t, sc.conversations(), 1)
	})

	t.Run("the workspace's model decides and records a classify run", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)
		sc.setSupportSettings(`{"grouping": "meaning"}`)
		withAgent(sc).Script(fake.Step{
			Text: `{"continues": 1}`, Usage: contracts.LLMUsage{InputTokens: 120, Reported: true},
		})

		sc.deliver(message(supportRoom, "U0CUSTOMER", ts(1), "CSV export fails with error 500"))
		sc.deliver(message(supportRoom, "U0OTHER", ts(2), "Same, export broken here"))

		assert.Len(t, sc.conversations(), 1)

		var runs int
		require.NoError(t, sc.Operator().QueryRow(t.Context(),
			"SELECT count(*) FROM ai_runs WHERE workspace_id = $1 AND kind = 'classify' AND status = 'completed'",
			sc.Workspace.Workspace.ID).Scan(&runs))
		assert.Equal(t, 1, runs)
	})
}
