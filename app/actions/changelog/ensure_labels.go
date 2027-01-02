package changelog

import (
	"context"
	"fmt"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/database"

	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/models"
)

/*
EnsureLabels gives each changelog without labels and entries the default
labels.
*/
type EnsureLabels struct {
	Clock clock.Clock
}

var _ contracts.WorkspaceInitializer = (*EnsureLabels)(nil)

/*
Name returns "default_changelog_labels".
*/
func (*EnsureLabels) Name() string { return "default_changelog_labels" }

/*
Initialize adds the default labels to each changelog that has none.
*/
func (e *EnsureLabels) Initialize(ctx context.Context, tx *database.Tx, w models.Workspace) error {
	q := models.New(tx)
	centers, err := q.ListHelpCenters(ctx, w.ID)
	if err != nil {
		return fmt.Errorf("list help centers: %w", err)
	}
	entries := &Entries{Clock: e.Clock}
	for _, center := range centers {
		labels, err := q.ListChangelogLabels(ctx, models.ListChangelogLabelsParams{
			WorkspaceID: w.ID, HelpCenterID: center.ID,
		})
		if err != nil {
			return fmt.Errorf("list changelog labels: %w", err)
		}
		if len(labels) > 0 {
			continue
		}
		if _, err := entries.seedLabels(ctx, q, w.ID, center.ID); err != nil {
			return err
		}
	}
	return nil
}
