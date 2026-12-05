package channels_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	slackdriver "github.com/dimmihq/dimmi/app/drivers/channel/slack"
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/models"
	"github.com/dimmihq/dimmi/database/factories"
)

/*
The internal room discussions happen in: the community room, marked as
the team's own.
*/
const teamRoom = communityRoom

/*
discussing is a test with an internal room and a conversation a
customer opened by email, through the API channel, not on Slack.
*/
func discussing(t *testing.T) (*slackCase, models.Conversation) {
	t.Helper()

	sc := connectedCase(t)
	sc.setRoom(teamRoom, "internal", "off")

	inbox, err := factories.DefaultInbox(t.Context(), sc.App, sc.Workspace.Workspace)
	require.NoError(t, err)

	res := sc.ActingAsOwner().PostJSON("/api/v1/conversations", map[string]any{
		"inbox_id": models.PublicID(models.PrefixInbox, inbox.Inbox.ID), "author": "contact",
		"subject": "Invoice is wrong", "body": "We were charged twice in March.",
		"contact": map[string]any{"email": "ann@example.com", "name": "Ann"},
	}).AssertCreated()

	id, err := sc.App.IDs.Decode(string(models.PrefixConversation), res.String("data.id"))
	require.NoError(t, err)
	sc.Drain()
	conv := sc.refreshed(models.Conversation{WorkspaceID: sc.Workspace.Workspace.ID, ID: id})

	return sc, conv
}

/*
discussionPath is the address of the conversation's discussions.
*/
func discussionPath(conv models.Conversation) string {
	return "/api/v1/conversations/" + models.PublicID(models.PrefixConversation, conv.ID) + "/slack-discussions"
}

/*
startDiscussion starts a discussion of the conversation in the team's
room from dimmi, with the message, and runs what it queued.
*/
func (sc *slackCase) startDiscussion(conv models.Conversation, message string) {
	sc.T.Helper()

	room := models.PublicID(models.PrefixChannelRoom, sc.room(teamRoom).ID)
	sc.ActingAsOwner().PostJSON(discussionPath(conv), map[string]any{"room_id": room, "message": message}).
		AssertCreated()
	sc.Drain()
}

/*
metadataOf reads a message's metadata.
*/
func metadataOf(t *testing.T, m models.Message) map[string]any {
	t.Helper()

	var out map[string]any
	require.NoError(t, json.Unmarshal(m.Metadata, &out))

	return out
}

