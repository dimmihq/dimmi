/*
|--------------------------------------------------------------------------
| Slack Discussions
|--------------------------------------------------------------------------
|
| A teammate takes any conversation, on any channel, to the team's own
| Slack: they pick an internal channel, add a few words if they like,
| and dimmi posts a card there saying who the customer is, what they
| asked, where it stands and who holds it. The thread under the card is
| the discussion. What is said there comes back as notes, and notes
| written in dimmi go there (see the team's threads). The card follows
| the conversation: assigned, closed or reopened, it says so.
|
| Only rooms the team alone reads take a discussion: a room the team
| marked as its own, that no other organization shares and no Slack
| guest is in, so nothing about a customer reaches anyone outside the
| team. Pasting a conversation's link in such a room offers to discuss
| it right there.
|
| Once the card is posted the discussion exists. The teammate's opening
| words become their note, which reaches the thread like any other
| note, retried on its own, so a failure there never posts a second
| card.
|
*/

package channels

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/queue"
	"github.com/dimmihq/dimmi/framework/tenancy"

	"github.com/dimmihq/dimmi/app/actions/conversations"
	"github.com/dimmihq/dimmi/app/auth/authz"
	slackdriver "github.com/dimmihq/dimmi/app/drivers/channel/slack"
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/jobs"
	"github.com/dimmihq/dimmi/app/models"
)

/*
conversationLinkPattern finds a dimmi conversation's public id in a
pasted link.
*/
var conversationLinkPattern = regexp.MustCompile(`/d/inbox/[a-z0-9_-]+/(conv_[A-Za-z0-9]+)`)

/*
Discussion is one discussion of a conversation: the post that opened
its thread and the name of the room it is in.
*/
type Discussion struct {
	Post     models.ChannelConversationPost
	RoomName string
}

/*
URL is where the discussion's thread opens in Slack.
*/
func (d Discussion) URL() string {
	return threadLink(d.Post.ExternalChannel, d.Post.ExternalTs)
}

/*
threadLink is the address of a Slack message.
*/
func threadLink(channel, ts string) string {
	return "https://slack.com/archives/" + channel + "/p" + strings.ReplaceAll(ts, ".", "")
}

/*
discussable reports whether a discussion may start in the room: active,
internal and shared with no other organization.
*/
func discussable(room models.ChannelRoom) bool {
	return room.Status == string(enums.RoomStatusActive) && room.Mode == string(enums.RoomModeInternal) &&
		!room.IsSharedExternal && room.RemovedAt == nil
}

/*
DiscussionRooms returns the rooms the workspace's conversations may be
discussed in, by name.

Errors: [exceptions.ErrForbidden] without conversations:read.
*/
func (s *Slack) DiscussionRooms(ctx context.Context, m authz.Membership) ([]models.ChannelRoom, error) {
	if !m.Can("conversations:read") {
		return nil, exceptions.ErrForbidden
	}

	ctx = tenancy.With(ctx, m.Workspace.ID.String())

	var rooms []models.ChannelRoom

	err := s.read(ctx, func(q *models.Queries) error {
		var err error

		rooms, err = q.ListDiscussionRooms(ctx, models.ListDiscussionRoomsParams{
			WorkspaceID: m.Workspace.ID, Type: slackdriver.Type,
		})

		return err
	})
	if err != nil {
		return nil, err
	}

	return s.teamOnlyRooms(ctx, m.Workspace.ID, rooms), nil
}

/*
teamOnlyRooms keeps the rooms the team alone reads, leaving out any
whose members cannot be read now.
*/
func (s *Slack) teamOnlyRooms(ctx context.Context, workspaceID ids.UUID, rooms []models.ChannelRoom,
) []models.ChannelRoom {
	out := make([]models.ChannelRoom, 0, len(rooms))

	for _, room := range rooms {
		conn, err := s.connection(ctx, workspaceID, room.ChannelConnectionID)
		if err != nil {
			continue
		}

		if only, err := s.teamOnly(ctx, conn, room); err == nil && only {
			out = append(out, room)
		}
	}

	return out
}

