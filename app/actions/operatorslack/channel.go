/*
|--------------------------------------------------------------------------
| Operator's Channel
|--------------------------------------------------------------------------
|
| An admin can pick one public Slack channel, such as #ask-dimmi, where
| Operator answers anyone on the team without a mention: every new
| message in it, and follow-ups in the threads it answers. A Slack user
| counts as a teammate when they are linked or when their Slack email is
| a member's verified address; anyone else is told, only to them, that
| Operator answers the team. Each still gets answers as themselves, with
| only what they may see.
|
| The channel is for the team alone. A channel shared with another
| organization or across an Enterprise Grid, a private one and a room
| customers write in are refused when picked; one that is later shared
| stops being Operator's, and a room that turns into a customer room
| stops getting answers. Answers there show to the asker alone, and
| someone who is not a teammate is told so at most once an hour. The
| app joins the channel once it is saved as Operator's, so the room it
| makes on joining is internal from the start.
|
*/

package operatorslack

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/fault"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/tenancy"

	"github.com/dimmihq/dimmi/app/actions/slackteam"
	"github.com/dimmihq/dimmi/app/auth/authz"
	slackdriver "github.com/dimmihq/dimmi/app/drivers/channel/slack"
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/models"
)

/*
OnChannelMessage answers a message in Operator's channel: each new one,
and a follow-up in a thread Operator already answers. A message that
mentions the app is OnMention's, since Slack sends that too.
*/
func (o *Operator) OnChannelMessage(ctx context.Context, in Asked) (bool, error) {
	if !fromPerson(in) || in.Connection.IntegrationInstallationID == nil {
		return false, nil
	}

	ctx = tenancy.With(ctx, in.Connection.WorkspaceID.String())

	on, err := o.enabled(ctx, in.Connection.WorkspaceID)
	if err != nil || !on {
		return false, err
	}

	open, err := o.inOperatorChannel(ctx, in)
	if err != nil || !open {
		return false, err
	}

	if strings.Contains(in.Event.Text, "<@"+botUser(in.Connection)+">") {
		return true, nil
	}

	if in.Event.ThreadTS != "" && in.Event.ThreadTS != in.Event.TS {
		ongoing, err := o.hasThread(ctx, in)
		if err != nil || !ongoing {
			return true, err
		}
	}

	return true, o.answerAnyTeammate(ctx, in)
}

/*
answerAnyTeammate answers whoever wrote when they are a teammate, and
tells anyone else that Operator answers the team, once an hour at most.
*/
func (o *Operator) answerAnyTeammate(ctx context.Context, in Asked) error {
	who, found, err := o.teammate(ctx, in)
	if err != nil {
		return err
	}

	if found {
		return o.answer(ctx, in, who)
	}

	if o.toldRecently(ctx, in) {
		return nil
	}

	o.whisper(ctx, in, "Operator answers the team's dimmi teammates here. "+
		slackteam.ConnectText(o.AppURL, "ask Operator"))

	return nil
}

/*
toldWithin is how long someone who is not a teammate is told only once
per channel that Operator is not for them.
*/
const toldWithin = time.Hour

/*
toldRecently reports whether the Slack user was already told in the
channel within the hour, and notes that they are told now.
*/
func (o *Operator) toldRecently(ctx context.Context, in Asked) bool {
	if o.Cache == nil {
		return false
	}

	key := "operator:slack:told:" + in.Connection.WorkspaceID.String() + ":" + in.Event.ChannelID() + ":" +
		in.Event.User

	added, err := o.Cache.Add(ctx, key, []byte("1"), toldWithin)

	return err == nil && !added
}

/*
inOperatorChannel reports whether the message was written in the
workspace's Operator channel on its installation, and not in a room
customers write in. A channel that another organization can read now
stops being Operator's.
*/
func (o *Operator) inOperatorChannel(ctx context.Context, in Asked) (bool, error) {
	installation := in.Connection.IntegrationInstallationID
	if installation == nil {
		return false, nil
	}

	err := o.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		_, err := models.New(tx).FindOperatorSlackChannelOf(ctx, models.FindOperatorSlackChannelOfParams{
			WorkspaceID: in.Connection.WorkspaceID, IntegrationInstallationID: *installation,
			SlackChannel: in.Event.ChannelID(),
		})

		return err
	})
	if errors.Is(err, database.ErrNotFound) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("find operator channel: %w", err)
	}

	room, watched, err := o.room(ctx, in)
	if err != nil {
		return false, err
	}

	if watched {
		return room.Mode == string(enums.RoomModeInternal) && !room.IsSharedExternal, nil
	}

	return o.teamOnly(ctx, in)
}

