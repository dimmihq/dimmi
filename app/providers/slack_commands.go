/*
|--------------------------------------------------------------------------
| Slack Command Wiring
|--------------------------------------------------------------------------
|
| /dimmi makes tickets, searches and sums up a channel from Slack. It
| claims the command and its ticket form on the Slack channel's router
| once the channel, the inbox and tickets are built.
|
*/

package providers

import (
	"github.com/dimmihq/dimmi/app"
	"github.com/dimmihq/dimmi/app/actions/slackcommands"
)

/*
bootSlackCommands claims /dimmi on Slack, when the install runs the
Slack channel.
*/
func bootSlackCommands(a *app.App) {
	if a.Actions.Slack == nil || a.Actions.Tickets == nil || a.Actions.Inbox == nil {
		return
	}

	commands := &slackcommands.Commands{
		Slack: a.Actions.Slack.Channel, DB: a.DB, Clock: a.Clock, IDs: a.IDs, Search: a.Actions.Inbox.Search,
		Conversations: a.Actions.Inbox.ListConversations, Tickets: a.Actions.Tickets,
		Bot: slackBot(a.Actions.Slack.Channel.Driver), AppURL: a.Application.Config.App.URL,
	}
	commands.Claim(a.Actions.Slack.Router)
}