/*
Discussions returns the conversation's discussions, oldest first.

Errors: [exceptions.ErrForbidden] without conversations:read, and
[exceptions.ErrNotFound] for a conversation the member cannot see.
*/
func (s *Slack) Discussions(ctx context.Context, m authz.Membership, conversationID ids.UUID) (
	[]Discussion, error,
) {
	if !m.Can("conversations:read") {
		return nil, exceptions.ErrForbidden
	}

	ctx = tenancy.With(ctx, m.Workspace.ID.String())

	var out []Discussion

	err := s.read(ctx, func(q *models.Queries) error {
		if _, err := conversations.Find(ctx, q, m, conversations.Ref{ID: conversationID}); err != nil {
			return err
		}

		rows, err := q.ListConversationDiscussions(ctx, models.ListConversationDiscussionsParams{
			WorkspaceID: m.Workspace.ID, ConversationID: conversationID,
		})
		for _, row := range rows {
			out = append(out, Discussion{Post: row.ChannelConversationPost, RoomName: row.RoomName})
		}

		return err
	})

	return out, notFound(err)
}

/*
StartDiscussionInput is a discussion a teammate starts from dimmi: the
conversation, the room and what they want to say, which may be empty.
*/
type StartDiscussionInput struct {
	Membership     authz.Membership
	ConversationID ids.UUID
	RoomID         ids.UUID
	Message        string
}

/*
StartDiscussion opens a discussion of the conversation in a room the
team alone reads. The teammate's words become their note, which goes
into the thread under their name like any other note. Once the card is
posted the discussion is returned, whatever becomes of the note.

Errors: [exceptions.ErrForbidden] without conversations:write, and
[exceptions.ErrNotFound] for a conversation the member cannot see or a
room no discussion may start in.
*/
func (s *Slack) StartDiscussion(ctx context.Context, in StartDiscussionInput) (Discussion, error) {
	m := in.Membership
	if !m.Can("conversations:write") {
		return Discussion{}, exceptions.ErrForbidden
	}

	ctx = tenancy.With(ctx, m.Workspace.ID.String())

	start, err := s.discussionStart(ctx, in)
	if err != nil {
		return Discussion{}, notFound(err)
	}

	conv, room := start.conv, start.room

	conn, err := s.connection(ctx, m.Workspace.ID, room.ChannelConnectionID)
	if err != nil || conn.Type != slackdriver.Type || conn.DeletedAt != nil || conn.Status == "disconnected" {
		return Discussion{}, notFound(errors.Join(err, exceptions.ErrNotFound))
	}

	if only, err := s.teamOnly(ctx, conn, room); err != nil || !only {
		return Discussion{}, notFound(errors.Join(err, exceptions.ErrNotFound))
	}

	post, err := s.openDiscussion(ctx, conn, conv, room.ExternalID)
	if err != nil {
		return Discussion{}, err
	}

	if message := strings.TrimSpace(in.Message); message != "" {
		who := teammate{memberID: m.Member.ID, name: start.memberName}
		s.quietly(ctx, "note the discussion's opening words", s.opening(ctx, who, conv, message))
	}

	return Discussion{Post: post, RoomName: room.Name}, nil
}

/*
startFacts are what starting a discussion needs: the conversation as
the member sees it, the room and the member's name.
*/
type startFacts struct {
	conv       models.Conversation
	room       models.ChannelRoom
	memberName string
}

/*
discussionStart reads what starting the discussion needs.
*/
func (s *Slack) discussionStart(ctx context.Context, in StartDiscussionInput) (startFacts, error) {
	var (
		m   = in.Membership
		out startFacts
	)

	err := s.read(ctx, func(q *models.Queries) error {
		var err error
		if out.conv, err = conversations.Find(ctx, q, m, conversations.Ref{ID: in.ConversationID}); err != nil {
			return err
		}

		if out.room, err = q.FindChannelRoom(ctx, models.FindChannelRoomParams{
			WorkspaceID: m.Workspace.ID, ID: in.RoomID,
		}); err != nil {
			return err
		}

		member, err := q.FindWorkspaceMemberWithUser(ctx, models.FindWorkspaceMemberWithUserParams{
			WorkspaceID: m.Workspace.ID, ID: m.Member.ID,
		})
		out.memberName = member.User.Name

		return err
	})

	return out, err
}

