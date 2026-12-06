/*
|--------------------------------------------------------------------------
| Slack Link Previews
|--------------------------------------------------------------------------
|
| A link to a conversation, a ticket or a customer pasted in Slack shows
| a small card of it, but only where the team alone reads: an internal
| room that no other organization shares and no Slack guest is in,
| posted by a colleague linked to a teammate. The card shows only what
| that teammate may see in the app: their role, access teams and hidden
| inboxes decide, as they do everywhere else. Anything else, a Slack
| Connect channel, a customer room, a direct message, an unlinked
| colleague, gets no preview, so no customer's data ever leaves the
| team. A link names a thing of the workspace connected to that Slack,
| or nothing is shown. A link still being written gets nothing: Slack
| does not say where it will be sent, so the card waits for the message
| to be posted.
|
*/

package channels

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/actions/conversations"
	"github.com/dimmihq/dimmi/app/actions/slackteam"
	"github.com/dimmihq/dimmi/app/actions/tickets"
	"github.com/dimmihq/dimmi/app/auth/authz"
	"github.com/dimmihq/dimmi/app/contracts"
	slackdriver "github.com/dimmihq/dimmi/app/drivers/channel/slack"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/models"
)

/*
maxPreviews is how many links of one message get a preview.
*/
const maxPreviews = 5

/*
onLinkShared previews the dimmi links of a message in an internal room.
*/
func (s *Slack) onLinkShared(ctx context.Context, ev SlackEvent) (bool, error) {
	e := ev.Event
	if len(e.Links) == 0 || e.Source == slackdriver.UnfurlFromComposer {
		return false, nil
	}

	m, ok, err := s.previewer(ctx, ev)
	if err != nil || !ok {
		return false, err
	}

	cards := map[string]slackdriver.LinkCard{}

	for _, link := range e.Links {
		if len(cards) == maxPreviews {
			break
		}

		card, ok, err := s.linkCard(ctx, m, link.URL)
		if err != nil {
			return false, err
		}

		if ok {
			cards[link.URL] = card
		}
	}

	if len(cards) == 0 {
		return false, nil
	}

	return true, s.unfurl(ctx, ev, cards)
}

/*
previewer returns the membership of the teammate who pasted the links,
reporting false when the room is not the team's alone or the author is
not an active linked teammate of the team's own Slack.
*/
func (s *Slack) previewer(ctx context.Context, ev SlackEvent) (authz.Membership, bool, error) {
	room, watched, err := s.watchedRoom(ctx, ev.Connection, ev.Event.ChannelID())
	if err != nil || !watched {
		return authz.Membership{}, false, err
	}

	if only, err := s.teamOnly(ctx, ev.Connection, room); err != nil || !only {
		return authz.Membership{}, false, err
	}

	a, err := s.classify(ctx, ev.Connection, &room, ev.Event.User)
	if err != nil || a.kind == authorIgnored || a.memberID == nil || !colleague(ev.Connection, a) {
		return authz.Membership{}, false, err
	}

	var (
		m      authz.Membership
		active bool
	)

	err = s.read(ctx, func(q *models.Queries) error {
		m, active, err = slackteam.Membership(ctx, q, ev.Connection.WorkspaceID, *a.memberID)

		return err
	})

	return m, err == nil && active, err
}

/*
unfurl shows the previews, dropping a refusal Slack will repeat, such
as a message gone.
*/
func (s *Slack) unfurl(ctx context.Context, ev SlackEvent, cards map[string]slackdriver.LinkCard) error {
	api, err := s.api(ctx, ev.Connection)
	if err != nil {
		return err
	}

	u := slackdriver.Unfurl{Cards: cards, Channel: ev.Event.ChannelID(), TS: ev.Event.MessageTS}

	err = api.Unfurl(ctx, u)
	if errors.Is(err, contracts.ErrPermanent) {
		s.quietly(ctx, "preview dimmi links", err)

		return nil
	}

	return err
}

/*
linkReader reads the card of one kind of thing a link opens, reporting
false when the workspace has no such thing.
*/
type linkReader func(ctx context.Context, workspaceID, id ids.UUID) (slackdriver.LinkCard, bool, error)

/*
linkAccess returns nil when the member may see the thing, and an error
otherwise.
*/
type linkAccess func(ctx context.Context, q *models.Queries, m authz.Membership, id ids.UUID) error

/*
linkKind is one kind of thing a dimmi link opens: the prefix of its
public id, who may see it and how its card is read.
*/
type linkKind struct {
	prefix models.Prefix
	sees   linkAccess
	read   linkReader
}

