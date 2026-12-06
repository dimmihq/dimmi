/*
|--------------------------------------------------------------------------
| /dimmi ticket
|--------------------------------------------------------------------------
|
| /dimmi ticket opens a form while Slack still holds the command's
| trigger: a type, the title typed after the command, a description
| and, in a watched channel linked to a company, a menu of that
| company's people. A customer ticket needs one of them, so customer
| types are only offered where there is someone to choose; a
| back-office ticket can go without and still belongs to the company.
| The type starts as the channel's ticket type, else the first one.
| The company and its people show only to a teammate who may read
| contacts. The lookups get two seconds, so the form opens while the
| trigger is still good.
|
| What the form carries back names only the channel and where to answer.
| On submit the teammate, the channel's company and the customer chosen
| are all checked again, and the ticket is made through the same action
| the app uses, as the teammate. The answer, made or why not, goes to
| the command's response address, so only they see it, in any channel.
|
*/

package slackcommands

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/tenancy"

	"github.com/dimmihq/dimmi/app/actions/channels"
	"github.com/dimmihq/dimmi/app/actions/slackteam"
	"github.com/dimmihq/dimmi/app/actions/tickets"
	"github.com/dimmihq/dimmi/app/auth/authz"
	slackdriver "github.com/dimmihq/dimmi/app/drivers/channel/slack"
	"github.com/dimmihq/dimmi/app/models"
)

/*
customerLimit is the most people of a company the form offers.
*/
const customerLimit = 100

/*
formMetadata is what the ticket form carries back: the channel it was
opened in and the command's response address.
*/
type formMetadata struct {
	Channel     string `json:"channel"`
	ResponseURL string `json:"response_url"`
}

/*
openTicketForm opens the form that makes a ticket, answering nothing
when it opened. The form opens at once as a placeholder, while Slack
still holds the trigger, and fills in once its choices are looked up.
*/
func (c *Commands) openTicketForm(
	ctx context.Context, sc channels.SlackCommand, who slackteam.Teammate, title string,
) (slackdriver.Reply, error) {
	if !who.Membership.Can("tickets:write") {
		return slackdriver.Reply{Text: "Your role in dimmi doesn't allow making tickets."}, nil
	}

	api, err := c.Bot(ctx, sc.Connection)
	if err != nil {
		return slackdriver.Reply{}, err
	}

	viewID, err := api.OpenTicketLoading(ctx, sc.Command.TriggerID)
	if err != nil {
		return slackdriver.Reply{}, err
	}

	c.Slack.RunLater(ctx, sc.Command, func(ctx context.Context) error {
		return c.fillTicketForm(ctx, openForm{api: api, viewID: viewID, command: sc, who: who, title: title})
	})

	return slackdriver.Reply{}, nil
}

/*
openForm is a ticket form open as a placeholder: the Slack API that
opened it, its view, the command that asked for it, the teammate who
typed it and the title they gave.
*/
type openForm struct {
	api     *slackdriver.API
	viewID  string
	command channels.SlackCommand
	who     slackteam.Teammate
	title   string
}

/*
fillTicketForm looks the form's choices up and fills the open
placeholder in, or turns it into the reason no ticket can be made here.
*/
func (c *Commands) fillTicketForm(ctx context.Context, open openForm) error {
	api, viewID, sc, who, title := open.api, open.viewID, open.command, open.who, open.title

	setup, _, err := c.Tickets.Settings(ctx, who.Membership)
	if text, ok := refusal(err); ok {
		return api.TicketNotice(ctx, viewID, text)
	}

	if err != nil {
		return errors.Join(err, api.TicketNotice(ctx, viewID, formFailed))
	}

	form, err := c.ticketForm(ctx, sc, who.Membership, setup)
	if err != nil {
		return errors.Join(err, api.TicketNotice(ctx, viewID, formFailed))
	}

	form.Title = title

	if len(form.Types) == 0 {
		return api.TicketNotice(ctx, viewID, "There's no ticket type to use here. Customer tickets need a "+
			"channel linked to a company with people in it; back-office types work anywhere.")
	}

	return api.FillTicketForm(ctx, viewID, form)
}

/*
formFailed is what the form says when its choices could not be looked
up.
*/
const formFailed = "Something went wrong opening the form. Close it and try `/dimmi ticket` again."

