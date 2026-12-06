/*
|--------------------------------------------------------------------------
| Slack Slash Commands
|--------------------------------------------------------------------------
|
| A slash command arrives as a form over a webhook, or as the same
| fields in JSON down a socket. Slack waits three seconds for the answer
| and shows it to the person who typed the command alone. Later answers
| go to the command's response address, which only ever points at
| Slack's own hooks host, so nothing else is ever posted to.
|
*/

package slack

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"

	"github.com/slack-go/slack"

	"github.com/dimmihq/dimmi/framework/httpclient"
)

/*
CommandName is the slash command the app registers.
*/
const CommandName = "/dimmi"

/*
CommandDescription and CommandUsageHint are how Slack lists the command.
*/
const (
	CommandDescription = "Make tickets, search and check a channel in dimmi"
	CommandUsageHint   = "ticket <title> | search <words> | status | help"
)

/*
responseHost is the only host a command's response address may name.
*/
const responseHost = "hooks.slack.com"

/*
Command is one use of a slash command: where it was typed, by whom,
what followed the command, and how to answer later or open a form.
*/
type Command struct {
	TeamID       string `json:"team_id"`
	EnterpriseID string `json:"enterprise_id"`
	ChannelID    string `json:"channel_id"`
	ChannelName  string `json:"channel_name"`
	UserID       string `json:"user_id"`
	UserName     string `json:"user_name"`
	Command      string `json:"command"`
	Text         string `json:"text"`
	ResponseURL  string `json:"response_url"`
	TriggerID    string `json:"trigger_id"`
	APIAppID     string `json:"api_app_id"`
}

/*
ParseCommandForm reads a command from the form Slack posts.
*/
func ParseCommandForm(form url.Values) Command {
	return Command{
		TeamID: form.Get("team_id"), EnterpriseID: form.Get("enterprise_id"), ChannelID: form.Get("channel_id"),
		ChannelName: form.Get("channel_name"), UserID: form.Get("user_id"), UserName: form.Get("user_name"),
		Command: form.Get("command"), Text: form.Get("text"), ResponseURL: form.Get("response_url"),
		TriggerID: form.Get("trigger_id"), APIAppID: form.Get("api_app_id"),
	}
}

/*
ReadCommandJSON reads a command from a socket's payload, reporting
false for one that is not a command.
*/
func ReadCommandJSON(raw []byte) (Command, bool) {
	var c Command
	err := json.Unmarshal(raw, &c)

	return c, err == nil && c.Command != "" && c.UserID != ""
}

/*
Verb splits what followed the command into its first word, lowercased,
and the rest.
*/
func (c Command) Verb() (string, string) {
	text := strings.TrimSpace(c.Text)
	verb, rest, _ := strings.Cut(text, " ")

	return strings.ToLower(verb), strings.TrimSpace(rest)
}

/*
Literal escapes text someone wrote so a reply shows it as written: no
mention, link or formatting can come of it.
*/
func Literal(text string) string {
	return shown(text)
}

/*
Reply is an answer only the person who typed the command sees, written
as Slack markdown.
*/
type Reply struct {
	Text string
}

/*
reply is a reply as Slack reads it.
*/
type reply struct {
	ResponseType string `json:"response_type"`
	Text         string `json:"text"`
}

/*
JSON returns the reply as the body Slack reads, nil for no reply, such
as when the command opened a form.
*/
func (r Reply) JSON() []byte {
	if r.Text == "" {
		return nil
	}

	raw, _ := json.Marshal(reply{ResponseType: "ephemeral", Text: Truncate(r.Text, MaxBodyChars)})

	return raw
}

/*
Respond posts the reply to the command's response address, refusing an
address that is not Slack's own.
*/
func (a *API) Respond(ctx context.Context, responseURL string, r Reply) error {
	return Respond(ctx, a.http, responseURL, r)
}

/*
Respond posts the reply to the command's response address over the
HTTP client, with no token, refusing an address that is not Slack's
own. A reply with no text posts nothing.
*/
func Respond(ctx context.Context, client *httpclient.Client, responseURL string, r Reply) error {
	if r.Text == "" {
		return nil
	}

	u, err := url.Parse(responseURL)
	if err != nil || u.Scheme != "https" || u.Host != responseHost {
		return ErrBadResponseURL
	}

	err = slack.PostWebhookCustomHTTPContext(ctx, responseURL, client.StdClient(), &slack.WebhookMessage{
		ResponseType: "ephemeral", Text: Truncate(r.Text, MaxBodyChars),
	})

	return MapError("response_url", err)
}

/*
ErrBadResponseURL refuses a response address that is not Slack's.
*/
var ErrBadResponseURL = errors.New("not a slack response address")