/*
linkTarget is what a link opens: its kind and public id.
*/
type linkTarget struct {
	kind linkKind
	id   string
}

/*
targetOf reads what a link to the install opens: a conversation or a
ticket in the inbox, or a customer, reporting false for anything else.
*/
func (s *Slack) targetOf(link string) (linkTarget, bool) {
	u, err := url.Parse(link)
	base, baseErr := url.Parse(s.AppURL)

	if err != nil || baseErr != nil || u.Host == "" || !strings.EqualFold(u.Host, base.Host) {
		return linkTarget{}, false
	}

	conversation := linkKind{prefix: models.PrefixConversation, sees: seesConversation, read: s.conversationLinkCard}
	ticket := linkKind{prefix: models.PrefixTicket, sees: seesTicket, read: s.ticketLinkCard}
	customer := linkKind{prefix: models.PrefixContact, sees: seesCustomer, read: s.customerLinkCard}
	parts := withoutSlug(strings.Split(strings.Trim(u.Path, "/"), "/"))

	switch {
	case len(parts) == 4 && parts[0] == "d" && parts[1] == "inbox":
		return targetWith(parts[3], conversation, ticket)
	case len(parts) == 3 && parts[0] == "d" && parts[1] == "tickets":
		return targetWith(parts[2], ticket)
	case len(parts) == 3 && parts[0] == "d" && parts[1] == "customers":
		return targetWith(parts[2], customer)
	}

	return linkTarget{}, false
}

/*
withoutSlug drops the workspace's slug from an app path, as in
/d/acme/tickets/tkt_1, the form the address bar shows, so it reads
like /d/tickets/tkt_1.
*/
func withoutSlug(parts []string) []string {
	if len(parts) < 3 || parts[0] != "d" {
		return parts
	}

	switch parts[1] {
	case "inbox", "tickets", "customers":
		return parts
	}

	return append([]string{"d"}, parts[2:]...)
}

/*
targetWith returns the public id as the first of the kinds whose prefix
it carries, reporting false for none.
*/
func targetWith(id string, kinds ...linkKind) (linkTarget, bool) {
	for _, kind := range kinds {
		if strings.HasPrefix(id, string(kind.prefix)+"_") {
			return linkTarget{kind: kind, id: id}, true
		}
	}

	return linkTarget{}, false
}

/*
linkCard reads the card of what the link opens in the member's
workspace, reporting false for a link that names nothing there or
nothing the member may see.
*/
func (s *Slack) linkCard(ctx context.Context, m authz.Membership, link string) (
	slackdriver.LinkCard, bool, error,
) {
	target, ok := s.targetOf(link)
	if !ok {
		return slackdriver.LinkCard{}, false, nil
	}

	id, err := s.IDs.Decode(string(target.kind.prefix), target.id)
	if err != nil {
		return slackdriver.LinkCard{}, false, ignoreUnreadable(err)
	}

	err = s.read(ctx, func(q *models.Queries) error {
		return target.kind.sees(ctx, q, m, id)
	})
	if err != nil {
		return slackdriver.LinkCard{}, false, hidden(err)
	}

	card, ok, err := target.kind.read(ctx, m.Workspace.ID, id)

	return card, ok, ignoreMissing(err)
}

/*
hidden returns nil for a thing that is not there or not the member's to
see, and the error otherwise.
*/
func hidden(err error) error {
	if errors.Is(err, exceptions.ErrNotFound) || errors.Is(err, exceptions.ErrForbidden) ||
		errors.Is(err, tickets.ErrTicketNotFound) {
		return nil
	}

	return ignoreMissing(err)
}

/*
seesConversation allows a member who may read conversations and sees
this one.
*/
func seesConversation(ctx context.Context, q *models.Queries, m authz.Membership, id ids.UUID) error {
	if !m.Can("conversations:read") {
		return exceptions.ErrForbidden
	}

	_, err := conversations.Find(ctx, q, m, conversations.Ref{ID: id})

	return err
}

/*
seesTicket allows a member who may read tickets and sees this one.
*/
func seesTicket(ctx context.Context, q *models.Queries, m authz.Membership, id ids.UUID) error {
	_, err := tickets.Readable(ctx, q, m, tickets.Ref{ID: id})

	return err
}

/*
seesCustomer allows a member who may read customers.
*/
func seesCustomer(_ context.Context, _ *models.Queries, m authz.Membership, _ ids.UUID) error {
	if !m.Can("contacts:read") {
		return exceptions.ErrForbidden
	}

	return nil
}

