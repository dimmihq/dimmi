package channels_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/models"
)

/*
withGuest is the team room's member list with a Slack guest in it.
*/
func withGuest() slackAnswer {
	return slackAnswer{
		status: 200,
		body:   `{"ok": true, "members": ["U0TEAMMATE", "U0GUEST"], "response_metadata": {"next_cursor": ""}}`,
	}
}

func TestSlackDiscussionLimits(t *testing.T) {
	t.Parallel()

	t.Run("a room with a Slack guest takes no discussion", func(t *testing.T) {
		t.Parallel()
		sc, conv := discussing(t)
		sc.slack.answer("conversations.members", withGuest())

		sc.ActingAsOwner().GetJSON("/api/v1/channels/slack/discussion-rooms").AssertOK().AssertJSONMissing("data.0")

		room := models.PublicID(models.PrefixChannelRoom, sc.room(teamRoom).ID)
		sc.ActingAsOwner().PostJSON(discussionPath(conv), map[string]any{"room_id": room}).AssertNotFound()
		assert.Empty(t, sc.posted(teamRoom))
	})

	t.Run("a discussion ends once its room is no longer the team's alone", func(t *testing.T) {
		t.Parallel()
		sc, conv := discussing(t)
		sc.startDiscussion(conv, "")
		public := models.PublicID(models.PrefixConversation, conv.ID)
		require.Len(t, sc.posted(teamRoom), 1)

		sc.setRoom(teamRoom, "community", "off")

		sc.ActingAsOwner().PostJSON("/api/v1/conversations/"+public+"/notes",
			map[string]any{"body": "Escalated to finance"}).AssertCreated()
		sc.Drain()
		assert.Len(t, sc.posted(teamRoom), 1, "no note reaches a room that stopped qualifying")

		var status string
		require.NoError(t, sc.Operator().QueryRow(t.Context(),
			"SELECT status FROM channel_conversation_posts WHERE conversation_id = $1 AND kind = 'discussion'",
			conv.ID).Scan(&status))
		assert.Equal(t, "discarded", status)

		sc.ActingAsOwner().PatchJSON("/api/v1/conversations/"+public, map[string]any{"status": "closed"}).AssertOK()
		sc.DrainLater()
		assert.Empty(t, sc.slack.called("chat.update"), "the card is no longer updated")

		before := len(sc.messages(conv))
		sc.deliver(reply(message(teamRoom, "U0TEAMMATE", "1793000020.000100", "Anyone?"), postedTS))
		assert.Len(t, sc.messages(conv), before, "the thread is no longer read")

		sc.ActingAsOwner().GetJSON(discussionPath(conv)).AssertOK().AssertJSONMissing("data.0")
	})

	t.Run("a guest joining the room stops its card being updated", func(t *testing.T) {
		t.Parallel()
		sc, conv := discussing(t)
		sc.startDiscussion(conv, "")
		public := models.PublicID(models.PrefixConversation, conv.ID)

		sc.slack.answer("conversations.members", withGuest())
		sc.deliver(map[string]any{"type": "member_joined_channel", "channel": teamRoom, "user": "U0GUEST"})

		sc.ActingAsOwner().PatchJSON("/api/v1/conversations/"+public, map[string]any{"status": "closed"}).AssertOK()
		sc.DrainLater()
		assert.Empty(t, sc.slack.called("chat.update"))
	})

	t.Run("a reply imports at most ten files and names the rest", func(t *testing.T) {
		t.Parallel()
		sc, conv := discussing(t)
		sc.startDiscussion(conv, "")
		before := len(sc.messages(conv))

		files := make([]map[string]any, 0, 12)
		for i := range 12 {
			name := fmt.Sprintf("page-%02d.txt", i+1)
			files = append(files, map[string]any{
				"id": fmt.Sprintf("F0PAGE%02d", i+1), "name": name, "mimetype": "text/plain", "size": 13,
				"url_private_download": "https://files.slack.com/files-pri/T0ACME-F0PAGE/" + name,
			})
		}

		ev := reply(message(teamRoom, "U0TEAMMATE", "1793000020.000100", "All the pages"), postedTS)
		ev["subtype"] = "file_share"
		ev["files"] = files
		sc.deliver(ev)

		msgs := sc.messages(conv)[before:]
		require.Len(t, msgs, 1)
		assert.Equal(t, string(enums.MessageTypeNote), msgs[0].Type)
		assert.Contains(t, body(msgs[0]), "[page-11.txt, not imported: over 10 files]")
		assert.Contains(t, body(msgs[0]), "[page-12.txt, not imported: over 10 files]")
		assert.NotContains(t, body(msgs[0]), "page-10.txt")

		var stored int
		require.NoError(t, sc.Operator().QueryRow(t.Context(),
			"SELECT count(*) FROM attachments WHERE message_id = $1", msgs[0].ID).Scan(&stored))
		assert.Equal(t, 10, stored)
	})
}
