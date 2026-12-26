/*
|--------------------------------------------------------------------------
| Card Gate
|--------------------------------------------------------------------------
|
| A workspace on dimmi Cloud that starts owing money needs a card. Until
| it adds one, its dashboard shows only the add-card screen, while the
| messenger, the AI agent and everything else customers see keep
| running. The dashboard, broadcasts and voice calls ask here; an
| install without billing has no gate.
|
*/

package contracts

import (
	"context"

	"github.com/dimmihq/dimmi/framework/ids"
)

/*
CardGate holds a workspace's dashboard until it adds a card.
*/
type CardGate interface {
	/*
		CardRequired reports whether the workspace's dashboard waits for a
		card.
	*/
	CardRequired(ctx context.Context, workspaceID ids.UUID) (bool, error)

	/*
		HasCard reports whether the workspace has a card on file.
	*/
	HasCard(ctx context.Context, workspaceID ids.UUID) (bool, error)

	/*
		RequireCard returns nil when the workspace has a card. Without one
		it closes the dashboard until a card is added and returns
		exceptions.ErrCardRequired.
	*/
	RequireCard(ctx context.Context, workspaceID ids.UUID) error
}