/*
conversationLinkCard reads a conversation's card.
*/
func (s *Slack) conversationLinkCard(ctx context.Context, workspaceID, id ids.UUID) (
	slackdriver.LinkCard, bool, error,
) {
	conv, err := s.findConversation(ctx, workspaceID, id)
	if err != nil || conv.DeletedAt != nil {
		return slackdriver.LinkCard{}, false, err
	}

	triage, err := s.triageCard(ctx, conv, models.ChannelRoom{})
	if err != nil {
		return slackdriver.LinkCard{}, false, err
	}

	title := fmt.Sprintf("Conversation #%d", conv.Number)
	if conv.Subject != nil && *conv.Subject != "" {
		title = *conv.Subject
	} else if triage.Excerpt != "" {
		title = slackdriver.Truncate(strings.Join(strings.Fields(triage.Excerpt), " "), 80)
	}

	return slackdriver.LinkCard{
		Kind: "Conversation", Title: title, Status: conv.Status, Assignee: triage.Assignee,
		Customer: customerLine(triage.Customer, triage.Company), Updated: slackDate(conv.UpdatedAt),
	}, true, nil
}

/*
ticketLinkCard reads a ticket's card.
*/
func (s *Slack) ticketLinkCard(ctx context.Context, workspaceID, id ids.UUID) (slackdriver.LinkCard, bool, error) {
	var card slackdriver.LinkCard

	err := s.read(ctx, func(q *models.Queries) error {
		ticket, err := q.FindTicket(ctx, models.FindTicketParams{WorkspaceID: workspaceID, ID: id})
		if err != nil || ticket.DeletedAt != nil {
			return err
		}

		card = slackdriver.LinkCard{
			Kind: "Ticket", Title: fmt.Sprintf("#%d %s", ticket.Number, ticket.Title), Status: ticket.StateGroup,
			Updated: slackDate(ticket.UpdatedAt),
		}

		if state, err := q.FindTicketState(ctx, models.FindTicketStateParams{
			WorkspaceID: workspaceID, ID: ticket.StateID,
		}); err == nil {
			card.Status = state.Name
		}

		card.Assignee = memberName(ctx, q, workspaceID, ticket.AssigneeMemberID)

		if ticket.ContactID != nil {
			if contact, err := q.FindContact(ctx, models.FindContactParams{
				WorkspaceID: workspaceID, ID: *ticket.ContactID,
			}); err == nil {
				card.Customer = contactName(contact)
			}
		}

		return nil
	})

	return card, card.Title != "", err
}

/*
customerLinkCard reads a customer's card.
*/
func (s *Slack) customerLinkCard(ctx context.Context, workspaceID, id ids.UUID) (slackdriver.LinkCard, bool, error) {
	var card slackdriver.LinkCard

	err := s.read(ctx, func(q *models.Queries) error {
		contact, err := q.FindContact(ctx, models.FindContactParams{WorkspaceID: workspaceID, ID: id})
		if err != nil || contact.DeletedAt != nil {
			return err
		}

		company := ""
		if contact.CompanyID != nil {
			if found, err := q.FindCompany(ctx, models.FindCompanyParams{
				WorkspaceID: workspaceID, ID: *contact.CompanyID,
			}); err == nil {
				company = found.Name
			}
		}

		card = slackdriver.LinkCard{
			Kind: "Customer", Title: customerLine(contactName(contact), company), Updated: slackDate(contact.UpdatedAt),
		}

		return nil
	})

	return card, card.Title != "", err
}

/*
memberName returns the name of the member, empty for none.
*/
func memberName(ctx context.Context, q *models.Queries, workspaceID ids.UUID, id *ids.UUID) string {
	if id == nil {
		return ""
	}

	member, err := q.FindWorkspaceMemberWithUser(ctx, models.FindWorkspaceMemberWithUserParams{
		WorkspaceID: workspaceID, ID: *id,
	})
	if err != nil {
		return ""
	}

	return member.User.Name
}

/*
contactName names a customer: their name, else their email.
*/
func contactName(c models.Contact) string {
	switch {
	case c.Name != nil && *c.Name != "":
		return *c.Name
	case c.Email != nil:
		return *c.Email
	default:
		return "A customer"
	}
}

/*
customerLine is a customer with their company.
*/
func customerLine(name, company string) string {
	if company == "" {
		return name
	}

	return name + " · " + company
}

/*
slackDate is a time as Slack shows it in each reader's own time zone.
*/
func slackDate(t time.Time) string {
	return fmt.Sprintf("<!date^%d^{date_short_pretty} at {time}|%s>", t.Unix(), t.UTC().Format("Jan 2, 15:04 UTC"))
}
