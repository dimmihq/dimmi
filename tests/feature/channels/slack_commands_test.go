package channels_test

import (
	"encoding/json"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/testkit"

	"github.com/dimmihq/dimmi/app/actions/channels"
	slackdriver "github.com/dimmihq/dimmi/app/drivers/channel/slack"
	"github.com/dimmihq/dimmi/app/models"
)

/*
responseURL is the response address the tests' commands carry.
*/
const responseURL = "https://hooks.slack.com/commands/T0ACME/1/secret"

/*
commandForm is /dimmi with the text, typed by the user in the channel.
*/
func commandForm(channel, user, text string) []byte {
	return []byte(url.Values{
		"team_id": {installTeam}, "channel_id": {channel}, "channel_name": {"support"}, "user_id": {user},
		"command": {slackdriver.CommandName}, "text": {text}, "response_url": {responseURL},
		"trigger_id": {"trig-cmd"}, "api_app_id": {appID},
	}.Encode())
}

/*
command posts /dimmi with the text to the connection's own address,
signed, and returns what the user sees, empty when nothing is shown.
*/
func (sc *slackCase) command(channel, user, text string) string {
	sc.T.Helper()

	res := sc.signed("/webhooks/slack/commands/"+sc.publicID(), slackSigning, "application/x-www-form-urlencoded",
		commandForm(channel, user, text)).AssertOK()

	return replyText(sc.T, res)
}

/*
replyText reads the text of a command's answer, empty for none.
*/
func replyText(tb testing.TB, res *testkit.Response) string {
	tb.Helper()

	if len(res.Body) == 0 {
		return ""
	}

	var reply struct {
		ResponseType string `json:"response_type"`
		Text         string `json:"text"`
	}
	require.NoError(tb, json.Unmarshal(res.Body, &reply))
	assert.Equal(tb, "ephemeral", reply.ResponseType)

	return reply.Text
}

/*
linkTeammate links the Slack user U0TEAMMATE to the workspace's owner.
*/
func (sc *slackCase) linkTeammate() {
	sc.T.Helper()

	_, err := sc.Operator().Exec(sc.T.Context(),
		"INSERT INTO channel_member_links (workspace_id, channel_connection_id, workspace_member_id, "+
			"external_user_id, source) VALUES ($1, $2, $3, $4, 'manual') ON CONFLICT DO NOTHING",
		sc.Workspace.Workspace.ID, sc.conn.ID, sc.Workspace.Owner.ID,
		slackdriver.UserIdentity(installTeam, "U0TEAMMATE"))
	require.NoError(sc.T, err)
}

/*
companyRoom links the support room to a new company, Globex, with one
person, returning the company's and the person's public ids.
*/
func (sc *slackCase) companyRoom() (string, string) {
	sc.T.Helper()

	owner := sc.ActingAsOwner()
	company := owner.PostJSON("/api/v1/companies", testkit.JSON{"name": "Globex"}).AssertCreated().String("data.id")
	companyID, err := sc.App.IDs.Decode(string(models.PrefixCompany), company)
	require.NoError(sc.T, err)

	_, err = sc.Operator().Exec(sc.T.Context(), "UPDATE channel_rooms SET company_id = $1 WHERE id = $2",
		companyID, sc.room(supportRoom).ID)
	require.NoError(sc.T, err)

	contact := owner.PostJSON("/api/v1/contacts", testkit.JSON{"name": "Ada Lovelace", "email": "ada@globex.test"}).
		AssertCreated().String("data.id")
	owner.PostJSON("/api/v1/contacts/"+contact+"/companies", testkit.JSON{"company_id": company, "default": true}).
		AssertOK()

	return company, contact
}

/*
ticketEntry is what a teammate enters in the ticket form: the type, the
title and the customer, if any.
*/
type ticketEntry struct {
	typeID   string
	title    string
	customer string
}

/*
chosen is a menu's choice as a submitted form carries it.
*/
func chosen(value string) map[string]any {
	option := map[string]any{"selected_option": map[string]any{"value": value}}

	return map[string]any{slackdriver.TicketFormValue: option}
}

/*
typed is a text input's value as a submitted form carries it.
*/
func typed(value string) map[string]any {
	return map[string]any{slackdriver.TicketFormValue: map[string]any{"value": value}}
}

