/*
|--------------------------------------------------------------------------
| Slack Discussion Controller
|--------------------------------------------------------------------------
|
| GET /channels/slack/discussion-rooms lists the internal Slack channels
| a discussion may start in. GET /conversations/{conversation}/slack-
| discussions lists a conversation's discussions, and POST starts one.
| An id of another workspace's conversation or room is simply not found.
|
*/

package v1

import (
	"context"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/http/pagination"
	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/actions/channels"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/http/requests"
	"github.com/dimmihq/dimmi/app/http/resources"
	"github.com/dimmihq/dimmi/app/models"
)

/*
SlackDiscussionController serves the discussions of conversations in
Slack.
*/
type SlackDiscussionController struct {
	Slack *channels.Slack
	IDs   *ids.Registry
}

/*
SlackDiscussionRoomsOutput is the rooms a discussion may start in.
*/
type SlackDiscussionRoomsOutput struct {
	Body fhttp.Collection[resources.SlackDiscussionRoom]
}

/*
SlackDiscussionsOutput is a conversation's discussions.
*/
type SlackDiscussionsOutput struct {
	Body fhttp.Collection[resources.SlackDiscussion]
}

/*
SlackDiscussionOutput is one discussion.
*/
type SlackDiscussionOutput struct {
	Body fhttp.Resource[resources.SlackDiscussion]
}

/*
Rooms lists the rooms a discussion may start in.
*/
func (c *SlackDiscussionController) Rooms(ctx context.Context, _ *struct{}) (*SlackDiscussionRoomsOutput, error) {
	rooms, err := c.Slack.DiscussionRooms(ctx, membership(ctx))
	if err != nil {
		return nil, err
	}

	items := resources.NewSlackDiscussionRooms(rooms)

	return &SlackDiscussionRoomsOutput{Body: fhttp.NewCollection(pagination.Page[resources.SlackDiscussionRoom]{
		Items: items, Limit: len(items),
	})}, nil
}

/*
Index lists the conversation's discussions.
*/
func (c *SlackDiscussionController) Index(ctx context.Context, in *requests.SlackDiscussionsRequest) (
	*SlackDiscussionsOutput, error,
) {
	id, err := c.IDs.Decode(string(models.PrefixConversation), in.Conversation)
	if err != nil {
		return nil, exceptions.ErrNotFound
	}

	list, err := c.Slack.Discussions(ctx, membership(ctx), id)
	if err != nil {
		return nil, err
	}

	items := resources.NewSlackDiscussions(list)

	return &SlackDiscussionsOutput{Body: fhttp.NewCollection(pagination.Page[resources.SlackDiscussion]{
		Items: items, Limit: len(items),
	})}, nil
}

/*
Store starts a discussion of the conversation.
*/
func (c *SlackDiscussionController) Store(ctx context.Context, in *requests.StartSlackDiscussionRequest) (
	*SlackDiscussionOutput, error,
) {
	id, err := c.IDs.Decode(string(models.PrefixConversation), in.Conversation)
	if err != nil {
		return nil, exceptions.ErrNotFound
	}

	room, err := c.IDs.Decode(string(models.PrefixChannelRoom), in.Body.RoomID)
	if err != nil {
		return nil, exceptions.ErrNotFound
	}

	message := ""
	if in.Body.Message != nil {
		message = *in.Body.Message
	}

	started, err := c.Slack.StartDiscussion(ctx, channels.StartDiscussionInput{
		Membership: membership(ctx), ConversationID: id, RoomID: room, Message: message,
	})
	if err != nil {
		return nil, err
	}

	return &SlackDiscussionOutput{Body: fhttp.NewResource(resources.NewSlackDiscussion(started))}, nil
}
