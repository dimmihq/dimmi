package channels_test

import (
	"encoding/json"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/testkit"

	slackdriver "github.com/dimmihq/dimmi/app/drivers/channel/slack"
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/models"
	"github.com/dimmihq/dimmi/database/factories"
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
commandLater posts /dimmi with the text, checks Slack is answered with
nothing at once, and returns what is later posted to the command's
response address.
*/
func (sc *slackCase) commandLater(channel, user, text string) string {
	sc.T.Helper()

	before := len(sc.slack.called("response_url"))
	assert.Empty(sc.T, sc.command(channel, user, text))

	require.Eventually(sc.T, func() bool { return len(sc.slack.called("response_url")) > before },
		10*time.Second, 10*time.Millisecond)

	return sc.responses()[before]
}

/*
linkTeammate links the Slack user U0TEAMMATE to the workspace's owner.
*/
func (sc *slackCase) linkTeammate() {
	sc.T.Helper()

	sc.linkMember(sc.Workspace.Owner.ID, "U0TEAMMATE")
}

/*
linkMember links the Slack user to the workspace member.
*/
func (sc *slackCase) linkMember(member ids.UUID, user string) {
	sc.T.Helper()

	_, err := sc.Operator().Exec(sc.T.Context(),
		"INSERT INTO channel_member_links (workspace_id, channel_connection_id, workspace_member_id, "+
			"external_user_id, source) VALUES ($1, $2, $3, $4, 'manual') ON CONFLICT DO NOTHING",
		sc.Workspace.Workspace.ID, sc.conn.ID, member, slackdriver.UserIdentity(installTeam, user))
	require.NoError(sc.T, err)
}

/*
linkNoContacts links the Slack user U0NARROW to a new member whose role
works tickets and conversations but may not read contacts.
*/
func (sc *slackCase) linkNoContacts() {
	sc.T.Helper()

	ctx, ws := sc.T.Context(), sc.Workspace.Workspace
	member, err := factories.Member(ctx, sc.App, factories.Membership{
		Workspace: ws, User: sc.CreateUser(), Role: enums.RoleMember,
	})
	require.NoError(sc.T, err)

	narrow, err := factories.Role(ctx, sc.App, factories.RoleOf{
		Workspace: ws, Name: testkit.UniqueName("role"), BaseRole: enums.RoleMember,
		Permissions: []string{"members:read", "conversations:read", "tickets:read", "tickets:write"},
	})
	require.NoError(sc.T, err)

	member, err = factories.WithCustomRole(ctx, sc.App, member, narrow)
	require.NoError(sc.T, err)

	sc.linkMember(member.ID, "U0NARROW")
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

/*
filledForm waits for the ticket form's placeholder to be filled in and
returns what was sent to fill it.
*/
func (sc *slackCase) filledForm() string {
	sc.T.Helper()
	require.Eventually(sc.T, func() bool { return len(sc.slack.called("views.update")) > 0 },
		10*time.Second, 20*time.Millisecond)

	filled := sc.slack.called("views.update")[0]

	return filled.Form.Get("view_id") + filled.Form.Get("view") + filled.Body
}
