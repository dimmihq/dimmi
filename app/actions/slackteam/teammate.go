/*
|--------------------------------------------------------------------------
| Slack Teammates
|--------------------------------------------------------------------------
|
| Whatever a teammate does from Slack, a button on an alert or a question
| to Operator, runs as their own membership: their role, the custom role
| that narrows it and the conversations they may see, exactly as in the
| app. Only a Slack user linked to an active member counts; anyone else
| is told how to connect their account, and nothing runs. On a channel
| connection a teammate is linked on the connection; on an installation
| made without channels, by the Slack account they connected to it. Where
| Operator answers the whole team, a Slack user of the installation's own
| team whose Slack email is a member's verified address counts too.
|
*/

package slackteam

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/auth/authz"
	slackdriver "github.com/dimmihq/dimmi/app/drivers/channel/slack"
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/models"
)

/*
ConnectPath is the settings page where a teammate connects their Slack
account.
*/
const ConnectPath = "/d/settings/integrations"

/*
ConnectText asks a Slack user who is not linked to connect their
account, linking the settings at the install's address.
*/
func ConnectText(appURL, doing string) string {
	link := slackdriver.LinkText(strings.TrimRight(appURL, "/")+ConnectPath, "Connect your Slack account")

	return link + " in dimmi to " + doing + "."
}

/*
Teammate is a linked teammate acting from Slack: their membership and
their name.
*/
type Teammate struct {
	Membership authz.Membership
	Name       string
}

/*
User is a Slack user: their home team and their id.
*/
type User struct {
	TeamID string
	UserID string
}

/*
Linked returns the active teammate the Slack user is linked to on the
connection, or on the installation for one made without channels,
reporting false when they are not linked. The context carries the
connection's workspace.
*/
func Linked(ctx context.Context, db *database.DB, conn models.ChannelConnection, user User) (Teammate, bool, error) {
	if conn.ID == ids.Nil() {
		return granted(ctx, db, conn, user)
	}

	var (
		t      Teammate
		linked bool
	)

	err := db.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		q := models.New(tx)

		link, err := q.FindChannelMemberLink(ctx, models.FindChannelMemberLinkParams{
			WorkspaceID: conn.WorkspaceID, ChannelConnectionID: conn.ID,
			ExternalUserID: slackdriver.UserIdentity(user.TeamID, user.UserID),
		})
		if errors.Is(err, database.ErrNotFound) {
			return nil
		}

		if err != nil {
			return fmt.Errorf("find member link: %w", err)
		}

		t.Name = link.MemberName
		t.Membership, linked, err = Membership(ctx, q, conn.WorkspaceID, link.WorkspaceMemberID)

		return err
	})

	return t, linked, err
}

/*
granted returns the active teammate who connected the Slack user's own
account to the installation, reporting false for anyone else.
*/
func granted(ctx context.Context, db *database.DB, conn models.ChannelConnection, user User) (Teammate, bool, error) {
	var (
		t      Teammate
		linked bool
	)

	if conn.IntegrationInstallationID == nil || user.TeamID != TeamOf(conn) {
		return t, false, nil
	}

	err := db.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		q := models.New(tx)

		found, err := q.FindIntegrationGrantMember(ctx, models.FindIntegrationGrantMemberParams{
			WorkspaceID: conn.WorkspaceID, IntegrationInstallationID: *conn.IntegrationInstallationID,
			ExternalUserID: user.UserID,
		})
		if errors.Is(err, database.ErrNotFound) {
			return nil
		}

		if err != nil {
			return fmt.Errorf("find member grant: %w", err)
		}

		t.Name = found.MemberName
		t.Membership, linked, err = Membership(ctx, q, conn.WorkspaceID, found.MemberID)

		return err
	})

	return t, linked, err
}

/*
ByEmail returns the active teammate whose verified sign-in address is
the Slack user's email, reporting false for a bot, a guest, someone of
another Slack team and anyone whose email is no member's. Slack verifies
the emails of its own team's people, so a match proves who they are.
*/
func ByEmail(ctx context.Context, db *database.DB, conn models.ChannelConnection, user slackdriver.User,
) (Teammate, bool, error) {
	var (
		t     Teammate
		found bool
	)

	if user.Email == "" || user.IsBot || user.Deleted || user.Guest() || user.TeamID != TeamOf(conn) {
		return t, false, nil
	}

	err := db.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		q := models.New(tx)

		member, err := q.FindActiveMemberByVerifiedEmail(ctx, models.FindActiveMemberByVerifiedEmailParams{
			WorkspaceID: conn.WorkspaceID, Email: user.Email,
		})
		if errors.Is(err, database.ErrNotFound) {
			return nil
		}

		if err != nil {
			return fmt.Errorf("find member by email: %w", err)
		}

		t.Name = member.Name
		t.Membership, found, err = Membership(ctx, q, conn.WorkspaceID, member.ID)

		return err
	})

	return t, found, err
}

/*
Membership returns the active member's membership of the workspace with
their effective permissions and conversation access, reporting false
for a member who is no longer active.
*/
func Membership(ctx context.Context, q *models.Queries, ws, memberID ids.UUID) (authz.Membership, bool, error) {
	w, err := q.FindWorkspace(ctx, ws)
	if err != nil {
		return authz.Membership{}, false, fmt.Errorf("find workspace: %w", err)
	}

	member, err := q.FindWorkspaceMember(ctx, models.FindWorkspaceMemberParams{WorkspaceID: ws, ID: memberID})
	if errors.Is(err, database.ErrNotFound) {
		return authz.Membership{}, false, nil
	}

	if err != nil {
		return authz.Membership{}, false, fmt.Errorf("find member: %w", err)
	}

	if member.Status != string(enums.MemberStatusActive) || w.DeletedAt != nil || w.SuspendedAt != nil {
		return authz.Membership{}, false, nil
	}

	custom, err := q.CustomPermissions(ctx, member)
	if err != nil {
		return authz.Membership{}, false, fmt.Errorf("load custom role: %w", err)
	}

	m := authz.NewMembership(w, member, authz.HeldPermissions(enums.Role(member.Role), custom))

	if m.AccessTeams, err = authz.LoadAccessTeams(ctx, q, member); err != nil {
		return m, false, fmt.Errorf("load access teams: %w", err)
	}

	if m.HiddenInboxes, err = authz.LoadHiddenInboxes(ctx, q, member); err != nil {
		return m, false, fmt.Errorf("load hidden inboxes: %w", err)
	}

	return m, true, nil
}

/*
TeamOf is the Slack team a user acting on the connection belongs to:
the one Slack named, else the connection's own.
*/
func TeamOf(conn models.ChannelConnection, named ...string) string {
	for _, team := range named {
		if team != "" {
			return team
		}
	}

	var facts struct {
		TeamID string `json:"team_id"`
	}

	_ = json.Unmarshal(conn.Config, &facts)

	return facts.TeamID
}
