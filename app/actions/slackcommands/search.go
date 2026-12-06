/*
|--------------------------------------------------------------------------
| /dimmi search
|--------------------------------------------------------------------------
|
| A search runs the inbox's own quick search and the ticket list's text
| filter as the teammate, so it finds what the app's search would find
| for them and nothing more. Tickets show only to a teammate who may
| read them.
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

	"github.com/dimmihq/dimmi/app/actions/conversations"
	"github.com/dimmihq/dimmi/app/actions/slackteam"
	"github.com/dimmihq/dimmi/app/actions/tickets"
	"github.com/dimmihq/dimmi/app/auth/authz"
	slackdriver "github.com/dimmihq/dimmi/app/drivers/channel/slack"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/models"
)

/*
search answers /dimmi search with the conversations and tickets the
words find.
*/
func (c *Commands) search(ctx context.Context, who slackteam.Teammate, words string) (slackdriver.Reply, error) {
	if words == "" {
		return slackdriver.Reply{Text: "Add what to look for, such as `/dimmi search refund`."}, nil
	}

	found, err := c.Search.Handle(ctx, conversations.SearchInput{
		Membership: who.Membership, Query: words, Limit: listLimit,
	})
	if text, ok := refusal(err); ok {
		return slackdriver.Reply{Text: text}, nil
	}

	if err != nil {
		return slackdriver.Reply{}, err
	}

	hits := found.Conversations
	if found.Jump != nil {
		hits = []conversations.Hit{{Conversation: *found.Jump}}
	}

	page, err := c.ticketsMatching(ctx, who.Membership, words)
	if err != nil {
		return slackdriver.Reply{}, err
	}

	if len(hits) == 0 && len(page) == 0 {
		return slackdriver.Reply{Text: "Nothing in dimmi matches “" + slackdriver.Literal(words) + "”."}, nil
	}

	lines := []string{"*Results for “" + slackdriver.Literal(words) + "”*"}

	if len(hits) > 0 {
		lines = append(lines, "*Conversations*")
		for _, h := range hits {
			lines = append(lines, c.conversationLine(h.Conversation))
		}
	}

	ticketed, err := c.ticketLines(ctx, who.Membership, "*Tickets*", page)
	if err != nil {
		return slackdriver.Reply{}, err
	}

	return slackdriver.Reply{Text: strings.Join(append(lines, ticketed...), "\n")}, nil
}

/*
ticketLines lists the tickets under the heading, nothing for none.
*/
func (c *Commands) ticketLines(
	ctx context.Context, m authz.Membership, heading string, page []tickets.Summary,
) ([]string, error) {
	if len(page) == 0 {
		return nil, nil
	}

	names, err := c.memberNames(ctx, m.Workspace.ID, assigneesOf(page))
	if err != nil {
		return nil, err
	}

	lines := []string{heading}
	for _, t := range page {
		lines = append(lines, c.ticketLine(t, names))
	}

	return lines, nil
}

/*
ticketsMatching returns the tickets whose title or number matches,
none for a teammate who may not read tickets.
*/
func (c *Commands) ticketsMatching(ctx context.Context, m authz.Membership, words string) ([]tickets.Summary, error) {
	page, err := c.Tickets.List(ctx, m, tickets.Filter{Query: &words, Limit: listLimit})
	if errors.Is(err, exceptions.ErrForbidden) {
		return nil, nil
	}

	return page.Tickets, err
}

/*
conversationLine is one conversation as a list shows it: its link, its
customer, its status and who holds it.
*/
func (c *Commands) conversationLine(l conversations.Loaded) string {
	conv := l.Conversation

	title := fmt.Sprintf("#%d", conv.Number)
	if conv.Subject != nil && strings.TrimSpace(*conv.Subject) != "" {
		title += " " + strings.TrimSpace(*conv.Subject)
	}

	parts := []string{slackdriver.LinkText(c.conversationLink(conv.ID), slackdriver.Truncate(title, 80))}

	if name := contactName(l.Contact); name != "" {
		parts = append(parts, slackdriver.Literal(name))
	}

	parts = append(parts, conv.Status, holderOf(l))

	return "• " + strings.Join(parts, " · ")
}

/*
ticketLine is one ticket as a list shows it: its link, its state and
who holds it.
*/
func (c *Commands) ticketLine(t tickets.Summary, names map[ids.UUID]string) string {
	title := tickets.Reference(t.Ticket.Number) + " " + t.Ticket.Title
	parts := []string{slackdriver.LinkText(c.ticketLink(t.Ticket.ID), slackdriver.Truncate(title, 80))}

	if t.State.Name != "" {
		parts = append(parts, slackdriver.Literal(t.State.Name))
	}

	holder := "unassigned"
	if t.Ticket.AssigneeMemberID != nil && names[*t.Ticket.AssigneeMemberID] != "" {
		holder = slackdriver.Literal(names[*t.Ticket.AssigneeMemberID])
	}

	return "• " + strings.Join(append(parts, holder), " · ")
}

/*
contactName is how a conversation's customer is named: their name, else
their email.
*/
func contactName(contact models.Contact) string {
	switch {
	case contact.Name != nil && *contact.Name != "":
		return *contact.Name
	case contact.Email != nil:
		return *contact.Email
	}

	return ""
}

/*
holderOf names who holds a conversation: a teammate, a team, or nobody.
*/
func holderOf(l conversations.Loaded) string {
	switch {
	case l.Assignee != nil:
		return slackdriver.Literal(l.Assignee.User.Name)
	case l.Team != nil:
		return slackdriver.Literal(l.Team.Name)
	}

	return "unassigned"
}

/*
assigneesOf returns the teammates holding the tickets.
*/
func assigneesOf(page []tickets.Summary) []ids.UUID {
	var out []ids.UUID

	for _, t := range page {
		if t.Ticket.AssigneeMemberID != nil {
			out = append(out, *t.Ticket.AssigneeMemberID)
		}
	}

	return out
}

/*
memberNames returns the names of the workspace's members with the ids.
*/
func (c *Commands) memberNames(ctx context.Context, ws ids.UUID, members []ids.UUID) (map[ids.UUID]string, error) {
	names := map[ids.UUID]string{}
	if len(members) == 0 {
		return names, nil
	}

	err := c.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		rows, err := models.New(tx).MembersByIDs(ctx, models.MembersByIDsParams{WorkspaceID: ws, Ids: members})
		if err != nil {
			return fmt.Errorf("find ticket holders: %w", err)
		}

		for _, r := range rows {
			names[r.WorkspaceMember.ID] = r.User.Name
		}

		return nil
	})

	return names, err
}