/*
submitTicket sends the ticket form opened in the support room as the
user, with the entry.
*/
func (sc *slackCase) submitTicket(user string, e ticketEntry) {
	sc.T.Helper()

	meta, err := json.Marshal(map[string]string{"channel": supportRoom, "response_url": responseURL})
	require.NoError(sc.T, err)

	values := map[string]any{
		slackdriver.TicketFormType: chosen(e.typeID), slackdriver.TicketFormTitle: typed(e.title),
		slackdriver.TicketFormDescription: typed("Raised from Slack"),
	}
	if e.customer != "" {
		values[slackdriver.TicketFormCustomer] = chosen(e.customer)
	}

	sc.interact(map[string]any{
		"type": "view_submission", "api_app_id": appID, "trigger_id": "trig-" + e.title,
		"team": map[string]any{"id": installTeam}, "user": map[string]any{"id": user, "team_id": installTeam},
		"view": map[string]any{
			"callback_id": slackdriver.TicketFormID, "private_metadata": string(meta),
			"state": map[string]any{"values": values},
		},
	})
}

/*
madeTicket is a ticket the form made, with what the test checks.
*/
type madeTicket struct {
	Kind        string
	Title       string
	Description string
	CompanyID   *ids.UUID
	ContactID   *ids.UUID
	CreatedBy   string
}

/*
madeTickets returns the workspace's tickets, oldest first.
*/
func (sc *slackCase) madeTickets() []madeTicket {
	sc.T.Helper()

	rows, err := sc.Operator().Query(sc.T.Context(),
		"SELECT kind, title, description, company_id, contact_id, created_by_type FROM tickets "+
			"WHERE workspace_id = $1 ORDER BY number", sc.Workspace.Workspace.ID)
	require.NoError(sc.T, err)

	defer rows.Close()

	var out []madeTicket

	for rows.Next() {
		var tk madeTicket
		require.NoError(sc.T, rows.Scan(&tk.Kind, &tk.Title, &tk.Description, &tk.CompanyID, &tk.ContactID,
			&tk.CreatedBy))
		out = append(out, tk)
	}

	return out
}

/*
responses returns the texts posted to the command's response address.
*/
func (sc *slackCase) responses() []string {
	sc.T.Helper()

	var out []string

	for _, call := range sc.slack.called("response_url") {
		var body struct {
			ResponseType string `json:"response_type"`
			Text         string `json:"text"`
		}
		require.NoError(sc.T, json.Unmarshal([]byte(call.Body), &body))
		assert.Equal(sc.T, "ephemeral", body.ResponseType)
		assert.Equal(sc.T, "/commands/T0ACME/1/secret", call.Form.Get("path"))
		out = append(out, body.Text)
	}

	return out
}

func TestSlackCommandHelp(t *testing.T) {
	t.Parallel()

	t.Run("bare /dimmi, help and an unknown word list the commands to anyone", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)

		for _, text := range []string{"", "help", "  HELP  "} {
			answer := sc.command(supportRoom, "U0OTHER", text)
			assert.Contains(t, answer, "`/dimmi ticket <title>`")
			assert.Contains(t, answer, "`/dimmi search <words>`")
			assert.Contains(t, answer, "`/dimmi status`")
			assert.Contains(t, answer, "trydimmi.com/docs/channels/slack/#slash-commands")
		}

		unknown := sc.command(supportRoom, "U0OTHER", "frobnicate <@U0BOT>")
		assert.Contains(t, unknown, "dimmi doesn't know `frobnicate`")
		assert.Contains(t, unknown, "`/dimmi status`")
		assert.Empty(t, sc.slack.called("response_url"))
	})
}

