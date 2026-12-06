/*
|--------------------------------------------------------------------------
| The Team's Slack Threads
|--------------------------------------------------------------------------
|
| A triage card and a discussion each open a thread that belongs to the
| team. What a linked teammate writes there becomes a note on the
| conversation, never seen by the customer, with the files they share; a
| message starting with >> is the one way out, posted to the customer as
| that teammate. In a discussion, a colleague of the team's Slack who
| never linked an account is heard too: their message becomes a note
| under their Slack name. Someone who writes a note under a triage card
| is reminded of >> once a week. Notes written in dimmi come back into
| every such thread, and a note that came from Slack never goes back to
| it.
|
| Nothing a customer room's rules say applies inside these threads, and
| nothing else in an internal room is ever stored.
|
*/

package channels

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/actions/conversations"
	slackdriver "github.com/dimmihq/dimmi/app/drivers/channel/slack"
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/models"
)

/*
The prefix that sends a thread message to the customer, and how often a
teammate is reminded of it.
*/
const (
	customerPrefix = ">>"
	tipEvery       = 7 * 24 * time.Hour
)

/*
echoMemory is how long a note remembers the threads it reached, so a
retry posts it only where it has not been.
*/
const echoMemory = 7 * 24 * time.Hour

/*
teamMessage reads a message in the team's own places: a thread under a
triage card or a discussion, wherever it is, and anything in an
active internal room. Done reports that the message belonged there,
handled or not, so no customer rule reads it.
*/
func (s *Slack) teamMessage(ctx context.Context, ev SlackEvent, room models.ChannelRoom) (
	handled, done bool, err error,
) {
	if ev.Event.InThread() {
		post, found, err := s.postAt(ctx, ev.Connection, ev.Event.ChannelID(), ev.Event.ThreadTS)
		if err == nil && found {
			handled, err = s.teamThreadReply(ctx, ev, post)
		}

		if err != nil || found {
			return handled, true, err
		}
	}

	if room.Status != string(enums.RoomStatusActive) || room.Mode != string(enums.RoomModeInternal) {
		return false, false, nil
	}

	return s.offerDiscussion(ctx, ev), true, nil
}

/*
postAt returns the team's post at the message, reporting false when it
is no post of the team.
*/
func (s *Slack) postAt(ctx context.Context, conn models.ChannelConnection, channel, ts string) (
	models.ChannelConversationPost, bool, error,
) {
	var post models.ChannelConversationPost

	err := s.read(ctx, func(q *models.Queries) error {
		var err error

		post, err = q.FindChannelConversationPost(ctx, models.FindChannelConversationPostParams{
			WorkspaceID: conn.WorkspaceID, ChannelConnectionID: conn.ID, ExternalChannel: channel, ExternalTs: ts,
		})

		return err
	})
	if errors.Is(err, database.ErrNotFound) {
		return post, false, nil
	}

	if err != nil {
		return post, false, fmt.Errorf("find team post: %w", err)
	}

	return post, post.Kind != "draft", nil
}

/*
teamThreadReply records a message in the team's thread: a note, or
with >> a teammate's reply to the customer.
*/
func (s *Slack) teamThreadReply(ctx context.Context, ev SlackEvent, post models.ChannelConversationPost) (
	bool, error,
) {
	if live, err := s.liveDiscussion(ctx, post); err != nil || !live {
		return false, err
	}

	a, err := s.classify(ctx, ev.Connection, nil, ev.Event.User)
	if err != nil || a.kind == authorIgnored {
		return false, err
	}

	text := slackdriver.ToMarkdown(ev.Event.Text, ev.Event.Blocks, s.names(ctx, ev.Connection))
	rest, toCustomer := strings.CutPrefix(strings.TrimSpace(text), customerPrefix)

	if a.memberID == nil && (toCustomer || post.Kind != "discussion" || !colleague(ev.Connection, a)) {
		s.promptLink(ctx, ev.Connection, ev.Event, a)

		return false, nil
	}

	conv, err := s.findConversation(ctx, ev.Connection.WorkspaceID, post.ConversationID)
	if err != nil {
		return false, ignoreMissing(err)
	}

	if a.memberID != nil && toCustomer {
		who := teammate{memberID: *a.memberID, name: a.memberName, userID: ev.Event.User}
		reply := teamReply{conv: conv, body: strings.TrimSpace(rest), meta: fromSlack(ev.Event, "")}

		return true, s.replyAs(ctx, who, reply)
	}

	if post.Kind == "triage" {
		s.tip(ctx, ev, a)
	}

	return true, s.threadNote(ctx, ev, threadNote{conv: conv, author: a, text: text})
}

