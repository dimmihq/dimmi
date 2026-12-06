package channels_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	slackdriver "github.com/dimmihq/dimmi/app/drivers/channel/slack"
	"github.com/dimmihq/dimmi/app/models"
)

/*
runToken is the token Slack hands one run of the step.
*/
const runToken = "xwfp-" + "run-token"

/*
stepRun is a function_executed event running the step that opens a
conversation, with the inputs.
*/
func stepRun(inputs map[string]any) map[string]any {
	return map[string]any{
		"type":                  "function_executed",
		"function":              map[string]any{"id": "Fn0STEP", "callback_id": "create_dimmi_conversation"},
		"inputs":                inputs,
		"function_execution_id": "Fx0RUN",
		"bot_access_token":      runToken,
		"event_ts":              "1793000000.000500",
	}
}

func TestSlackWorkflowStep(t *testing.T) {
	t.Parallel()

	t.Run("opens a conversation for the customer in the channel's thread and completes the run", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)

		sc.deliver(stepRun(map[string]any{
			"channel_id": supportRoom, "user": "U0CUSTOMER", "title": "Export broken",
			"message": "The CSV export fails with error 500",
		}))

		convs := sc.conversations()
		require.Len(t, convs, 1)
		require.NotNil(t, convs[0].Subject)
		assert.Equal(t, "Export broken", *convs[0].Subject)

		posted := sc.posted(supportRoom)
		require.NotEmpty(t, posted)
		assert.Contains(t, posted[0].Form.Get("text"), "The CSV export fails with error 500")
		assert.Contains(t, posted[0].Form.Get("text"), "<@U0CUSTOMER>")

		room := sc.room(supportRoom)
		require.NotNil(t, convs[0].ExternalThreadKey)
		assert.Equal(t, slackdriver.RoomThreadKey(room.ID, "1730000500.000200"), *convs[0].ExternalThreadKey)

		msgs := sc.messages(convs[0])
		require.Len(t, msgs, 1)
		assert.Equal(t, "The CSV export fails with error 500", body(msgs[0]))

		done := sc.slack.called("functions.completeSuccess")
		require.Len(t, done, 1)
		assert.Equal(t, runToken, done[0].Token)

		var sent struct {
			ExecutionID string            `json:"function_execution_id"`
			Outputs     map[string]string `json:"outputs"`
		}
		require.NoError(t, json.Unmarshal([]byte(done[0].Body), &sent))
		assert.Equal(t, "Fx0RUN", sent.ExecutionID)
		assert.Contains(t, sent.Outputs["conversation_url"],
			"/d/inbox/all/"+models.PublicID(models.PrefixConversation, convs[0].ID))
		assert.Empty(t, sc.slack.called("functions.completeError"))
	})

	cases := []struct {
		name   string
		inputs map[string]any
		want   string
	}{
		{
			"a channel dimmi does not watch fails the run",
			map[string]any{"channel_id": "C0NOWHERE", "user": "U0CUSTOMER", "message": "Help"},
			"dimmi does not watch that channel",
		},
		{
			"a teammate is no customer",
			map[string]any{"channel_id": supportRoom, "user": "U0TEAMMATE", "message": "Help"},
			"on your team",
		},
		{
			"an empty message fails the run",
			map[string]any{"channel_id": supportRoom, "user": "U0CUSTOMER", "message": "  "},
			"Add a message",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			sc := connectedCase(t)

			sc.deliver(stepRun(c.inputs))

			assert.Empty(t, sc.conversations())
			assert.Empty(t, sc.slack.called("functions.completeSuccess"))

			failed := sc.slack.called("functions.completeError")
			require.Len(t, failed, 1)
			assert.Equal(t, runToken, failed[0].Token)
			assert.Contains(t, failed[0].Body, `"function_execution_id":"Fx0RUN"`)
			assert.Contains(t, failed[0].Body, c.want)
		})
	}

	t.Run("a Slack failure while opening fails the run with a message to try again", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)
		sc.slack.answer("chat.postMessage", slackAnswer{status: 200, body: refused("channel_not_found")})

		sc.deliver(stepRun(map[string]any{"channel_id": supportRoom, "user": "U0CUSTOMER", "message": "Help"}))

		assert.Empty(t, sc.conversations())

		failed := sc.slack.called("functions.completeError")
		require.Len(t, failed, 1)
		assert.Contains(t, failed[0].Body, "Try again")
	})
}