/*
opening keeps the teammate's opening words as their note; the note
reaches the discussion's thread like any other.
*/
func (s *Slack) opening(ctx context.Context, who teammate, conv models.Conversation, message string) error {
	return s.asTeammate(ctx, who, func(ctx context.Context, w *conversations.Writer) error {
		_, _, err := w.Append(ctx, conv, conversations.NewMessage{
			Type: string(enums.MessageTypeNote), Body: message, BodyFormat: new(string(enums.BodyFormatMarkdown)),
		})

		return err
	})
}

/*
offerDiscussion offers a teammate who pasted a dimmi conversation link
to discuss it in the thread.
*/
func (s *Slack) offerDiscussion(ctx context.Context, ev SlackEvent) bool {
	match := conversationLinkPattern.FindStringSubmatch(ev.Event.Text)
	if match == nil || !strings.Contains(ev.Event.Text, s.AppURL) {
		return false
	}

	if _, ok, err := s.workspaceConversation(ctx, ev.Connection.WorkspaceID, match[1]); err != nil || !ok {
		return false
	}

	api, err := s.api(ctx, ev.Connection)
	if err != nil {
		return false
	}

	offer := slackdriver.DiscussionOffer(ev.Event.ChannelID(), ev.Event.RootTS(), match[1])

	return api.EphemeralTeamCard(ctx, ev.Event.User, offer) == nil
}

/*
onDiscussionStart starts the discussion a teammate accepted, in the
room they pasted the link in.
*/
func (s *Slack) onDiscussionStart(ctx context.Context, in SlackInteraction) (bool, error) {
	publicID, verb, ok := slackdriver.ParseTeamActionID(slackdriver.DiscussionPrefix(), in.Action.ActionID)
	if !ok || verb != "start" {
		return false, nil
	}

	conv, ok, err := s.workspaceConversation(ctx, in.Connection.WorkspaceID, publicID)
	if err != nil || !ok {
		return ok, err
	}

	room, watched, err := s.watchedRoom(ctx, in.Connection, in.Interaction.ChannelID())
	if err != nil || !watched {
		return true, err
	}

	if only, err := s.teamOnly(ctx, in.Connection, room); err != nil || !only {
		return true, err
	}

	if _, allowed, err := s.teammateFor(ctx, in, conv); err != nil || !allowed {
		return true, err
	}

	_, err = s.openDiscussion(ctx, in.Connection, conv, room.ExternalID)

	return true, err
}

/*
workspaceConversation finds the conversation a link names among the
workspace's, whatever channel it is on, reporting false for none.
*/
func (s *Slack) workspaceConversation(ctx context.Context, workspaceID ids.UUID, publicID string) (
	models.Conversation, bool, error,
) {
	id, err := s.IDs.Decode(string(models.PrefixConversation), publicID)
	if err != nil {
		return models.Conversation{}, false, ignoreUnreadable(err)
	}

	conv, err := s.findConversation(ctx, workspaceID, id)
	if err != nil {
		return conv, false, ignoreMissing(err)
	}

	return conv, conv.DeletedAt == nil, nil
}

/*
notFound turns a missing row into the not found error.
*/
func notFound(err error) error {
	if errors.Is(err, database.ErrNotFound) || errors.Is(err, exceptions.ErrNotFound) {
		return exceptions.ErrNotFound
	}

	return err
}

/*
openDiscussion posts the conversation's card in the channel and
remembers the thread.
*/
func (s *Slack) openDiscussion(ctx context.Context, conn models.ChannelConnection, conv models.Conversation,
	channel string,
) (models.ChannelConversationPost, error) {
	card, err := s.discussionCard(ctx, conv)
	if err != nil {
		return models.ChannelConversationPost{}, err
	}

	api, err := s.api(ctx, conn)
	if err != nil {
		return models.ChannelConversationPost{}, err
	}

	ts, err := api.PostTeamCard(ctx, slackdriver.DiscussionCardOf(channel, card))
	if err != nil {
		return models.ChannelConversationPost{}, err
	}

	var post models.ChannelConversationPost

	err = s.read(ctx, func(q *models.Queries) error {
		var err error

		post, err = q.CreateChannelConversationPost(ctx, models.CreateChannelConversationPostParams{
			WorkspaceID: conv.WorkspaceID, ChannelConnectionID: conn.ID, ConversationID: conv.ID,
			Kind: "discussion", ExternalChannel: channel, ExternalTs: ts, Now: s.Clock.Now(),
		})

		return err
	})

	return post, err
}