func TestSlackDiscussions(t *testing.T) {
	t.Parallel()

	t.Run("only internal rooms no other organization shares take a discussion", func(t *testing.T) {
		t.Parallel()
		sc, conv := discussing(t)

		res := sc.ActingAsOwner().GetJSON("/api/v1/channels/slack/discussion-rooms").AssertOK()
		res.AssertJSONPath("data.0.external_id", teamRoom).AssertJSONMissing("data.1")

		shared := models.PublicID(models.PrefixChannelRoom, sc.room(supportRoom).ID)
		sc.ActingAsOwner().PostJSON(discussionPath(conv), map[string]any{"room_id": shared}).AssertNotFound()

		sc.setRoom(supportRoom, "internal", "off")
		sc.ActingAsOwner().PostJSON(discussionPath(conv), map[string]any{"room_id": shared}).AssertNotFound()
		assert.Empty(t, sc.posted(supportRoom))
	})

	t.Run("starting one posts the card and the teammate's words in the thread", func(t *testing.T) {
		t.Parallel()
		sc, conv := discussing(t)

		sc.startDiscussion(conv, "Can billing check this invoice?")

		posts := sc.posted(teamRoom)
		require.Len(t, posts, 2)
		assert.Contains(t, posts[0].Form.Get("blocks"), "Ann")
		assert.Contains(t, posts[0].Form.Get("blocks"), "Invoice is wrong")
		assert.Contains(t, posts[0].Form.Get("blocks"), "Open in dimmi")
		assert.Equal(t, postedTS, posts[1].Form.Get("thread_ts"))
		assert.Contains(t, posts[1].Form.Get("markdown_text"), "Can billing check this invoice?")

		msgs := sc.messages(conv)
		last := msgs[len(msgs)-1]
		assert.Equal(t, string(enums.MessageTypeNote), last.Type)
		assert.Equal(t, "Can billing check this invoice?", body(last))
		assert.Len(t, posts, 2, "the opening note never echoes back")

		list := sc.ActingAsOwner().GetJSON(discussionPath(conv)).AssertOK()
		list.AssertJSONPath("data.0.channel_name", "#community")
		list.AssertJSONPath("data.0.url", "https://slack.com/archives/"+teamRoom+"/p1730000500000200")
	})

	t.Run("replies in the thread become notes, with files, from teammates and colleagues", func(t *testing.T) {
		t.Parallel()
		sc, conv := discussing(t)
		sc.startDiscussion(conv, "")
		before := len(sc.messages(conv))

		sc.deliver(reply(message(teamRoom, "U0TEAMMATE", "1793000020.000100", "Refund is on its way"), postedTS))

		colleague := reply(message(teamRoom, "U0COLLEAGUE", "1793000030.000100", "Here is the ledger"), postedTS)
		colleague["subtype"] = "file_share"
		colleague["files"] = []map[string]any{{
			"id": "F0LEDGER", "name": "ledger.csv", "mimetype": "text/csv", "size": 13,
			"url_private_download": "https://files.slack.com/files-pri/T0ACME-F0LEDGER/ledger.csv",
		}}
		sc.deliver(colleague)

		sc.deliver(reply(message(teamRoom, "U0OTHER", "1793000040.000100", "Not one of us"), postedTS))

		msgs := sc.messages(conv)[before:]
		require.Len(t, msgs, 2)
		assert.Equal(t, string(enums.MessageTypeNote), msgs[0].Type)
		assert.Equal(t, string(enums.AuthorTypeMember), msgs[0].AuthorType)
		assert.Equal(t, "Refund is on its way", body(msgs[0]))

		assert.Equal(t, string(enums.MessageTypeNote), msgs[1].Type)
		assert.Equal(t, string(enums.AuthorTypeIntegration), msgs[1].AuthorType)
		assert.Contains(t, metadataOf(t, msgs[1])["author_name"], "Pat")

		var files int
		require.NoError(t, sc.Operator().QueryRow(t.Context(),
			"SELECT count(*) FROM attachments WHERE message_id = $1", msgs[1].ID).Scan(&files))
		assert.Equal(t, 1, files)
		assert.Len(t, sc.posted(teamRoom), 1, "notes from Slack never echo back")
	})

	t.Run("notes written in dimmi reach the thread, and the card follows the conversation", func(t *testing.T) {
		t.Parallel()
		sc, conv := discussing(t)
		sc.startDiscussion(conv, "")
		public := models.PublicID(models.PrefixConversation, conv.ID)

		sc.ActingAsOwner().PostJSON("/api/v1/conversations/"+public+"/notes",
			map[string]any{"body": "Escalated to finance"}).AssertCreated()
		sc.Drain()

		posts := sc.posted(teamRoom)
		require.Len(t, posts, 2)
		assert.Equal(t, postedTS, posts[1].Form.Get("thread_ts"))
		assert.Contains(t, posts[1].Form.Get("markdown_text"), "Escalated to finance")

		sc.ActingAsOwner().PatchJSON("/api/v1/conversations/"+public, map[string]any{"status": "closed"}).AssertOK()
		sc.DrainLater()

		updates := sc.slack.called("chat.update")
		require.NotEmpty(t, updates)
		last := updates[len(updates)-1]
		assert.Equal(t, teamRoom, last.Form.Get("channel"))
		assert.Equal(t, postedTS, last.Form.Get("ts"))
		assert.Contains(t, last.Form.Get("blocks"), "Status: closed")
	})

	t.Run("a pasted link of any conversation offers a discussion in an internal room", func(t *testing.T) {
		t.Parallel()
		sc, conv := discussing(t)
		public := models.PublicID(models.PrefixConversation, conv.ID)
		link := sc.App.Application.Config.App.URL + "/d/inbox/all/" + public

		sc.deliver(message(teamRoom, "U0TEAMMATE", secondTS, "Thoughts on "+link+"?"))
		require.NotEmpty(t, sc.slack.called("chat.postEphemeral"))

		press := teamPress(slackdriver.TeamActionID(slackdriver.DiscussionPrefix(), public, "start"), "U0TEAMMATE", "")
		press["channel"] = map[string]any{"id": teamRoom}
		sc.interact(press)

		require.Len(t, sc.posted(teamRoom), 1)
		sc.ActingAsOwner().GetJSON(discussionPath(conv)).AssertOK().AssertJSONPath("data.0.external_channel", teamRoom)
	})
}