/*
ticketForm fills the form in for the channel the command was typed in.
The company and its people show only to a teammate who may read
contacts.
*/
func (c *Commands) ticketForm(
	ctx context.Context, sc channels.SlackCommand, m authz.Membership, setup tickets.Setup,
) (slackdriver.TicketForm, error) {
	var form slackdriver.TicketForm

	at, err := c.placeOf(ctx, sc.Connection, sc.Command.ChannelID)
	if err != nil {
		return form, err
	}

	if at.company != nil && m.Can(contactsRead) {
		form.Company = at.company.Name
		if form.Customers, err = c.customers(ctx, at.company); err != nil {
			return form, err
		}
	}

	kinds := []string{tickets.KindBackOffice, tickets.KindTracker}
	if len(form.Customers) > 0 {
		kinds = append(kinds, tickets.KindCustomer)
	}

	if form.Types = typeChoices(setup, kinds); len(form.Types) > 0 {
		form.TypeID = c.initialType(at.room, form.Types)
	}

	meta, err := json.Marshal(formMetadata{Channel: sc.Command.ChannelID, ResponseURL: sc.Command.ResponseURL})
	if err != nil {
		return form, fmt.Errorf("encode ticket form: %w", err)
	}

	form.Metadata = string(meta)

	return form, nil
}

/*
typeChoices are the live types of the kinds a ticket can take.
*/
func typeChoices(setup tickets.Setup, kinds []string) []slackdriver.Choice {
	var out []slackdriver.Choice

	for _, ty := range setup.Types {
		if ty.ArchivedAt != nil || !slices.Contains(kinds, ty.Kind) {
			continue
		}

		out = append(out, slackdriver.Choice{
			Value: models.PublicID(models.PrefixTicketType, ty.ID), Label: ty.Name + " (" + kindLabel(ty.Kind) + ")",
		})
	}

	return out
}

/*
kindLabel names a ticket kind as the team reads it.
*/
func kindLabel(kind string) string {
	switch kind {
	case tickets.KindCustomer:
		return "customer"
	case tickets.KindTracker:
		return "tracker"
	default:
		return "back-office"
	}
}

/*
initialType is the type the form starts with: the channel's ticket
type when it is offered, else the first.
*/
func (c *Commands) initialType(room models.ChannelRoom, choices []slackdriver.Choice) string {
	if id, ok := c.typeID(channels.RoomSetting(room, "ticket_type_id")); ok {
		public := models.PublicID(models.PrefixTicketType, id)
		if slices.ContainsFunc(choices, func(ch slackdriver.Choice) bool { return ch.Value == public }) {
			return public
		}
	}

	return choices[0].Value
}

/*
typeID reads a type id, plain or public.
*/
func (c *Commands) typeID(raw string) (ids.UUID, bool) {
	if raw == "" {
		return ids.Nil(), false
	}

	if id, err := ids.Parse(raw); err == nil {
		return id, true
	}

	id, err := c.IDs.Decode(string(models.PrefixTicketType), raw)

	return id, err == nil
}

/*
customers are the company's people the form offers, newest first.
*/
func (c *Commands) customers(ctx context.Context, company *models.Company) ([]slackdriver.Choice, error) {
	people, err := c.companyPeople(ctx, company)
	if err != nil {
		return nil, err
	}

	out := make([]slackdriver.Choice, 0, len(people))
	for _, p := range people {
		name := contactName(p)
		if name == "" {
			continue
		}

		out = append(out, slackdriver.Choice{Value: models.PublicID(models.PrefixContact, p.ID), Label: name})
	}

	return out, nil
}

/*
companyPeople returns the company's live contacts the form offers.
*/
func (c *Commands) companyPeople(ctx context.Context, company *models.Company) ([]models.Contact, error) {
	var people []models.Contact

	err := c.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		var err error

		people, err = models.New(tx).ListCompanyContacts(ctx, models.ListCompanyContactsParams{
			WorkspaceID: company.WorkspaceID, CompanyID: company.ID, RowLimit: customerLimit,
		})

		return err
	})
	if err != nil {
		return nil, fmt.Errorf("list company contacts: %w", err)
	}

	return people, nil
}

