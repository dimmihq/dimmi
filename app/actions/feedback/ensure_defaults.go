package feedback

import (
	"context"
	"fmt"

	"github.com/dimmihq/dimmi/framework/database"

	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/models"
)

/*
EnsureDefaults gives a workspace its feature request statuses and each
of its help centers a board, where they are missing.
*/
type EnsureDefaults struct{}

var _ contracts.WorkspaceInitializer = EnsureDefaults{}

/*
Name returns "default_feedback".
*/
func (EnsureDefaults) Name() string { return "default_feedback" }

/*
Initialize adds the statuses and boards that are missing.
*/
func (EnsureDefaults) Initialize(ctx context.Context, tx *database.Tx, w models.Workspace) error {
	q := models.New(tx)
	if _, err := ordered(ctx, q, w.ID); err != nil {
		return err
	}
	centers, err := q.ListHelpCenters(ctx, w.ID)
	if err != nil {
		return fmt.Errorf("list help centers: %w", err)
	}
	for _, center := range centers {
		if _, err := boardsOf(ctx, q, center); err != nil {
			return err
		}
	}
	return nil
}