/*
discussionCard reads what a discussion's card says about the
conversation.
*/
func (s *Slack) discussionCard(ctx context.Context, conv models.Conversation) (slackdriver.DiscussionCard, error) {
	triage, err := s.triageCard(ctx, conv, models.ChannelRoom{})
	if err != nil {
		return slackdriver.DiscussionCard{}, err
	}

	subject := ""
	if conv.Subject != nil {
		subject = *conv.Subject
	}

	return slackdriver.DiscussionCard{
		Customer: triage.Customer, Company: triage.Company, Subject: subject, Excerpt: triage.Excerpt,
		Status: triage.Status, Assignee: triage.Assignee, AppLink: triage.AppLink,
	}, nil
}

/*
refreshDiscussions queues an update of the conversation's discussion
cards, a moment later, so a burst of changes updates them once.
*/
func (s *Slack) refreshDiscussions(ctx context.Context, workspaceID, conversationID ids.UUID) error {
	ctx = tenancy.With(ctx, workspaceID.String())

	discussed, err := s.discussed(ctx, workspaceID, conversationID)
	if err != nil || !discussed {
		return err
	}

	return s.Queue.Push(ctx, effectOf(workspaceID, conversationID, nil, jobs.SlackEffectDiscussions),
		queue.At(s.Clock.Now().Add(effectDebounce*time.Second)), queue.Unique(queue.UniqueOpts{
			ByArgs: true, ByState: []queue.State{
				queue.StatePending, queue.StateScheduled, queue.StateAvailable, queue.StateRunning,
			},
		}))
}

/*
discussed reports whether the team discusses the conversation in Slack.
*/
func (s *Slack) discussed(ctx context.Context, workspaceID, conversationID ids.UUID) (bool, error) {
	var found bool

	err := s.read(ctx, func(q *models.Queries) error {
		var err error

		found, err = q.ConversationHasDiscussion(ctx, models.ConversationHasDiscussionParams{
			WorkspaceID: workspaceID, ConversationID: conversationID,
		})

		return err
	})

	return found, err
}

/*
syncDiscussions brings every discussion card of the conversation up to
date. A card someone deleted, or a room gone, is left alone; a room no
longer the team's alone closes its discussion instead.
*/
func (s *Slack) syncDiscussions(ctx context.Context, conv models.Conversation) error {
	var rows []models.ListConversationDiscussionsRow

	err := s.read(ctx, func(q *models.Queries) error {
		var err error

		rows, err = q.ListConversationDiscussions(ctx, models.ListConversationDiscussionsParams{
			WorkspaceID: conv.WorkspaceID, ConversationID: conv.ID,
		})

		return err
	})
	if err != nil || len(rows) == 0 {
		return err
	}

	card, err := s.discussionCard(ctx, conv)
	if err != nil {
		return err
	}

	apis := map[ids.UUID]*slackdriver.API{}

	for _, row := range rows {
		post := row.ChannelConversationPost

		live, err := s.liveDiscussion(ctx, post)
		if err != nil {
			return err
		}

		api, ok, err := s.postAPI(ctx, apis, post)
		if err != nil {
			return err
		}

		if !live || !ok {
			continue
		}

		err = api.UpdateTeamCard(ctx, post.ExternalTs, slackdriver.DiscussionCardOf(post.ExternalChannel, card))
		if err != nil && !gone(err) {
			return err
		}
	}

	return nil
}

/*
gone reports whether Slack refused a change for good because the
message or its channel is no longer there.
*/
func gone(err error) bool {
	code := slackdriver.Code(err)

	return code == slackdriver.CodeMessageNotFound || code == slackdriver.CodeChannelGone ||
		code == slackdriver.CodeNotInChannel
}
