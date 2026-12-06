/*
|--------------------------------------------------------------------------
| Rooms The Team Alone Reads
|--------------------------------------------------------------------------
|
| Discussions and link previews carry what the team knows about a
| customer, so they only ever reach a room the team alone reads: an
| active internal room, shared with no other organization, with no
| Slack guest among its members. Membership is read from Slack and
| kept for a few minutes; anyone joining the room forgets it at once.
|
| A room can stop qualifying at any time: shared with another
| organization, its mode changed, archived, removed, or a guest let in.
| Every card update, note and reply checks again first. A discussion
| whose room no longer qualifies is closed for good: dimmi stops
| writing to it and stops reading from it.
|
*/

package channels

import (
	"context"
	"time"

	"github.com/dimmihq/dimmi/app/models"
)

/*
membersTTL is how long a room's guest check is kept.
*/
const membersTTL = 10 * time.Minute

/*
discussionClosed is the status of a discussion whose room stopped
being the team's alone.
*/
const discussionClosed = "discarded"

/*
teamOnly reports whether the room is the team's alone: discussable, and
with no Slack guest among its members.
*/
func (s *Slack) teamOnly(ctx context.Context, conn models.ChannelConnection, room models.ChannelRoom) (bool, error) {
	if !discussable(room) {
		return false, nil
	}

	key := membersKey(conn, room.ExternalID)
	if raw, err := s.Cache.Get(ctx, key); err == nil && len(raw) == 1 {
		return raw[0] == 0, nil
	}

	guests, err := s.hasGuests(ctx, conn, room.ExternalID)
	if err != nil {
		return false, err
	}

	mark := []byte{0}
	if guests {
		mark[0] = 1
	}

	_ = s.Cache.Set(ctx, key, mark, membersTTL)

	return !guests, nil
}

/*
hasGuests reports whether any member of the channel is a Slack guest.
*/
func (s *Slack) hasGuests(ctx context.Context, conn models.ChannelConnection, channel string) (bool, error) {
	api, err := s.api(ctx, conn)
	if err != nil {
		return false, err
	}

	members, err := api.ChannelMembers(ctx, channel)
	if err != nil {
		return false, err
	}

	for _, id := range members {
		user, err := s.profile(ctx, conn, id)
		if err != nil {
			return false, err
		}

		if user.Guest() {
			return true, nil
		}
	}

	return false, nil
}

/*
forgetMembers drops the room's guest check, so the next card or preview
reads its members again.
*/
func (s *Slack) forgetMembers(ctx context.Context, conn models.ChannelConnection, channel string) {
	_ = s.Cache.Delete(ctx, membersKey(conn, channel))
}

/*
membersKey is where a room's guest check is kept.
*/
func membersKey(conn models.ChannelConnection, channel string) string {
	return "slack:guests:" + conn.ID.String() + ":" + channel
}

/*
liveDiscussion reports whether the post may still be written to and
read from: any post that is not a discussion, and a discussion whose
room is still the team's alone. A discussion whose room stopped
qualifying is closed for good.
*/
func (s *Slack) liveDiscussion(ctx context.Context, post models.ChannelConversationPost) (bool, error) {
	if post.Kind != "discussion" {
		return true, nil
	}

	if post.Status != "active" {
		return false, nil
	}

	conn, err := s.connection(ctx, post.WorkspaceID, post.ChannelConnectionID)
	if err != nil {
		return false, ignoreMissing(err)
	}

	room, _, err := s.watchedRoom(ctx, conn, post.ExternalChannel)
	if err != nil {
		return false, err
	}

	only, err := s.teamOnly(ctx, conn, room)
	if err != nil || only {
		return only, err
	}

	return false, s.read(ctx, func(q *models.Queries) error {
		_, err := q.SetChannelConversationPostStatus(ctx, models.SetChannelConversationPostStatusParams{
			WorkspaceID: post.WorkspaceID, ID: post.ID, Status: discussionClosed, Now: s.Clock.Now(),
		})

		return err
	})
}