/*
teamOnly asks Slack whether the channel is still the team's alone, and
stops Operator answering in it once it is not.
*/
func (o *Operator) teamOnly(ctx context.Context, in Asked) (bool, error) {
	api, err := o.Bot(ctx, in.Connection)
	if err != nil {
		return false, err
	}

	channel, err := api.Channel(ctx, in.Event.ChannelID())
	if err != nil {
		return false, fmt.Errorf("read slack channel: %w", err)
	}

	if !channel.IsPrivate && !channel.IsExtShared && !channel.IsOrgShared {
		return true, nil
	}

	return false, o.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		_, err := models.New(tx).DeleteOperatorSlackChannelOf(ctx, models.DeleteOperatorSlackChannelOfParams{
			WorkspaceID: in.Connection.WorkspaceID, IntegrationInstallationID: *in.Connection.IntegrationInstallationID,
			SlackChannel: in.Event.ChannelID(),
		})

		return err
	})
}

/*
The ways picking Operator's channel fails.
*/
var (
	ErrChannelNotFound = fault.New(fault.Invalid, "slack_channel_not_found",
		"That Slack channel no longer exists or was archived.")
	ErrChannelNotTeam = fault.New(fault.Invalid, "slack_channel_not_team",
		"Pick a public channel only your team is in, not a private or shared one.")
	ErrChannelCustomers = fault.New(fault.Invalid, "slack_channel_customer_room",
		"Customers write in that channel. Pick another one, or make the room internal first.")
	ErrSlackUnavailable = fault.New(fault.Conflict, "slack_unavailable",
		"The Slack installation must be reconnected first.")
)

/*
SlackTokens opens an installation's bot token.
*/
type SlackTokens interface {
	/*
		Bot returns the token acting as the app on the installation.
	*/
	Bot(ctx context.Context, installationID ids.UUID) (string, error)
}

/*
Channels keeps the workspace's Operator channel. Tokens and API open
Slack through an installation.
*/
type Channels struct {
	DB     *database.DB
	Clock  clock.Clock
	Tokens SlackTokens
	API    func(token string) *slackdriver.API
}

/*
ChannelInput is the Slack channel to make Operator's, on the
installation.
*/
type ChannelInput struct {
	InstallationID ids.UUID
	ChannelID      string
}

/*
Show returns the workspace's Operator channel, reporting false when it
has none.
*/
func (c *Channels) Show(ctx context.Context, m authz.Membership) (models.OperatorSlackChannel, bool, error) {
	var row models.OperatorSlackChannel

	err := c.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		var err error
		row, err = models.New(tx).FindOperatorSlackChannel(ctx, m.Workspace.ID)

		return err
	})
	if errors.Is(err, database.ErrNotFound) {
		return row, false, nil
	}

	if err != nil {
		return row, false, fmt.Errorf("find operator channel: %w", err)
	}

	return row, true, nil
}

/*
Save makes the channel Operator's, then joins it, so the room joining makes
is internal from the start; a failed join puts the previous one back.
*/
func (c *Channels) Save(ctx context.Context, m authz.Membership, in ChannelInput) (models.OperatorSlackChannel, error) {
	if !m.Can("ai_agent:manage") {
		return models.OperatorSlackChannel{}, exceptions.ErrForbidden
	}

	api, err := c.api(ctx, m.Workspace.ID, in.InstallationID)
	if err != nil {
		return models.OperatorSlackChannel{}, err
	}

	channel, err := c.pick(ctx, api, m.Workspace.ID, in)
	if err != nil {
		return models.OperatorSlackChannel{}, err
	}

	previous, had, err := c.Show(ctx, m)
	if err != nil {
		return models.OperatorSlackChannel{}, err
	}

	row, err := c.record(ctx, models.SaveOperatorSlackChannelParams{
		WorkspaceID: m.Workspace.ID, IntegrationInstallationID: in.InstallationID, SlackChannel: channel.ID,
		SlackChannelName: channel.Name, Now: c.Clock.Now(),
	})
	if err != nil {
		return row, err
	}

	if _, err := api.Join(ctx, channel.ID); err != nil {
		if had {
			_, _ = c.record(ctx, models.SaveOperatorSlackChannelParams{
				WorkspaceID: previous.WorkspaceID, IntegrationInstallationID: previous.IntegrationInstallationID,
				SlackChannel: previous.SlackChannel, SlackChannelName: previous.SlackChannelName, Now: c.Clock.Now(),
			})
		} else {
			_ = c.Clear(ctx, m)
		}

		return models.OperatorSlackChannel{}, fmt.Errorf("join slack channel: %w", err)
	}

	return row, nil
}

