package schedules

import (
	"context"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/database"

	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/models"
)

/*
EnsureDefault gives a workspace without a schedule its default one.
*/
type EnsureDefault struct {
	Clock clock.Clock
}

var _ contracts.WorkspaceInitializer = (*EnsureDefault)(nil)

/*
Name returns "default_schedule".
*/
func (*EnsureDefault) Name() string { return "default_schedule" }

/*
Initialize makes the default schedule when there is none.
*/
func (e *EnsureDefault) Initialize(ctx context.Context, tx *database.Tx, w models.Workspace) error {
	_, err := Default(ctx, models.New(tx), w.ID, e.Clock)

	return err
}
