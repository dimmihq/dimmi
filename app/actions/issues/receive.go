/*
|--------------------------------------------------------------------------
| Deliveries From Tools
|--------------------------------------------------------------------------
|
| A tool's delivery is checked before anything reads it: Linear with the
| app's webhook secret, Jira with the app's client secret, GitHub with
| the install's webhook secret, and the key-connected tools with the
| secret of the endpoint the workspace pasted, found through the
| installation the address names. Then each event goes where it
| belongs: an issue's news to every link of it, in whichever workspace;
| a comment to the tickets as a note; a deployment to the issues it
| ships; a merged pull request to whoever listens for merges. A new
| incident in an incident tool reaches only the tickets a teammate
| already linked to it: nothing is opened in dimmi on its own.
|
*/

package issues

import (
	"context"
	"fmt"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/fault"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/tenancy"

	"github.com/dimmihq/dimmi/app/integrations/trackers"
	"github.com/dimmihq/dimmi/app/models"
)

/*
Failures of a delivery.
*/
var (
	ErrUnsigned = fault.New(fault.Unauthenticated, "webhook_signature_invalid",
		"The delivery's signature does not match.")
	ErrUnknownTool = fault.New(fault.NotFound, "webhook_unknown", "Nothing receives deliveries here.")
)

/*
Delivery is what a tool sent: its provider, the installation its
address names, nil for an app-wide address, and the signed request.
*/
type Delivery struct {
	Provider       string
	InstallationID *ids.UUID
	Signed         trackers.Signed
}

/*
Receive checks a delivery and applies each event in it.
*/
func (s *Issues) Receive(ctx context.Context, d Delivery) error {
	tracker, ok := s.Trackers.Get(d.Provider)
	if !ok {
		return ErrUnknownTool
	}

	row, err := s.addressed(ctx, d)
	if err != nil {
		return err
	}

	secret, err := s.secretFor(ctx, tracker, row)
	if err != nil {
		return err
	}

	if err := tracker.Verify(d.Signed, secret, s.Clock.Now()); err != nil {
		return ErrUnsigned
	}

	events, err := tracker.Parse(d.Signed.Body)
	if err != nil {
		return fmt.Errorf("read delivery: %w", err)
	}

	for _, e := range events {
		if err := s.route(ctx, d.Provider, row, e); err != nil {
			return err
		}
	}

	return nil
}

/*
addressed reads the installation a delivery's address names, nil for
an app-wide address. An address naming nothing of the tool leads
nowhere.
*/
func (s *Issues) addressed(ctx context.Context, d Delivery) (*models.IntegrationInstallation, error) {
	if d.InstallationID == nil {
		p, _ := s.Registry.Provider(d.Provider)
		if p.Key {
			return nil, ErrUnknownTool
		}

		return nil, nil
	}

	var owner models.InstallationOwnerRow

	err := s.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		var err error
		owner, err = models.New(tx).InstallationOwner(ctx, *d.InstallationID)

		return err
	})
	if err != nil || owner.Provider != d.Provider || owner.Status == "disconnected" {
		return nil, ErrUnknownTool
	}

	var row models.IntegrationInstallation

	err = s.inWorkspace(ctx, owner.WorkspaceID, func(ctx context.Context, q *models.Queries) error {
		row, err = q.FindIntegrationInstallation(ctx, models.FindIntegrationInstallationParams{
			WorkspaceID: owner.WorkspaceID, ID: *d.InstallationID,
		})

		return err
	})
	if err != nil {
		return nil, ErrUnknownTool
	}

	return &row, nil
}

/*
secretFor returns the secret the delivery must be signed with: the
app-wide secret the tracker holds, or the installation's own.
*/
func (s *Issues) secretFor(ctx context.Context, tracker trackers.Tracker, row *models.IntegrationInstallation,
) (string, error) {
	if secret := tracker.Webhook().Secret; secret != "" {
		return secret, nil
	}

	if row == nil {
		return "", ErrUnsigned
	}

	secret, err := s.Tokens.SigningSecret(tenancy.With(ctx, row.WorkspaceID.String()), row.ID)
	if err != nil || secret == "" {
		return "", ErrUnsigned
	}

	return secret, nil
}

/*
route applies one event.
*/
func (s *Issues) route(ctx context.Context, provider string, row *models.IntegrationInstallation, e trackers.Event,
) error {
	if e.Kind == trackers.EventMerge {
		if row == nil || s.Merged == nil {
			return nil
		}

		return s.Merged(ctx, *row, e)
	}

	if e.Kind == trackers.EventDeployment {
		if row == nil {
			return nil
		}

		return s.deployed(ctx, *row, e)
	}

	links, err := s.linksOf(ctx, provider, row, e.ExternalID)
	if err != nil {
		return err
	}

	for _, l := range links {
		if err := s.apply(ctx, l, e); err != nil {
			return err
		}
	}

	return nil
}

/*
apply applies one event to one link.
*/
func (s *Issues) apply(ctx context.Context, l models.TicketIssuesByExternalIDRow, e trackers.Event) error {
	switch e.Kind {
	case trackers.EventIssue, trackers.EventIncident:
		if e.Issue == nil {
			return nil
		}

		return s.applyIssue(ctx, l.WorkspaceID, l.ID, *e.Issue)
	case trackers.EventComment, trackers.EventUpdate:
		return s.commentOn(ctx, l.WorkspaceID, l.ID, e)
	}

	return nil
}

/*
linksOf finds every link to the tool's issue, only the addressed
workspace's when the address names an installation.
*/
func (s *Issues) linksOf(ctx context.Context, provider string, row *models.IntegrationInstallation, external string,
) ([]models.TicketIssuesByExternalIDRow, error) {
	if external == "" {
		return nil, nil
	}

	var found []models.TicketIssuesByExternalIDRow

	err := s.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		var err error
		found, err = models.New(tx).TicketIssuesByExternalID(ctx, models.TicketIssuesByExternalIDParams{
			Provider: provider, ExternalID: external,
		})

		return err
	})
	if err != nil {
		return nil, fmt.Errorf("find links: %w", err)
	}

	if row == nil {
		return found, nil
	}

	var mine []models.TicketIssuesByExternalIDRow

	for _, l := range found {
		if l.WorkspaceID == row.WorkspaceID {
			mine = append(mine, l)
		}
	}

	return mine, nil
}
