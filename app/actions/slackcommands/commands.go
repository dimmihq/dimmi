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
|
*/

package slackcommands

import (
	"context"
	"errors"
	"strings"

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
Commands answers /dimmi. Bot opens Slack with a connection's bot token
and AppURL is the install's address, for links back.
*/
type Commands struct {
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
onCommand answers /dimmi by its first word.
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

	who, linked, err := c.teammate(ctx, sc.Connection, sc.Command.TeamID, sc.Command.UserID)
	if err != nil {
		return slackdriver.Reply{}, true, err
	}

	if !linked {
		return slackdriver.Reply{Text: slackteam.ConnectText(c.AppURL, "use /dimmi")}, true, nil
	}

	var reply slackdriver.Reply

	switch verb {
	case VerbTicket:
		reply, err = c.openTicketForm(ctx, sc, who, rest)
	case VerbSearch:
		reply, err = c.search(ctx, who, rest)
	default:
		reply, err = c.status(ctx, sc, who)
	}

	return reply, true, err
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
