/*
|--------------------------------------------------------------------------
| Checking Help Center Folders
|--------------------------------------------------------------------------
|
| A folder is checked from the queue by opening an address in it through
| the team's site, as a reader would, and expecting the answer only its
| own help center gives. A redirect does not count: it would move readers
| off the team's site. The checks keep the custom domains' schedule: soon
| at first, then less often, daily once verified, and a verified folder
| is given up only when a lapse outlasts the schedule.
|
*/

package helpcenters

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/tenancy"

	"github.com/dimmihq/dimmi/app/models"
)

/*
A check waits this long for the team's site and reads this much of its
answer, which is 64 characters when it is ours.
*/
const (
	subfolderTimeout = 10 * time.Second
	maxSubfolderBody = 64 << 10
)

/*
Handle checks one folder of the workspace and stores what it found. The
team's site is opened outside any transaction, since it may be slow. A
folder removed meanwhile is skipped.
*/
func (s *Subfolders) Handle(ctx context.Context, workspaceID, id ids.UUID) error {
	ctx = tenancy.With(ctx, workspaceID.String())
	var row models.HelpCenterSubfolder
	err := s.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		var err error
		row, err = models.New(tx).FindHelpCenterSubfolderByID(ctx, models.FindHelpCenterSubfolderByIDParams{
			WorkspaceID: workspaceID, ID: id,
		})
		return err
	})
	if errors.Is(err, database.ErrNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("find help center subfolder: %w", err)
	}
	problem := s.open(ctx, row)
	return s.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		q := models.New(tx)
		row, err := q.FindHelpCenterSubfolderForUpdate(ctx, models.FindHelpCenterSubfolderForUpdateParams{
			WorkspaceID: workspaceID, ID: id,
		})
		if errors.Is(err, database.ErrNotFound) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("lock help center subfolder: %w", err)
		}
		return s.save(ctx, q, row, problem)
	})
}

/*
open opens the folder through the team's site and says in words what the
team has to fix, or nothing when its help center answered.
*/
func (s *Subfolders) open(ctx context.Context, row models.HelpCenterSubfolder) string {
	address := folderURL(row)
	resp, err := s.Client.New().WithoutRedirects().Timeout(subfolderTimeout).MaxBody(maxSubfolderBody).
		Get(ctx, address+SubfolderProbePath+row.VerificationToken)
	success := err == nil && resp.Status >= 200 && resp.Status < 300
	switch {
	case err != nil:
		return "We could not open " + address + ". Check that the site is up and forwards this folder."
	case success && s.Probe.Answered(row.VerificationToken, resp.Body):
		return ""
	case resp.Status >= 300 && resp.Status < 400:
		return address + " redirects instead of forwarding. Use the address your site ends up on, with or without " +
			"www, and a rewrite rather than a redirect."
	case success:
		return address + " shows a page of your own site. Forward the folder and everything under it."
	default:
		return address + " answered with status " + strconv.Itoa(resp.Status) + ". Forward the folder and everything " +
			"under it, keeping the path."
	}
}

/*
save stores the outcome of a check and points the help center's links at
the folder, or away from it, when that changed.
*/
func (s *Subfolders) save(ctx context.Context, q *models.Queries, row models.HelpCenterSubfolder, problem string,
) error {
	now := s.Clock.Now()
	p := models.SaveHelpCenterSubfolderCheckParams{
		Status: row.Status, CheckCount: row.CheckCount + 1, FirstCheckedAt: row.FirstCheckedAt,
		LastCheckedAt: &now, VerifiedAt: row.VerifiedAt, Now: now, WorkspaceID: row.WorkspaceID, ID: row.ID,
	}
	if problem == "" {
		p.Status, p.CheckCount, p.FirstCheckedAt = DomainVerified, 0, nil
		p.NextCheckAt = new(now.Add(recheckEvery))
		if row.Status != DomainVerified {
			p.VerifiedAt = &now
		}
	} else {
		s.lapsed(&p, problem, now)
	}
	if _, err := q.SaveHelpCenterSubfolderCheck(ctx, p); err != nil {
		return fmt.Errorf("save subfolder check: %w", err)
	}
	if p.Status == row.Status || (p.Status != DomainVerified && row.Status != DomainVerified) {
		return nil
	}
	var url *string
	if p.Status == DomainVerified {
		url = new(folderURL(row))
	}
	if err := q.SetHelpCenterSubfolderURL(ctx, models.SetHelpCenterSubfolderURLParams{
		SubfolderUrl: url, Now: now, WorkspaceID: row.WorkspaceID, ID: row.HelpCenterID,
	}); err != nil {
		return fmt.Errorf("point help center at subfolder: %w", err)
	}
	return nil
}

/*
lapsed keeps why a check failed and when to look again, failing the
folder once the schedule gives up.
*/
func (s *Subfolders) lapsed(p *models.SaveHelpCenterSubfolderCheckParams, problem string, now time.Time) {
	if p.FirstCheckedAt == nil {
		p.FirstCheckedAt = &now
	}
	p.FailureReason = &problem
	if wait, more := s.Schedule.Next(int(p.CheckCount), now.Sub(*p.FirstCheckedAt)); more {
		p.NextCheckAt = new(now.Add(wait))
		return
	}
	p.Status, p.NextCheckAt = DomainFailed, nil
}