/*
record keeps the workspace's Operator channel.
*/
func (c *Channels) record(ctx context.Context, p models.SaveOperatorSlackChannelParams,
) (models.OperatorSlackChannel, error) {
	var row models.OperatorSlackChannel

	err := c.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		var err error
		row, err = models.New(tx).SaveOperatorSlackChannel(ctx, p)

		return err
	})
	if err != nil {
		return row, fmt.Errorf("save operator channel: %w", err)
	}

	return row, nil
}

/*
Clear stops Operator answering in its channel. The app stays in it.
*/
func (c *Channels) Clear(ctx context.Context, m authz.Membership) error {
	if !m.Can("ai_agent:manage") {
		return exceptions.ErrForbidden
	}

	return c.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		_, err := models.New(tx).DeleteOperatorSlackChannel(ctx, m.Workspace.ID)

		return err
	})
}

/*
pick finds the channel in Slack and refuses one that is not the team's
alone.
*/
func (c *Channels) pick(ctx context.Context, api *slackdriver.API, ws ids.UUID, in ChannelInput,
) (slackdriver.Channel, error) {
	channel, err := api.Channel(ctx, in.ChannelID)
	if slackdriver.Code(err) == slackdriver.CodeChannelGone || (err == nil && channel.IsArchived) {
		return channel, ErrChannelNotFound
	}

	if err != nil {
		return channel, fmt.Errorf("find slack channel: %w", err)
	}

	if channel.IsPrivate || channel.IsExtShared || channel.IsOrgShared || channel.IsIM {
		return channel, ErrChannelNotTeam
	}

	customers, err := c.customerRoom(ctx, ws, in)
	if err != nil {
		return channel, err
	}

	if customers {
		return channel, ErrChannelCustomers
	}

	return channel, nil
}

/*
customerRoom reports whether the channel is a room customers write in
on the installation's channel connection.
*/
func (c *Channels) customerRoom(ctx context.Context, ws ids.UUID, in ChannelInput) (bool, error) {
	var room models.ChannelRoom

	err := c.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		q := models.New(tx)

		conn, err := q.FindInstallationChannelConnection(ctx, models.FindInstallationChannelConnectionParams{
			WorkspaceID: ws, IntegrationInstallationID: &in.InstallationID,
		})
		if err != nil {
			return err
		}

		room, err = q.FindChannelRoomByExternalID(ctx, models.FindChannelRoomByExternalIDParams{
			WorkspaceID: ws, ChannelConnectionID: conn.ID, ExternalID: in.ChannelID,
		})

		return err
	})
	if errors.Is(err, database.ErrNotFound) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("find room: %w", err)
	}

	return room.Mode != string(enums.RoomModeInternal), nil
}

/*
api opens Slack through the workspace's working Slack installation.
*/
func (c *Channels) api(ctx context.Context, ws, installation ids.UUID) (*slackdriver.API, error) {
	var row models.IntegrationInstallation

	err := c.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		var err error
		row, err = models.New(tx).FindIntegrationInstallation(ctx, models.FindIntegrationInstallationParams{
			WorkspaceID: ws, ID: installation,
		})

		return err
	})
	if errors.Is(err, database.ErrNotFound) || (err == nil && row.Provider != slackdriver.Type) {
		return nil, exceptions.ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("find installation: %w", err)
	}

	token, err := c.Tokens.Bot(ctx, installation)
	if err != nil || row.Status != "active" {
		return nil, ErrSlackUnavailable
	}

	return c.API(token), nil
}
