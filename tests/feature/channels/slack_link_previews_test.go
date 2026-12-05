package channels_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	slackdriver "github.com/dimmihq/dimmi/app/drivers/channel/slack"
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/models"
)

/*
linkShared is a link_shared event of the user's message in the channel
with the link, from the source.
*/
func linkShared(channel, user, source, link string) map[string]any {
	return map[string]any{
		"type": "link_shared", "channel": channel, "user": user, "message_ts": secondTS, "source": source,
		"unfurl_id": "U0UNFURL.abc", "is_bot_user_member": true,
		"links": []map[string]any{{"domain": "dimmi.test", "url": link}},
	}
}

func TestSlackLinkPreviews(t *testing.T) {
	t.Parallel()

	previewed := func(t *testing.T) (*slackCase, string) {
		t.Helper()

		sc, conv := discussing(t)

		public := models.PublicID(models.PrefixConversation, conv.ID)

		return sc, sc.App.Application.Config.App.URL + "/d/inbox/all/" + public
	}

	t.Run("a colleague's link in an internal room gets a card", func(t *testing.T) {
		t.Parallel()
		sc, link := previewed(t)

		sc.deliver(linkShared(teamRoom, "U0COLLEAGUE", slackdriver.UnfurlFromMessage, link))

		calls := sc.slack.called("chat.unfurl")
		require.Len(t, calls, 1)

		var sent struct {
			Channel string                    `json:"channel"`
			TS      string                    `json:"ts"`
			Unfurls map[string]map[string]any `json:"unfurls"`
		}
		require.NoError(t, json.Unmarshal([]byte(calls[0].Body), &sent))
		assert.Equal(t, teamRoom, sent.Channel)
		assert.Equal(t, secondTS, sent.TS)
		require.Contains(t, sent.Unfurls, link)
		assert.Contains(t, calls[0].Body, "Invoice is wrong")
		assert.Contains(t, calls[0].Body, "Ann")
		assert.NotContains(t, calls[0].Body, "rich_text")
	})

	t.Run("a link being written gets a card only for a linked teammate", func(t *testing.T) {
		t.Parallel()
		sc, link := previewed(t)

		sc.deliver(linkShared(teamRoom, "U0COLLEAGUE", slackdriver.UnfurlFromComposer, link))
		assert.Empty(t, sc.slack.called("chat.unfurl"))

		sc.deliver(linkShared(teamRoom, "U0TEAMMATE", slackdriver.UnfurlFromComposer, link))
		calls := sc.slack.called("chat.unfurl")
		require.Len(t, calls, 1)
		assert.Contains(t, calls[0].Body, `"unfurl_id":"U0UNFURL.abc"`)
		assert.Contains(t, calls[0].Body, `"source":"composer"`)
	})

	t.Run("shared, customer and direct conversations, and foreign links, get nothing", func(t *testing.T) {
		t.Parallel()
		sc, link := previewed(t)

		sc.deliver(linkShared(supportRoom, "U0TEAMMATE", slackdriver.UnfurlFromMessage, link))

		dm := linkShared("D0DIRECT", "U0TEAMMATE", slackdriver.UnfurlFromMessage, link)
		sc.deliver(dm)

		sc.deliver(linkShared(teamRoom, "U0TEAMMATE", slackdriver.UnfurlFromMessage,
			"https://elsewhere.example/d/inbox/all/conv_nothing"))
		sc.deliver(linkShared(teamRoom, "U0TEAMMATE", slackdriver.UnfurlFromMessage,
			sc.App.Application.Config.App.URL+"/d/inbox/all/conv_doesnotexist"))

		sc.setRoom(teamRoom, "community", "off")
		sc.deliver(linkShared(teamRoom, "U0TEAMMATE", slackdriver.UnfurlFromMessage, link))

		assert.Empty(t, sc.slack.called("chat.unfurl"))
	})

	t.Run("an install without the link scopes keeps working", func(t *testing.T) {
		t.Parallel()
		sc, link := previewed(t)
		sc.slack.answer("chat.unfurl", slackAnswer{status: 200, body: refused("missing_scope")})

		sc.deliver(linkShared(teamRoom, "U0TEAMMATE", slackdriver.UnfurlFromMessage, link))
		require.Len(t, sc.slack.called("chat.unfurl"), 1)

		var status string
		require.NoError(t, sc.Operator().QueryRow(t.Context(),
			"SELECT status FROM channel_inbound_events WHERE channel_connection_id = $1 "+
				"ORDER BY created_at DESC, id DESC LIMIT 1", sc.conn.ID).Scan(&status))
		assert.Equal(t, string(enums.ChannelEventProcessed), status)
	})
}
