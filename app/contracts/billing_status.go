/*
|--------------------------------------------------------------------------
| Billing Status
|--------------------------------------------------------------------------
|
| Parts of the product treat a workspace differently once it ever paid,
| such as the badge on the messenger. They ask here and never read billing
| tables, so an install without billing simply answers no.
|
*/

package contracts

import (
	"context"

	"github.com/dimmihq/dimmi/framework/ids"
)

// BillingStatus abstracts the billing subsystem for actions that need to
// know whether a workspace has paid for a particular feature.
type BillingStatus interface {
	// HasPaid reports whether the workspace has any successful payment.
	HasPaid(context.Context, ids.UUID) (bool, error)

	// HasPaidBadgeRemoval reports whether the workspace has successfully
	// purchased the one-time badge removal fee.
	HasPaidBadgeRemoval(context.Context, ids.UUID) (bool, error)
}

import (
	"context"

	"github.com/dimmihq/dimmi/framework/ids"
)

/*
BillingStatus answers what billing knows about a workspace.
*/
type BillingStatus interface {
	/*
		HasPaid reports whether the workspace ever paid an invoice.
	*/
	HasPaid(ctx context.Context, workspaceID ids.UUID) (bool, error)
}
