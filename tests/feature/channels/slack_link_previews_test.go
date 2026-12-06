package channels_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	slackdriver "github.com/dimmihq/dimmi/app/drivers/channel/slack"
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/models"
	"github.com/dimmihq/dimmi/database/factories"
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

	t.Run("a linked teammate's link in an internal room gets a card", func(t *testing.T) {
		t.Parallel()
		sc, link := previewed(t)

		sc.deliver(linkShared(teamRoom, "U0TEAMMATE", slackdriver.UnfurlFromMessage, link))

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

	t.Run("a link copied from the address bar, with the workspace slug, gets a card", func(t *testing.T) {
		t.Parallel()
		sc, link := previewed(t)
		slugged := strings.Replace(link, "/d/inbox/", "/d/"+sc.Workspace.Workspace.Slug+"/inbox/", 1)

		sc.deliver(linkShared(teamRoom, "U0TEAMMATE", slackdriver.UnfurlFromMessage, slugged))

		calls := sc.slack.called("chat.unfurl")
		require.Len(t, calls, 1)
		assert.Contains(t, calls[0].Body, "Invoice is wrong")
	})

	t.Run("a link still being written gets no card, since its channel is unknown", func(t *testing.T) {
		t.Parallel()
		sc, link := previewed(t)

		sc.deliver(linkShared("COMPOSER", "U0TEAMMATE", slackdriver.UnfurlFromComposer, link))

		assert.Empty(t, sc.slack.called("chat.unfurl"))
	})

	t.Run("a colleague not linked to a teammate gets no card", func(t *testing.T) {
		t.Parallel()
		sc, link := previewed(t)

		sc.deliver(linkShared(teamRoom, "U0COLLEAGUE", slackdriver.UnfurlFromMessage, link))
		sc.deliver(linkShared(teamRoom, "U0COLLEAGUE", slackdriver.UnfurlFromComposer, link))

		assert.Empty(t, sc.slack.called("chat.unfurl"))
	})

	t.Run("a teammate who may not see what the link opens gets no card", func(t *testing.T) {
		t.Parallel()
		sc, conv := discussing(t)
		base := sc.App.Application.Config.App.URL
		link := base + "/d/inbox/all/" + models.PublicID(models.PrefixConversation, conv.ID)
		customer := base + "/d/customers/" + models.PublicID(models.PrefixContact, conv.ContactID)

		sc.deliver(linkShared(teamRoom, "U0TEAMMATE", slackdriver.UnfurlFromMessage, customer))
		require.Len(t, sc.slack.called("chat.unfurl"), 1, "the owner sees the customer")

		noAccess, err := factories.Role(t.Context(), sc.App, factories.RoleOf{
			Workspace: sc.Workspace.Workspace, Name: "No inbox", BaseRole: enums.RoleMember,
			Permissions: []string{"members:read"},
		})
		require.NoError(t, err)
		_, err = factories.WithCustomRole(t.Context(), sc.App, sc.Workspace.Owner, noAccess)
		require.NoError(t, err)

		for _, source := range []string{slackdriver.UnfurlFromMessage, slackdriver.UnfurlFromComposer} {
			sc.deliver(linkShared(teamRoom, "U0TEAMMATE", source, link))
			sc.deliver(linkShared(teamRoom, "U0TEAMMATE", source, customer))
		}

		assert.Len(t, sc.slack.called("chat.unfurl"), 1)
	})

	t.Run("a room with a Slack guest gets no card", func(t *testing.T) {
		t.Parallel()
		sc, link := previewed(t)
		sc.slack.answer("conversations.members", withGuest())

		sc.deliver(linkShared(teamRoom, "U0TEAMMATE", slackdriver.UnfurlFromMessage, link))

		assert.Empty(t, sc.slack.called("chat.unfurl"))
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
}
