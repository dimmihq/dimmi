/*
|--------------------------------------------------------------------------
| Slack Room Routes
|--------------------------------------------------------------------------
|
| The Slack channels a connection watches and how each is watched. Both
| are settings: reading takes settings:read, changing a room takes
| settings:write, and the action checks channels:manage. In the inbox,
| the internal rooms a conversation may be discussed in and its
| discussions are read with conversations:read, and a discussion starts
| with conversations:write; these are the dashboard's own, kept out of
| the public API.
|
*/

package routes

import (
	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/routing"

	"github.com/dimmihq/dimmi/app"
	v1 "github.com/dimmihq/dimmi/app/http/controllers/api/v1"
)

/*
slackRoomRoutes declares the routes of a Slack connection's rooms.
*/
func slackRoomRoutes(workspace *routing.Router, a *app.App) {
	c := &v1.SlackRoomController{Slack: a.Actions.Slack.Channel, IDs: a.IDs}

	routing.Get(workspace, "/channels/{channel}/rooms", "channels.rooms.index", c.Index).Ability("settings:read")
	routing.Patch(workspace, "/channels/{channel}/rooms/{room}", "channels.rooms.update", c.Update).
		Ability("settings:write")

	d := &v1.SlackDiscussionController{Slack: a.Actions.Slack.Channel, IDs: a.IDs}

	routing.Get(workspace, "/channels/slack/discussion-rooms", "channels.slack.discussion-rooms.index", d.Rooms).
		Internal().Ability("conversations:read")
	routing.Get(workspace, "/conversations/{conversation}/slack-discussions", "conversations.slack-discussions.index",
		d.Index).Internal().Ability("conversations:read")
	routing.Post(workspace, "/conversations/{conversation}/slack-discussions",
		"conversations.slack-discussions.store", d.Store).Internal().Ability("conversations:write").
		Status(fhttp.StatusCreated)
}
