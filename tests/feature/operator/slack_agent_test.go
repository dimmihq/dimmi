package operator_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/app/actions/operatorslack"
	"github.com/dimmihq/dimmi/app/models"
)

/*
askRoom is the team's Operator channel, #ask-dimmi.
*/
const askRoom = "C0ASKDIMMI"

func TestOperatorSlackAgent(t *testing.T) {
	t.Parallel()

	t.Run("offers suggested questions when a teammate starts an agent thread", func(t *testing.T) {
		t.Parallel()
		s := newSlackDesk(t)

		require.True(t, s.deliver(map[string]any{
			"type": "assistant_thread_started", "event_ts": askedTS,
			"assistant_thread": map[string]any{
				"user_id": ownerSlack, "channel_id": "D0OWNER", "thread_ts": askedTS,
				"context": map[string]any{"channel_id": teamRoom, "team_id": slackTeam},
			},
		}))

		prompts := s.slack.called("assistant.threads.setSuggestedPrompts")
		require.Len(t, prompts, 1)
		assert.Equal(t, "D0OWNER", prompts[0].Form.Get("channel_id"))
		assert.Equal(t, askedTS, prompts[0].Form.Get("thread_ts"))
		assert.Contains(t, prompts[0].Form.Get("prompts"), "What's waiting for me?")
		assert.Empty(t, s.llm.Sent())
	})

	t.Run("answers a direct message on an installation made for Operator alone", func(t *testing.T) {
		t.Parallel()
		s := newSlackDeskFor(t, "operator")
		require.Equal(t, models.ChannelConnection{}.ID, s.conn.ID, "no channel connection")
		s.grant(ownerSlack)
		s.llm.Script(reply("Two conversations wait on you."))

		s.post(direct(ownerSlack, "what's waiting for me?"))

		updates := s.slack.called("chat.update")
		require.Len(t, updates, 1)
		assert.Contains(t, updates[0].Form.Get("blocks"), "Two conversations wait on you.")
		assert.Contains(t, updates[0].Form.Get("blocks"), operatorslack.Disclaimer)
		assert.Equal(t, 1, s.count("SELECT count(*) FROM operator_slack_threads "+
			"WHERE channel_connection_id IS NULL AND integration_installation_id IS NOT NULL"))
		assert.NotEmpty(t, s.slack.called("agents.sessions.setStatus"), "the thread shows Operator working")
	})

	t.Run("asks someone who is not a teammate to connect on an installation for Operator alone", func(t *testing.T) {
		t.Parallel()
		s := newSlackDeskFor(t, "operator")

		s.post(direct("U0STRANGER", "what's waiting for me?"))

		ephemeral := s.slack.called("chat.postEphemeral")
		require.Len(t, ephemeral, 1)
		assert.Contains(t, ephemeral[0].Form.Get("text"), "/d/settings/integrations")
		assert.Empty(t, s.llm.Sent())
	})

	t.Run("shows Operator on the App Home of an installation for Operator alone", func(t *testing.T) {
		t.Parallel()
		s := newSlackDeskFor(t, "operator")
		s.grant(ownerSlack)

		s.post(map[string]any{"type": "app_home_opened", "user": ownerSlack, "tab": "home", "channel": "D0OWNER"})

		published := s.slack.called("views.publish")
		require.Len(t, published, 1)
		view := published[0].JSON + published[0].Form.Get("view")
		assert.Contains(t, view, "Operator* is your dimmi teammate")
		assert.Contains(t, view, "Assigned to you")
	})
}