/*
onTicketForm makes the ticket the form asks for and tells the teammate
how it went.
*/
func (c *Commands) onTicketForm(ctx context.Context, in channels.SlackInteraction) (bool, error) {
	view := in.Interaction.View
	if !in.Connected() || view == nil {
		return false, nil
	}

	meta, ok := readMetadata(view.PrivateMetadata)
	if !ok {
		return true, nil
	}

	ctx = tenancy.With(ctx, in.WorkspaceID.String())
	team := slackteam.TeamOf(in.Connection, in.Interaction.User.TeamID, in.Interaction.Team.ID)

	who, linked, err := c.teammate(ctx, in.Connection, team, in.Interaction.User.ID)
	if err != nil {
		return true, err
	}

	if !linked {
		c.answer(ctx, in.Connection, meta, slackteam.ConnectText(c.AppURL, "make tickets from Slack"))

		return true, nil
	}

	said, err := c.makeTicket(ctx, in, who, meta.Channel)
	if err != nil {
		return true, err
	}

	c.answer(ctx, in.Connection, meta, said)

	return true, nil
}

/*
readMetadata reads what the form carried back, reporting false for
anything the form never carried.
*/
func readMetadata(raw string) (formMetadata, bool) {
	var meta formMetadata
	err := json.Unmarshal([]byte(raw), &meta)

	return meta, err == nil
}

/*
makeTicket makes the ticket the form asks for as the teammate and
returns what to tell them.
*/
func (c *Commands) makeTicket(
	ctx context.Context, in channels.SlackInteraction, who slackteam.Teammate, channel string,
) (string, error) {
	input, problem, err := c.ticketInput(ctx, in, who.Membership, channel)
	if err != nil || problem != "" {
		return problem, err
	}

	made, err := c.Tickets.Create(ctx, who.Membership, input)
	if text, ok := refusal(err); ok {
		return "The ticket wasn't made: " + text, nil
	}

	if err != nil {
		return "", err
	}

	ref := tickets.Reference(made.Ticket.Number)

	return "Made ticket " + slackdriver.LinkText(c.ticketLink(made.Ticket.ID), ref+" "+made.Ticket.Title) + ".", nil
}

/*
notTheirs tells the teammate the customer chosen is not the channel's.
*/
const notTheirs = "That customer isn't one of this channel's company."

/*
noCustomers tells a teammate who may not read contacts that they cannot
choose a customer.
*/
const noCustomers = "Your role in dimmi doesn't allow choosing a customer."

/*
ticketInput reads the submitted form into a ticket, with a sentence for
the teammate when it cannot be one. Only a teammate who may read
contacts can choose a customer.
*/
func (c *Commands) ticketInput(
	ctx context.Context, sent channels.SlackInteraction, m authz.Membership, channel string,
) (tickets.CreateInput, string, error) {
	conn, view := sent.Connection, *sent.Interaction.View
	value := slackdriver.TicketFormValue

	typeID, ok := c.decode(models.PrefixTicketType, view.Selected(slackdriver.TicketFormType, value))
	if !ok {
		return tickets.CreateInput{}, "Choose a ticket type.", nil
	}

	in := tickets.CreateInput{
		TypeID: typeID, Title: view.Value(slackdriver.TicketFormTitle, value),
		Description: view.Value(slackdriver.TicketFormDescription, value),
	}

	at, err := c.placeOf(ctx, conn, channel)
	if err != nil || at.company == nil {
		return in, "", err
	}

	in.CompanyID = &at.company.ID

	picked := view.Selected(slackdriver.TicketFormCustomer, value)
	if picked == "" {
		return in, "", nil
	}

	if !m.Can(contactsRead) {
		return in, noCustomers, nil
	}

	contactID, ok := c.decode(models.PrefixContact, picked)
	if !ok {
		return in, notTheirs, nil
	}

	people, err := c.companyPeople(ctx, at.company)
	if err != nil {
		return in, "", err
	}

	if !slices.ContainsFunc(people, func(p models.Contact) bool { return p.ID == contactID }) {
		return in, notTheirs, nil
	}

	in.ContactID = &contactID

	return in, "", nil
}

/*
decode reads a public id of the kind, reporting false for anything else.
*/
func (c *Commands) decode(prefix models.Prefix, raw string) (ids.UUID, bool) {
	id, err := c.IDs.Decode(string(prefix), raw)

	return id, err == nil
}

/*
answer tells the teammate who sent the form how it went, at the
command's response address. A failure costs only the note: the ticket
is made either way.
*/
func (c *Commands) answer(ctx context.Context, conn models.ChannelConnection, meta formMetadata, text string) {
	api, err := c.Bot(ctx, conn)
	if err != nil {
		return
	}

	_ = api.Respond(ctx, meta.ResponseURL, slackdriver.Reply{Text: text})
}
