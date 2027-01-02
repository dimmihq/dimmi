package tickets

import (
	"context"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/database"

	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/models"
)

/*
EnsureSetup gives a workspace without ticket types the ones every
workspace starts with, and their states.
*/
type EnsureSetup struct {
	Clock clock.Clock
}

var _ contracts.WorkspaceInitializer = (*EnsureSetup)(nil)

/*
Name returns "default_ticket_setup".
*/
func (*EnsureSetup) Name() string { return "default_ticket_setup" }

/*
Initialize adds the default types and states when there are none.
*/
func (e *EnsureSetup) Initialize(ctx context.Context, tx *database.Tx, w models.Workspace) error {
	_, err := loadSetup(ctx, models.New(tx), w.ID, e.Clock.Now())

	return err
}