func TestSlackCommandDelivery(t *testing.T) {
	t.Parallel()

	t.Run("a command signed with another secret is refused", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)
		sc.linkTeammate()

		res := sc.signed("/webhooks/slack/commands/"+sc.publicID(), "wrong-secret",
			"application/x-www-form-urlencoded", commandForm(supportRoom, "U0TEAMMATE", "status"))
		res.AssertUnauthorized()
		assert.Empty(t, res.Body)

		sc.Client().Send("POST", "/webhooks/slack/commands/chn_garbage", commandForm(supportRoom, "U0X", "")).
			AssertNotFound()
		sc.signed("/webhooks/slack/commands", slackSigning, "application/x-www-form-urlencoded",
			commandForm(supportRoom, "U0TEAMMATE", "help")).AssertNotFound()
	})

	t.Run("the shared app answers a connected team and tells any other team it is not connected", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)
		*sc.App.Actions.Slack.Channel.Shared = channels.SharedApp{AppID: appID, SigningSecret: "shared-secret"}

		res := sc.signed("/webhooks/slack/commands", "shared-secret", "application/x-www-form-urlencoded",
			commandForm(supportRoom, "U0TEAMMATE", "help")).AssertOK()
		assert.Contains(t, replyText(t, res), "`/dimmi status`")

		other := url.Values{
			"team_id": {"T0NOBODY"}, "channel_id": {"C0X"}, "user_id": {"U0X"}, "command": {"/dimmi"},
			"text": {"status"}, "api_app_id": {appID},
		}
		res = sc.signed("/webhooks/slack/commands", "shared-secret", "application/x-www-form-urlencoded",
			[]byte(other.Encode())).AssertOK()
		assert.Contains(t, replyText(t, res), "isn't connected to this Slack workspace")
	})

	t.Run("a Slack user who is not a linked teammate is asked to connect and sees nothing else", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)
		sc.setRoom(supportRoom, "shared", "every_message")
		sc.deliver(message(supportRoom, "U0CUSTOMER", rootTS, "The export fails"))
		require.Len(t, sc.conversations(), 1)

		for _, text := range []string{"search export", "status", "ticket Export broken"} {
			answer := sc.command(supportRoom, "U0CUSTOMER", text)
			assert.Contains(t, answer, "Connect your Slack account")
			assert.Contains(t, answer, "/d/settings/integrations")
			assert.NotContains(t, answer, "export")
			assert.NotContains(t, answer, "#1")
		}

		assert.Empty(t, sc.slack.called("views.open"))
	})
}

func TestSlackCommandSearch(t *testing.T) {
	t.Parallel()

	t.Run("search lists the conversations and tickets the teammate may see, with links", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)
		sc.setRoom(supportRoom, "shared", "every_message")
		sc.deliver(message(supportRoom, "U0CUSTOMER", rootTS, "The export fails"))
		sc.linkTeammate()
		sc.submitTicket("U0TEAMMATE", ticketEntry{typeID: sc.ticketType("Back-office task"), title: "Export audit"})
		require.Len(t, sc.madeTickets(), 1)

		answer := sc.command(supportRoom, "U0TEAMMATE", "search export")
		assert.Contains(t, answer, "*Conversations*")
		assert.Contains(t, answer, "/d/inbox/all/conv_")
		assert.Contains(t, answer, "Carol · open · unassigned")
		assert.Contains(t, answer, "*Tickets*")
		assert.Contains(t, answer, "/d/inbox/tickets/tkt_")
		assert.Contains(t, answer, "T-1 Export audit>")

		none := sc.command(supportRoom, "U0TEAMMATE", "search zebra")
		assert.Contains(t, none, "Nothing in dimmi matches")

		empty := sc.command(supportRoom, "U0TEAMMATE", "search")
		assert.Contains(t, empty, "/dimmi search refund")
	})
}

func TestSlackCommandStatus(t *testing.T) {
	t.Parallel()

	t.Run("status sums up a watched channel: its company, open conversations and tickets", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)
		sc.setRoom(supportRoom, "shared", "every_message")
		sc.companyRoom()
		sc.deliver(message(supportRoom, "U0CUSTOMER", rootTS, "The export fails"))
		sc.linkTeammate()

		answer := sc.command(supportRoom, "U0TEAMMATE", "status")
		assert.Contains(t, answer, "customer channel")
		assert.Contains(t, answer, "Customer: *Globex*")
		assert.Contains(t, answer, "*Open conversations*")
		assert.Contains(t, answer, "/d/inbox/all/conv_")
		assert.Contains(t, answer, "unassigned")
		assert.Contains(t, answer, "No open tickets.")
	})

	t.Run("status in a channel dimmi does not watch says so", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)
		sc.linkTeammate()

		answer := sc.command("C0NOTWATCHED", "U0TEAMMATE", "status")
		assert.Contains(t, answer, "dimmi isn't watching this channel")
	})
}

