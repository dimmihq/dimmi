/*
|--------------------------------------------------------------------------
| Hearing Of Merges
|--------------------------------------------------------------------------
|
| A routine that runs on a merge needs GitHub to tell dimmi of the pull
| requests in its repositories. Saving one asks for that, and reading
| one names the repositories where GitHub refused.
|
*/

package operatorchat

import (
	"context"
	"errors"
	"fmt"

	"github.com/dimmihq/dimmi/framework/database"

	"github.com/dimmihq/dimmi/app/ai/operator"
	"github.com/dimmihq/dimmi/app/integrations/trackers"
	"github.com/dimmihq/dimmi/app/models"
)

/*
unwatched are the repositories a routine that runs on a merge cannot
hear from, because GitHub refused the webhook on them.
*/
func unwatched(ctx context.Context, q *models.Queries, r models.OperatorRoutine) ([]string, error) {
	g := operator.ScopeOf(r.Scope).GitHub
	if g == nil || !g.RunOnMerge {
		return nil, nil
	}
	row, err := q.FindIntegrationInstallation(ctx, models.FindIntegrationInstallationParams{
		WorkspaceID: r.WorkspaceID, ID: g.InstallationID,
	})
	if errors.Is(err, database.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find routine github connection: %w", err)
	}
	return trackers.Unwatched(row.Metadata, g.Repositories), nil
}

/*
watch has the repositories of a routine just saved tell dimmi of their
merges, when the save pointed it at them.
*/
func (a *Routines) watch(ctx context.Context, tx *database.Tx, r models.OperatorRoutine, in RoutineInput) error {
	g := operator.ScopeOf(r.Scope).GitHub
	if a.Watch == nil || in.Scope == nil || g == nil || !g.RunOnMerge {
		return nil
	}
	if err := a.Watch(ctx, tx, r.WorkspaceID, *g); err != nil {
		return fmt.Errorf("watch routine merges: %w", err)
	}
	return nil
}
