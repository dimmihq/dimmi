/*
|--------------------------------------------------------------------------
| Slack Discussion Resources
|--------------------------------------------------------------------------
|
| A discussion of a conversation in the team's Slack, as the inbox shows
| it: the room, the address of its thread and when it started. And the
| rooms a discussion may start in.
|
*/

package resources

import (
	"time"

	"github.com/dimmihq/dimmi/app/actions/channels"
	"github.com/dimmihq/dimmi/app/models"
)

/*
SlackDiscussion is one discussion. ExternalChannel is Slack's id of the
channel it is in.
*/
type SlackDiscussion struct {
	Object          string    `json:"object"`
	ChannelName     string    `json:"channel_name"`
	ExternalChannel string    `json:"external_channel"`
	URL             string    `json:"url"`
	StartedAt       time.Time `json:"started_at"`
}

/*
NewSlackDiscussion shapes a discussion for the API.
*/
func NewSlackDiscussion(d channels.Discussion) SlackDiscussion {
	return SlackDiscussion{
		Object: "slack_discussion", ChannelName: d.RoomName, ExternalChannel: d.Post.ExternalChannel, URL: d.URL(),
		StartedAt: d.Post.CreatedAt,
	}
}

/*
NewSlackDiscussions shapes a list of discussions.
*/
func NewSlackDiscussions(list []channels.Discussion) []SlackDiscussion {
	out := make([]SlackDiscussion, 0, len(list))
	for _, d := range list {
		out = append(out, NewSlackDiscussion(d))
	}

	return out
}

/*
SlackDiscussionRoom is a room a discussion may start in.
*/
type SlackDiscussionRoom struct {
	ID         string `json:"id"`
	Object     string `json:"object"`
	ChannelID  string `json:"channel_id"`
	ExternalID string `json:"external_id"`
	Name       string `json:"name"`
}

/*
NewSlackDiscussionRooms shapes the rooms for the API.
*/
func NewSlackDiscussionRooms(rooms []models.ChannelRoom) []SlackDiscussionRoom {
	out := make([]SlackDiscussionRoom, 0, len(rooms))
	for _, room := range rooms {
		out = append(out, SlackDiscussionRoom{
			ID: models.PublicID(models.PrefixChannelRoom, room.ID), Object: "slack_discussion_room",
			ChannelID:  models.PublicID(models.PrefixChannelConnection, room.ChannelConnectionID),
			ExternalID: room.ExternalID, Name: room.Name,
		})
	}

	return out
}
