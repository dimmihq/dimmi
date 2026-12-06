/*
|--------------------------------------------------------------------------
| /dimmi status
|--------------------------------------------------------------------------
|
| Status sums up the channel the command was typed in: whether dimmi
| watches it and how, the company it is linked to, the open
| conversations its threads started and, for a linked company, its
| open tickets, each with who holds it. Lists run as the teammate, so
| a conversation they may not see is not counted either, and the
| company is named only to a teammate who may read contacts.
|
*/

package slackcommands

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/actions/channels"
	"github.com/dimmihq/dimmi/app/actions/conversations"
	"github.com/dimmihq/dimmi/app/actions/slackteam"
	"github.com/dimmihq/dimmi/app/actions/tickets"
	"github.com/dimmihq/dimmi/app/auth/authz"
	slackdriver "github.com/dimmihq/dimmi/app/drivers/channel/slack"
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/models"
)

/*
unwatched tells the teammate dimmi does not watch the channel.
*/
const unwatched = "dimmi isn't watching this channel. Invite the app to it, then choose what it does " +
	"in dimmi's Slack settings."

/*
status answers /dimmi status for the channel it was typed in.
*/
func (c *Commands) status(
	ctx context.Context, sc channels.SlackCommand, who slackteam.Teammate,
) (slackdriver.Reply, error) {
	at, err := c.placeOf(ctx, sc.Connection, sc.Command.ChannelID)
	if err != nil || !at.watched {
		return slackdriver.Reply{Text: unwatched}, err
	}

	room, company := at.room, at.company
	lines := []string{"*#" + slackdriver.Literal(strings.TrimPrefix(room.Name, "#")) + "* · " + modeOf(room)}

	if company != nil {
		if who.Membership.Can(contactsRead) {
			lines = append(lines, "Customer: *"+slackdriver.Literal(company.Name)+"*")
		}
	} else if room.Mode != string(enums.RoomModeInternal) {
		lines = append(lines, "No company is linked to this channel.")
	}

	convs, err := c.openConversations(ctx, who.Membership, sc.Connection, room)
	if text, ok := refusal(err); ok {
		return slackdriver.Reply{Text: text}, nil
	}

	if err != nil {
		return slackdriver.Reply{}, err
	}

	lines = append(lines, c.conversationSection(convs)...)

	if company != nil {
		section, err := c.ticketSection(ctx, who.Membership, company.ID)
		if err != nil {
			return slackdriver.Reply{}, err
		}

		lines = append(lines, section...)
	}

	return slackdriver.Reply{Text: strings.Join(lines, "\n")}, nil
}

/*
place is where a command was typed: the channel's room, whether dimmi
watches it, and the company a watched room is linked to.
*/
type place struct {
	room    models.ChannelRoom
	watched bool
	company *models.Company
}

/*
placeOf returns the room of the Slack channel, and its company when
dimmi watches it.
*/
func (c *Commands) placeOf(ctx context.Context, conn models.ChannelConnection, channel string) (place, error) {
	var at place

	if conn.ID == ids.Nil() || channel == "" {
		return at, nil
	}

	err := c.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		q := models.New(tx)

		var err error

		at.room, err = q.FindChannelRoomByExternalID(ctx, models.FindChannelRoomByExternalIDParams{
			WorkspaceID: conn.WorkspaceID, ChannelConnectionID: conn.ID, ExternalID: channel,
		})
		if err != nil {
			return err
		}

		at.watched = at.room.Status == string(enums.RoomStatusActive) && at.room.RemovedAt == nil
		if !at.watched || at.room.CompanyID == nil {
			return nil
		}

		found, err := q.FindCompany(ctx, models.FindCompanyParams{
			WorkspaceID: conn.WorkspaceID, ID: *at.room.CompanyID,
		})
		if err == nil {
			at.company = &found
		}

		return err
	})
	if errors.Is(err, database.ErrNotFound) {
		return place{}, nil
	}

	if err != nil {
		return place{}, fmt.Errorf("find slack room: %w", err)
	}

	return at, nil
}

/*
modeOf says what dimmi does in the room.
*/
func modeOf(room models.ChannelRoom) string {
	switch enums.RoomMode(room.Mode) {
	case enums.RoomModeInternal:
		return "team channel"
	case enums.RoomModeCommunity:
		return "community channel"
	case enums.RoomModeHelpdesk:
		return "helpdesk channel"
	case enums.RoomModeShared:
		return "customer channel"
	}

	return "customer channel"
}

/*
openConversations lists the open conversations the room's threads
started that the teammate may see.
*/
func (c *Commands) openConversations(
	ctx context.Context, m authz.Membership, conn models.ChannelConnection, room models.ChannelRoom,
) (conversations.ConversationPage, error) {
	return c.Conversations.Handle(ctx, conversations.ListConversationsInput{
		Membership: m, Limit: listLimit,
		Filters: conversations.Filters{
			View: conversations.ViewAll, Statuses: []string{string(enums.ConversationStatusOpen)},
			Connections: []ids.UUID{conn.ID}, ThreadKeyPrefix: slackdriver.RoomThreadPrefix(room.ID),
		},
	})
}

/*
conversationSection lists the open conversations.
*/
func (c *Commands) conversationSection(page conversations.ConversationPage) []string {
	if len(page.Conversations) == 0 {
		return []string{"No open conversations."}
	}

	lines := []string{"*Open conversations*"}
	for _, l := range page.Conversations {
		lines = append(lines, c.conversationLine(l))
	}

	if page.More {
		lines = append(lines, "…and more in "+slackdriver.LinkText(strings.TrimRight(c.AppURL, "/")+"/d/inbox/all",
			"the inbox"))
	}

	return lines
}

/*
ticketSection lists the company's unresolved tickets, nothing for a
teammate who may not read tickets.
*/
func (c *Commands) ticketSection(ctx context.Context, m authz.Membership, company ids.UUID) ([]string, error) {
	open := []string{
		tickets.GroupSubmitted, tickets.GroupInProgress, tickets.GroupWaitingCustomer, tickets.GroupWaitingTeam,
	}

	page, err := c.Tickets.List(ctx, m, tickets.Filter{Company: &company, Groups: open, Limit: listLimit})
	if errors.Is(err, exceptions.ErrForbidden) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	if len(page.Tickets) == 0 {
		return []string{"No open tickets."}, nil
	}

	return c.ticketLines(ctx, m, "*Open tickets*", page.Tickets)
}