func TestOperatorSlackChannel(t *testing.T) {
	t.Parallel()

	pick := func(s *slackDesk, channel string) {
		s.t.Helper()
		s.d.Owner.PutJSON("/api/v1/operator/slack-channel", map[string]any{
			"integration_id": models.PublicID(models.PrefixIntegrationInstallation, s.installation),
			"channel_id":     channel,
		}).AssertOK().AssertJSONPath("data.channel_id", channel)
	}

	t.Run("joins the channel an admin picks and answers a teammate known by their Slack email", func(t *testing.T) {
		t.Parallel()
		s := newSlackDeskFor(t, "operator")
		pick(s, askRoom)
		joined := s.slack.called("conversations.join")
		require.Len(t, joined, 1)
		assert.Equal(t, askRoom, joined[0].Form.Get("channel"))
		s.slack.person("U0COLLEAGUE", s.ownerEmail())
		s.llm.Script(reply("Five urgent conversations today."))

		s.post(map[string]any{
			"type": "message", "channel": askRoom, "channel_type": "channel", "user": "U0COLLEAGUE",
			"team": slackTeam, "ts": askedTS, "text": "summarize today's urgent conversations",
		})

		posts := s.slack.called("chat.postMessage")
		require.Len(t, posts, 1)
		assert.Equal(t, askedTS, posts[0].Form.Get("thread_ts"))
		updates := s.slack.called("chat.update")
		require.Len(t, updates, 1)
		assert.Contains(t, updates[0].Form.Get("blocks"), "Five urgent conversations today.")
		assert.Contains(t, updates[0].Form.Get("blocks"), operatorslack.Disclaimer)
		s.d.Owner.GetJSON("/api/v1/operator/slack-channel").AssertOK().AssertJSONPath("data.channel_name", "ask-dimmi")
	})

	t.Run("tells someone who is not a member that Operator answers the team, and runs nothing", func(t *testing.T) {
		t.Parallel()
		s := newSlackDeskFor(t, "operator")
		pick(s, askRoom)
		s.slack.person("U0OUTSIDER", "outsider@elsewhere.test")

		s.post(map[string]any{
			"type": "message", "channel": askRoom, "channel_type": "channel", "user": "U0OUTSIDER",
			"team": slackTeam, "ts": askedTS, "text": "what are our refund numbers?",
		})

		ephemeral := s.slack.called("chat.postEphemeral")
		require.Len(t, ephemeral, 1)
		assert.Contains(t, ephemeral[0].Form.Get("text"), "Operator answers the team")
		assert.Empty(t, s.slack.called("chat.postMessage"))
		assert.Empty(t, s.llm.Sent())
	})

	t.Run("leaves other channels alone", func(t *testing.T) {
		t.Parallel()
		s := newSlackDeskFor(t, "operator")
		pick(s, askRoom)
		s.slack.person("U0COLLEAGUE", s.ownerEmail())

		s.post(map[string]any{
			"type": "message", "channel": "C0RANDOM", "channel_type": "channel", "user": "U0COLLEAGUE",
			"team": slackTeam, "ts": askedTS, "text": "lunch?",
		})

		assert.Empty(t, s.slack.called("chat.postMessage"))
		assert.Empty(t, s.llm.Sent())
	})

	t.Run("watches the channel as an internal room on an install with channels", func(t *testing.T) {
		t.Parallel()
		s := newSlackDesk(t)
		pick(s, askRoom)

		require.True(t, s.deliver(map[string]any{"type": "member_joined_channel", "user": slackBot, "channel": askRoom}))

		assert.Equal(t, 1, s.count("SELECT count(*) FROM channel_rooms WHERE external_id = '"+askRoom+
			"' AND mode = 'internal' AND trigger = 'off'"))
	})

	t.Run("refuses a channel shared with another organization", func(t *testing.T) {
		t.Parallel()
		s := newSlackDeskFor(t, "operator")

		s.d.Owner.PutJSON("/api/v1/operator/slack-channel", map[string]any{
			"integration_id": models.PublicID(models.PrefixIntegrationInstallation, s.installation),
			"channel_id":     "C0SHARED",
		}).AssertStatus(422).AssertJSONPath("code", "slack_channel_not_team")
		assert.Empty(t, s.slack.called("conversations.join"))
	})
}