/*
threadNote is a message in the team's thread on its way to the
conversation as a note: who wrote it and what.
*/
type threadNote struct {
	conv   models.Conversation
	author author
	text   string
}

/*
colleague reports whether the Slack user belongs to the team's own
Slack, not a guest or someone from another organization.
*/
func colleague(conn models.ChannelConnection, a author) bool {
	return a.user.TeamID != "" && a.user.TeamID == FactsOf(conn).TeamID && !a.user.Guest()
}

/*
threadNote records the message as a note with its files: as the
linked teammate, else under the colleague's Slack name.
*/
func (s *Slack) threadNote(ctx context.Context, ev SlackEvent, n threadNote) error {
	conv, a, text := n.conv, n.author, n.text

	shared, skipped, err := s.files(ctx, ev.Connection, ev.Event.Files)
	if err != nil {
		return err
	}

	if len(skipped) > 0 {
		text = strings.TrimSpace(text + "\n\n" + strings.Join(skipped, "\n"))
	}

	var stored conversations.StoredFiles
	if len(shared) > 0 && s.Files != nil {
		if stored, err = s.Files.StoreFiles(ctx, conv.WorkspaceID, shared); err != nil {
			return err
		}
	}

	return s.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		w := &conversations.Writer{Q: models.New(tx), Tx: tx, Events: s.Events, Now: s.Clock.Now()}
		name := ""

		if a.memberID != nil {
			w = w.AsMember(*a.memberID, a.memberName)
		} else {
			w = w.As(conversations.Actor{Type: string(enums.AuthorTypeIntegration), Name: a.user.Name})
			name = a.user.Name
		}

		note, _, err := w.Append(ctx, conv, conversations.NewMessage{
			Type: string(enums.MessageTypeNote), Body: text, BodyFormat: new(string(enums.BodyFormatMarkdown)),
			Metadata: fromSlack(ev.Event, name),
		})
		if err != nil || len(shared) == 0 || s.Files == nil {
			return err
		}

		return s.Files.AttachFiles(ctx, w, note, stored)
	})
}

/*
fromSlack marks what came from a Slack message, so it never echoes
back into Slack, with the name of the Slack user who wrote it when no
teammate is linked to them.
*/
func fromSlack(ev slackdriver.Event, authorName string) json.RawMessage {
	return slackMeta(ev.ChannelID(), ev.TS, authorName)
}

/*
slackMeta is the metadata of a message written in Slack, at the
channel and timestamp.
*/
func slackMeta(channel, ts, authorName string) json.RawMessage {
	meta := map[string]any{"slack": map[string]string{"channel": channel, "ts": ts}}
	if authorName != "" {
		meta["author_name"] = authorName
	}

	raw, _ := json.Marshal(meta)

	return raw
}

/*
tip reminds the teammate, once a week, how to reach the customer.
*/
func (s *Slack) tip(ctx context.Context, ev SlackEvent, a author) {
	first, err := s.Cache.Add(ctx, "slack:triage-tip:"+ev.Connection.ID.String()+":"+a.identity, []byte{1}, tipEvery)
	if err != nil || !first {
		return
	}

	api, err := s.api(ctx, ev.Connection)
	if err != nil {
		return
	}

	_ = api.Ephemeral(ctx, slackdriver.Notice{
		Channel: ev.Event.ChannelID(), User: ev.Event.User, ThreadTS: ev.Event.ThreadTS,
		Text: "Saved as a note only the team sees. Start with >> to reply to the customer.",
	})
}

