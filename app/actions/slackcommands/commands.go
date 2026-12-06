/*
|--------------------------------------------------------------------------
| The /dimmi Command
|--------------------------------------------------------------------------
|
| /dimmi takes a word and what follows it: ticket opens a form that
| makes a ticket, search looks through conversations and tickets, and
| status sums up the channel it was typed in. Help, nothing at all, or
| a word it does not know lists the commands.
|
| Only the person who typed it sees the answer. Anything showing the
| workspace's data needs a Slack user linked to an active teammate and
| runs as their membership, so it shows exactly what the app would show
| them; anyone else is asked to connect their account and sees nothing.
| An install without Slack channels links nobody, so it is told to turn
| them on. Search and status are acknowledged at once and answered
| through the command's response address.
|
*/

package slackcommands

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/fault"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/tenancy"

	"github.com/dimmihq/dimmi/app/actions/channels"
	"github.com/dimmihq/dimmi/app/actions/conversations"
	"github.com/dimmihq/dimmi/app/actions/slackteam"
	"github.com/dimmihq/dimmi/app/actions/tickets"
	slackdriver "github.com/dimmihq/dimmi/app/drivers/channel/slack"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/models"
)

/*
DocsURL is where the command is explained.
*/
const DocsURL = "https://trydimmi.com/docs/channels/slack/#slash-commands"

/*
The words /dimmi takes.
*/
const (
	VerbTicket = "ticket"
	VerbSearch = "search"
	VerbStatus = "status"
	VerbHelp   = "help"
)

/*
listLimit is the most conversations or tickets one answer lists.
*/
const listLimit = 5

/*
contactsRead is the permission that shows a channel's company and its
people.
*/
const contactsRead = "contacts:read"

/*
lookupDeadline bounds the lookups made before the ticket form opens,
so it opens while Slack still holds the trigger.
*/
const lookupDeadline = 2 * time.Second

/*
Commands answers /dimmi. Slack answers slow commands later, Bot opens
Slack with a connection's bot token and AppURL is the install's address,
for links back.
*/
type Commands struct {
	Slack         *channels.Slack
	DB            *database.DB
	Clock         clock.Clock
	IDs           *ids.Registry
	Search        *conversations.Search
	Conversations *conversations.ListConversations
	Tickets       *tickets.Tickets
	Bot           func(ctx context.Context, conn models.ChannelConnection) (*slackdriver.API, error)
	AppURL        string
}

/*
Claim claims /dimmi and the ticket form it opens.
*/
func (c *Commands) Claim(r *channels.Router) {
	r.OnCommand(slackdriver.CommandName, c.onCommand)
	r.OnView(slackdriver.TicketFormID, c.onTicketForm)
}

/*
onCommand answers /dimmi by its first word. Search and status are
acknowledged at once and answered later, through the command's
response address.
*/
func (c *Commands) onCommand(ctx context.Context, sc channels.SlackCommand) (slackdriver.Reply, bool, error) {
	verb, rest := sc.Command.Verb()

	switch verb {
	case "", VerbHelp:
		return slackdriver.Reply{Text: help()}, true, nil
	case VerbTicket, VerbSearch, VerbStatus:
	default:
		unknown := "dimmi doesn't know `" + slackdriver.Literal(verb) + "`.\n\n"

		return slackdriver.Reply{Text: unknown + help()}, true, nil
	}

	if !sc.Connected() {
		return slackdriver.Reply{Text: c.channelsOff()}, true, nil
	}

	if verb == VerbTicket {
		reply, err := c.ticket(ctx, sc, rest)

		return reply, true, err
	}

	c.Slack.RespondLater(ctx, sc.Command, func(ctx context.Context) (slackdriver.Reply, error) {
		return c.later(ctx, sc, verb, rest)
	})

	return slackdriver.Reply{}, true, nil
}

/*
ticket opens the ticket form for a linked teammate.
*/
func (c *Commands) ticket(ctx context.Context, sc channels.SlackCommand, title string) (slackdriver.Reply, error) {
	who, linked, err := c.teammate(ctx, sc.Connection, sc.Command.TeamID, sc.Command.UserID)
	if err != nil || !linked {
		return slackdriver.Reply{Text: slackteam.ConnectText(c.AppURL, "use /dimmi")}, err
	}

	return c.openTicketForm(ctx, sc, who, title)
}

/*
later answers search or status for a linked teammate.
*/
func (c *Commands) later(
	ctx context.Context, sc channels.SlackCommand, verb, rest string,
) (slackdriver.Reply, error) {
	who, linked, err := c.teammate(ctx, sc.Connection, sc.Command.TeamID, sc.Command.UserID)
	if err != nil || !linked {
		return slackdriver.Reply{Text: slackteam.ConnectText(c.AppURL, "use /dimmi")}, err
	}

	if verb == VerbSearch {
		return c.search(ctx, who, rest)
	}

	return c.status(ctx, sc, who)
}

/*
channelsOff tells someone on a Slack install without channels that
/dimmi needs them, with a link to turn them on.
*/
func (c *Commands) channelsOff() string {
	settings := strings.TrimRight(c.AppURL, "/") + "/d/settings/integrations/slack"

	return "/dimmi needs Slack channels turned on in dimmi. " +
		slackdriver.LinkText(settings, "Turn them on in Slack settings") + "."
}

/*
help lists the commands.
*/
func help() string {
	return strings.Join([]string{
		"*Use dimmi from Slack*",
		"• `/dimmi ticket <title>` opens a form to make a ticket, for this channel's customer when it has one.",
		"• `/dimmi search <words>` finds conversations and tickets.",
		"• `/dimmi status` sums up this channel: its customer, open conversations and tickets.",
		"• `/dimmi help` shows this list.",
		"Only you see these answers. " + slackdriver.LinkText(DocsURL, "Read more"),
	}, "\n")
}

/*
teammate returns the active teammate the Slack user is linked to on the
connection, reporting false for anyone else. An installation without a
channel connection links nobody.
*/
func (c *Commands) teammate(
	ctx context.Context, conn models.ChannelConnection, team, user string,
) (slackteam.Teammate, bool, error) {
	if conn.ID == ids.Nil() || user == "" {
		return slackteam.Teammate{}, false, nil
	}

	ctx = tenancy.With(ctx, conn.WorkspaceID.String())

	return slackteam.Linked(ctx, c.DB, conn, slackteam.User{TeamID: slackteam.TeamOf(conn, team), UserID: user})
}

/*
refusal turns an error the teammate can act on into a sentence for
them, reporting false for any other error.
*/
func refusal(err error) (string, bool) {
	if errors.Is(err, exceptions.ErrForbidden) {
		return "Your role in dimmi doesn't allow that.", true
	}

	if f, ok := errors.AsType[*fault.Error](err); ok && f.Kind() == fault.Invalid {
		return f.Message(), true
	}

	return "", false
}

/*
conversationLink is a conversation's address in the inbox.
*/
func (c *Commands) conversationLink(id ids.UUID) string {
	return strings.TrimRight(c.AppURL, "/") + "/d/inbox/all/" + models.PublicID(models.PrefixConversation, id)
}

/*
ticketLink is a ticket's address in the inbox.
*/
func (c *Commands) ticketLink(id ids.UUID) string {
	return strings.TrimRight(c.AppURL, "/") + "/d/inbox/tickets/" + models.PublicID(models.PrefixTicket, id)
}