func TestSlackCommandTicket(t *testing.T) {
	t.Parallel()

	t.Run("ticket opens the form at once with the title and the channel's company", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)
		sc.setRoom(supportRoom, "shared", "every_message")
		sc.companyRoom()
		sc.linkTeammate()

		assert.Empty(t, sc.command(supportRoom, "U0TEAMMATE", "ticket Printer on fire"))

		opened := sc.slack.called("views.open")
		require.Len(t, opened, 1)
		sent := opened[0].Form.Get("trigger_id") + opened[0].Form.Get("view") + opened[0].Body
		assert.Contains(t, sent, "trig-cmd")
		assert.Contains(t, sent, slackdriver.TicketFormID)
		assert.Contains(t, sent, "Printer on fire")
		assert.Contains(t, sent, "Globex")
		assert.Contains(t, sent, "Ada Lovelace")
		assert.Contains(t, sent, "Question (customer)")
		assert.Contains(t, sent, "Back-office task (back-office)")
	})

	t.Run("without a company the form offers no customer types", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)
		sc.linkTeammate()

		assert.Empty(t, sc.command("C0NOTWATCHED", "U0TEAMMATE", "ticket"))

		opened := sc.slack.called("views.open")
		require.Len(t, opened, 1)
		sent := opened[0].Form.Get("view") + opened[0].Body
		assert.NotContains(t, sent, "(customer)")
		assert.Contains(t, sent, "Back-office task (back-office)")
	})

	t.Run("a failure to open the form asks to try again", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)
		sc.linkTeammate()
		sc.slack.answer("views.open", slackAnswer{status: 200, body: refused("expired_trigger_id")})

		assert.Contains(t, sc.command(supportRoom, "U0TEAMMATE", "ticket Late"), "Try again in a moment")
	})

	t.Run("sending the form makes the ticket as the teammate and links it back", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)
		sc.setRoom(supportRoom, "shared", "every_message")
		company, contact := sc.companyRoom()
		sc.linkTeammate()
		companyID, err := sc.App.IDs.Decode(string(models.PrefixCompany), company)
		require.NoError(t, err)
		contactID, err := sc.App.IDs.Decode(string(models.PrefixContact), contact)
		require.NoError(t, err)

		backOffice, question := sc.ticketType("Back-office task"), sc.ticketType("Question")
		sc.submitTicket("U0TEAMMATE", ticketEntry{typeID: backOffice, title: "Refund the March invoice"})
		sc.submitTicket("U0TEAMMATE", ticketEntry{typeID: question, title: "Printer on fire", customer: contact})

		made := sc.madeTickets()
		require.Len(t, made, 2)
		assert.Equal(t, "back_office", made[0].Kind)
		assert.Equal(t, "Refund the March invoice", made[0].Title)
		assert.Equal(t, "Raised from Slack", made[0].Description)
		assert.Equal(t, &companyID, made[0].CompanyID)
		assert.Equal(t, "member", made[0].CreatedBy)
		assert.Equal(t, "customer", made[1].Kind)
		assert.Equal(t, &contactID, made[1].ContactID)

		said := sc.responses()
		require.Len(t, said, 2)
		assert.Contains(t, said[0], "Made ticket <")
		assert.Contains(t, said[0], "/d/inbox/tickets/tkt_")
		assert.Contains(t, said[0], "T-1 Refund the March invoice")
		assert.Contains(t, said[1], "T-2 Printer on fire")
	})

	t.Run("a customer ticket without a customer, or someone else's, is refused with the reason", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)
		sc.setRoom(supportRoom, "shared", "every_message")
		sc.companyRoom()
		sc.linkTeammate()
		stranger := sc.ActingAsOwner().PostJSON("/api/v1/contacts", testkit.JSON{"name": "Eve"}).AssertCreated().
			String("data.id")

		question := sc.ticketType("Question")
		sc.submitTicket("U0TEAMMATE", ticketEntry{typeID: question, title: "No customer"})
		sc.submitTicket("U0TEAMMATE", ticketEntry{typeID: question, title: "Wrong customer", customer: stranger})

		assert.Empty(t, sc.madeTickets())
		said := sc.responses()
		require.Len(t, said, 2)
		assert.Contains(t, said[0], "The ticket wasn't made: A customer ticket needs a contact")
		assert.Contains(t, said[1], "isn't one of this channel's company")
	})

	t.Run("a form sent by a Slack user who is not linked makes nothing", func(t *testing.T) {
		t.Parallel()
		sc := connectedCase(t)

		sc.submitTicket("U0OTHER", ticketEntry{typeID: sc.ticketType("Back-office task"), title: "Sneaky"})

		assert.Empty(t, sc.madeTickets())
		said := sc.responses()
		require.Len(t, said, 1)
		assert.Contains(t, said[0], "Connect your Slack account")
	})
}