/*
The ticket form's callback id, blocks and inputs.
*/
const (
	TicketFormID          = "dimmi_ticket_form"
	TicketFormType        = "type"
	TicketFormTitle       = "title"
	TicketFormDescription = "description"
	TicketFormCustomer    = "customer"
	TicketFormValue       = "value"
	ticketTitleLimit      = 200
	ticketBodyLimit       = 3000
	selectOptionLimit     = 100
	optionTextLimit       = 75
)

/*
TicketForm is the form that makes a ticket from a command: the types
and customers to choose from, the type chosen at first, the title typed
after the command, a line naming the channel's company, and what the
form carries back.
*/
type TicketForm struct {
	Types     []Choice
	TypeID    string
	Title     string
	Customers []Choice
	Company   string
	Metadata  string
}

/*
Choice is one option of a menu: its value and its label.
*/
type Choice struct {
	Value string
	Label string
}

/*
OpenTicketLoading opens the ticket form as a placeholder while its
choices load, returning the view to fill in. Slack keeps a command's
trigger only 3 seconds, so the form opens before anything is looked up.
*/
func (a *API) OpenTicketLoading(ctx context.Context, triggerID string) (string, error) {
	view, err := a.client.OpenViewContext(ctx, triggerID, ticketNotice("Loading the form…"))
	if err != nil {
		return "", MapError("views.open", err)
	}

	return view.ID, nil
}

/*
FillTicketForm turns the placeholder into the form that makes a ticket.
*/
func (a *API) FillTicketForm(ctx context.Context, viewID string, f TicketForm) error {
	_, err := a.client.UpdateViewContext(ctx, ticketForm(f), "", "", viewID)

	return MapError("views.update", err)
}

/*
TicketNotice turns the placeholder into a message, for when the form
cannot be offered.
*/
func (a *API) TicketNotice(ctx context.Context, viewID, text string) error {
	_, err := a.client.UpdateViewContext(ctx, ticketNotice(text), "", "", viewID)

	return MapError("views.update", err)
}

/*
ticketNotice is the ticket form's window holding only a message.
*/
func ticketNotice(text string) slack.ModalViewRequest {
	return slack.ModalViewRequest{
		Type: slack.VTModal, Title: label("New ticket"), Close: label("Close"),
		Blocks: slack.Blocks{BlockSet: []slack.Block{
			slack.NewSectionBlock(slack.NewTextBlockObject(slack.MarkdownType, text, false, false), nil, nil),
		}},
	}
}

/*
ticketForm builds the ticket form.
*/
func ticketForm(f TicketForm) slack.ModalViewRequest {
	types := selectOf("Choose a type", f.Types, f.TypeID)

	title := slack.NewPlainTextInputBlockElement(label("What needs doing"), TicketFormValue)
	title.InitialValue = Truncate(f.Title, ticketTitleLimit)
	title.MaxLength = ticketTitleLimit

	body := slack.NewPlainTextInputBlockElement(label("Details for the team"), TicketFormValue)
	body.Multiline = true
	body.MaxLength = ticketBodyLimit

	blocks := []slack.Block{}
	if f.Company != "" {
		blocks = append(blocks, slack.NewContextBlock("company", teamMarkup("For *"+shown(f.Company)+"*")))
	}

	blocks = append(blocks,
		slack.NewInputBlock(TicketFormType, label("Type"), nil, types),
		slack.NewInputBlock(TicketFormTitle, label("Title"), nil, title),
		optional(slack.NewInputBlock(TicketFormDescription, label("Description"), nil, body)),
	)

	if len(f.Customers) > 0 {
		customers := selectOf("Choose a customer", f.Customers, "")
		blocks = append(blocks, optional(slack.NewInputBlock(TicketFormCustomer, label("Customer"),
			label("Customer tickets need one; back-office tickets can go without."), customers)))
	}

	return slack.ModalViewRequest{
		Type: slack.VTModal, Title: label("New ticket"), Submit: label("Create"), Close: label("Cancel"),
		CallbackID: TicketFormID, PrivateMetadata: f.Metadata, Blocks: slack.Blocks{BlockSet: blocks},
	}
}

/*
selectOf is a menu of the choices, the one with the value chosen.
*/
func selectOf(placeholder string, choices []Choice, initial string) *slack.SelectBlockElement {
	options := make([]*slack.OptionBlockObject, 0, min(len(choices), selectOptionLimit))

	var chosen *slack.OptionBlockObject

	for _, c := range choices[:min(len(choices), selectOptionLimit)] {
		o := teamOption(c.Value, Truncate(c.Label, optionTextLimit))
		options = append(options, o)

		if c.Value == initial {
			chosen = o
		}
	}

	menu := slack.NewOptionsSelectBlockElement(slack.OptTypeStatic, label(placeholder), TicketFormValue, options...)
	menu.InitialOption = chosen

	return menu
}

/*
optional marks an input the form can be sent without.
*/
func optional(b *slack.InputBlock) *slack.InputBlock {
	b.Optional = true

	return b
}