/*
echoNote posts a note written in dimmi into the team's threads of its
conversation, under its writer's name, each through the connection its
thread is on.
*/
func (s *Slack) echoNote(ctx context.Context, conv models.Conversation, messageID *ids.UUID) error {
	if messageID == nil {
		return nil
	}

	echo, err := s.noteEcho(ctx, conv, *messageID)
	if err != nil || len(echo.posts) == 0 {
		return err
	}

	apis := map[ids.UUID]*slackdriver.API{}

	for _, post := range echo.posts {
		if err := s.echoTo(ctx, apis, echo, post); err != nil {
			return err
		}
	}

	return nil
}

/*
echoTo posts the note in one thread, once: a thread it already reached
is skipped on a retry, as is a thread on a connection that ended or a
discussion whose room is no longer the team's alone.
*/
func (s *Slack) echoTo(ctx context.Context, apis map[ids.UUID]*slackdriver.API, echo echoed,
	post models.ChannelConversationPost,
) error {
	key := "slack:echoed:" + echo.note.ID.String() + ":" + post.ID.String()
	if _, err := s.Cache.Get(ctx, key); err == nil {
		return nil
	}

	live, err := s.liveDiscussion(ctx, post)
	if err != nil || !live {
		return err
	}

	api, ok, err := s.postAPI(ctx, apis, post)
	if err != nil || !ok {
		return err
	}

	_, err = api.PostText(ctx, slackdriver.TeamText{
		Channel: post.ExternalChannel, ThreadTS: post.ExternalTs, Markdown: body(echo.note),
		Name: echo.author + " (note)",
	})
	if err != nil {
		return err
	}

	_ = s.Cache.Set(ctx, key, []byte{1}, echoMemory)

	return nil
}

/*
postAPI returns the Web API of the connection the post is on, once per
connection, reporting false for a connection that ended.
*/
func (s *Slack) postAPI(ctx context.Context, apis map[ids.UUID]*slackdriver.API,
	post models.ChannelConversationPost,
) (*slackdriver.API, bool, error) {
	if api, ok := apis[post.ChannelConnectionID]; ok {
		return api, api != nil, nil
	}

	conn, err := s.connection(ctx, post.WorkspaceID, post.ChannelConnectionID)
	if err != nil {
		return nil, false, ignoreMissing(err)
	}

	if conn.Type != slackdriver.Type || conn.Status == "disconnected" || conn.DeletedAt != nil {
		apis[post.ChannelConnectionID] = nil

		return nil, false, nil
	}

	api, err := s.api(ctx, conn)
	if err != nil {
		return nil, false, err
	}

	apis[post.ChannelConnectionID] = api

	return api, true, nil
}

/*
echoed is a note on its way into Slack: the note, its writer's name and
the threads it goes to.
*/
type echoed struct {
	note   models.Message
	author string
	posts  []models.ChannelConversationPost
}

/*
noteEcho returns the note and the threads it goes to, none for a note
that came from Slack.
*/
func (s *Slack) noteEcho(ctx context.Context, conv models.Conversation, messageID ids.UUID) (echoed, error) {
	var out echoed

	err := s.read(ctx, func(q *models.Queries) error {
		var err error

		out.note, err = q.FindWorkspaceMessage(ctx, models.FindWorkspaceMessageParams{
			WorkspaceID: conv.WorkspaceID, ID: messageID,
		})
		if err != nil || out.note.Type != string(enums.MessageTypeNote) || cameFromSlack(out.note) {
			return err
		}

		out.author = "A teammate"
		if out.note.AuthorID != nil {
			if member, err := q.FindWorkspaceMemberWithUser(ctx, models.FindWorkspaceMemberWithUserParams{
				WorkspaceID: conv.WorkspaceID, ID: *out.note.AuthorID,
			}); err == nil {
				out.author = member.User.Name
			}
		}

		out.posts, err = q.ListConversationThreadPosts(ctx, models.ListConversationThreadPostsParams{
			WorkspaceID: conv.WorkspaceID, ConversationID: conv.ID,
		})

		return err
	})

	return out, ignoreMissing(err)
}

/*
cameFromSlack reports whether the message was written in Slack.
*/
func cameFromSlack(m models.Message) bool {
	var meta struct {
		Slack json.RawMessage `json:"slack"`
	}

	return json.Unmarshal(m.Metadata, &meta) == nil && len(meta.Slack) > 0
}

/*
body returns a message's text.
*/
func body(m models.Message) string {
	if m.Body == nil {
		return ""
	}

	return *m.Body
}
