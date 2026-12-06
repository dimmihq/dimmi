/*
|--------------------------------------------------------------------------
| Operator's App Home
|--------------------------------------------------------------------------
|
| On an installation made without channels, the app's home tab is
| Operator's: what it is and where to ask it, then the open
| conversations the teammate holds, each a link into the inbox. Someone
| who is not a teammate yet is shown how to connect instead. A channel
| connection draws its own home tab, so this one leaves those alone.
|
*/

package operatorslack

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/tenancy"

	"github.com/dimmihq/dimmi/app/actions/slackteam"
	slackdriver "github.com/dimmihq/dimmi/app/drivers/channel/slack"
	"github.com/dimmihq/dimmi/app/models"
)

/*
homeItems is how many conversations the home tab lists.
*/
const homeItems = 10

/*
OnHome draws Operator's home tab for the Slack user who opened it, on an
installation made without channels.
*/
func (o *Operator) OnHome(ctx context.Context, in Asked) (bool, error) {
	if in.connected() || in.Event.Tab != "home" || in.Event.User == "" {
		return false, nil
	}

	ctx = tenancy.With(ctx, in.Connection.WorkspaceID.String())

	who, found, err := o.teammate(ctx, in)
	if err != nil {
		return true, err
	}

	var asker *slackteam.Teammate
	if found {
		asker = &who
	}

	home, err := o.home(ctx, in, asker)
	if err != nil {
		return true, err
	}

	api, err := o.Bot(ctx, in.Connection)
	if err != nil {
		return true, err
	}

	return true, api.PublishHome(ctx, in.Event.User, home)
}

/*
home is the home tab of a teammate, or of someone who still has to
connect, without one.
*/
func (o *Operator) home(ctx context.Context, in Asked, who *slackteam.Teammate) (slackdriver.Home, error) {
	intro := []string{
		"*Operator* is your dimmi teammate in Slack. Send it a message here, or open it from " +
			"the agent sidebar on paid Slack plans.",
	}

	if channel, ok, err := o.channelOf(ctx, in); err != nil {
		return slackdriver.Home{}, err
	} else if ok {
		intro = append(intro, "Anyone on the team can also ask it in <#"+channel+">.")
	}

	intro = append(intro, "_"+Disclaimer+"_")

	if who == nil {
		return slackdriver.Home{
			Intro: intro, Heading: "Connect your account", Empty: slackteam.ConnectText(o.AppURL, "talk with Operator"),
		}, nil
	}

	items, err := o.assignedTo(ctx, *who)
	if err != nil {
		return slackdriver.Home{}, err
	}

	home := slackdriver.TeammateHome(items)
	home.Intro = intro

	return home, nil
}

/*
channelOf returns the workspace's Operator channel when it is on this
installation.
*/
func (o *Operator) channelOf(ctx context.Context, in Asked) (string, bool, error) {
	var row models.OperatorSlackChannel

	err := o.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		var err error
		row, err = models.New(tx).FindOperatorSlackChannel(ctx, in.Connection.WorkspaceID)

		return err
	})
	if errors.Is(err, database.ErrNotFound) {
		return "", false, nil
	}

	if err != nil {
		return "", false, fmt.Errorf("find operator channel: %w", err)
	}

	installation := in.Connection.IntegrationInstallationID

	return row.SlackChannel, installation != nil && *installation == row.IntegrationInstallationID, nil
}

/*
assignedTo lists the open conversations the teammate holds, each a link
into the inbox.
*/
func (o *Operator) assignedTo(ctx context.Context, who slackteam.Teammate) ([]slackdriver.HomeItem, error) {
	var convs []models.Conversation

	member := who.Membership.Member.ID

	err := o.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		var err error
		convs, err = models.New(tx).ListMemberOpenConversations(ctx, models.ListMemberOpenConversationsParams{
			WorkspaceID: who.Membership.Workspace.ID, MemberID: &member, RowLimit: homeItems,
		})

		return err
	})
	if err != nil {
		return nil, fmt.Errorf("list assigned conversations: %w", err)
	}

	items := make([]slackdriver.HomeItem, 0, len(convs))
	for _, conv := range convs {
		items = append(items, slackdriver.HomeItem{
			Title: titleOf(conv), Status: conv.Status, Link: o.inboxLink(conv.ID), LinkLabel: "Open in dimmi",
		})
	}

	return items, nil
}

/*
titleOf is a conversation's subject, or its number without one.
*/
func titleOf(conv models.Conversation) string {
	if conv.Subject != nil && *conv.Subject != "" {
		return *conv.Subject
	}

	return fmt.Sprintf("#%d", conv.Number)
}

/*
inboxLink is the conversation in the inbox at the install's address.
*/
func (o *Operator) inboxLink(id ids.UUID) string {
	return strings.TrimRight(o.AppURL, "/") + "/d/inbox/all/" + models.PublicID(models.PrefixConversation, id)
}
