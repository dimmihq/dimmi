package billing

import (
	"context"
	"fmt"
	lists "slices"

	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/models"
)

/*
free reports whether the workspace is one dimmi never bills.
*/
func (b *Billing) free(workspaceID ids.UUID) bool {
	return lists.Contains(b.FreeWorkspaces, workspaceID)
}

/*
liftCardGate opens the dashboard of a workspace that is never billed and
starts its AI agent again, when it waited for a card from before.
*/
func (b *Billing) liftCardGate(ctx context.Context, workspaceID ids.UUID) error {
	err := b.inWorkspace(ctx, workspaceID, func(ctx context.Context, q *models.Queries) error {
		return q.LiftBillingCardGate(ctx, models.LiftBillingCardGateParams{
			WorkspaceID: workspaceID, Now: b.Clock.Now(),
		})
	})
	if err != nil {
		return fmt.Errorf("lift card gate: %w", err)
	}

	return nil
}
