/*
|--------------------------------------------------------------------------
| A Routine's Webhook
|--------------------------------------------------------------------------
|
| Running on a webhook is off until an admin turns it on, which gives the
| routine a secret address. Turning it off kills that address for good,
| with the calls still waiting; turning it on again makes a new one. The
| address runs the routine, so only those who may run it read it.
|
*/

package operatorchat

import (
	"context"
	"fmt"

	"github.com/dimmihq/dimmi/framework/encryption"

	"github.com/dimmihq/dimmi/app/ai/operator"
	"github.com/dimmihq/dimmi/app/auth"
	"github.com/dimmihq/dimmi/app/auth/authz"
	"github.com/dimmihq/dimmi/app/models"
)

/*
WebhookPath is where a routine's webhook is called, before its token.
*/
const WebhookPath = "/webhooks/operator/routines/"

/*
setWebhook turns a routine's webhook on or off, as the input asks. One
already on keeps its address.
*/
func (a *Routines) setWebhook(ctx context.Context, q *models.Queries, r models.OperatorRoutine, in RoutineInput,
) (models.OperatorRoutine, error) {
	if in.RunOnWebhook == nil || *in.RunOnWebhook == (r.WebhookTokenHash != nil) {
		return r, nil
	}
	params := models.SetOperatorRoutineWebhookParams{WorkspaceID: r.WorkspaceID, ID: r.ID}
	if *in.RunOnWebhook {
		token, hash := auth.NewSecret()
		sealed, err := encryption.Seal(ctx, a.Keys, operator.WebhookSlot(r), token)
		if err != nil {
			return r, fmt.Errorf("seal routine webhook token: %w", err)
		}
		params.WebhookTokenHash, params.WebhookTokenEncrypted = hash, sealed
	} else if err := dropCalls(ctx, q, r); err != nil {
		return r, err
	}
	row, err := q.SetOperatorRoutineWebhook(ctx, params)
	if err != nil {
		return r, fmt.Errorf("set routine webhook: %w", err)
	}
	return row, nil
}

/*
dropCalls forgets the calls still waiting for a run, so turning a
webhook off or resuming a routine starts nothing from before.
*/
func dropCalls(ctx context.Context, q *models.Queries, r models.OperatorRoutine) error {
	err := q.DropWaitingOperatorRoutineCalls(ctx, models.DropWaitingOperatorRoutineCallsParams{
		WorkspaceID: r.WorkspaceID, RoutineID: r.ID,
	})
	if err != nil {
		return fmt.Errorf("drop waiting routine calls: %w", err)
	}
	return nil
}

/*
webhookURL is the address that runs the routine, empty while it has none
and for a member who may not run it.
*/
func (a *Routines) webhookURL(ctx context.Context, m authz.Membership, r models.OperatorRoutine) (string, error) {
	if len(r.WebhookTokenEncrypted) == 0 || !m.Can("ai_agent:manage") {
		return "", nil
	}
	token, err := encryption.Open[string](ctx, a.Keys, r.WebhookTokenEncrypted, operator.WebhookSlot(r).AAD)
	if err != nil {
		return "", fmt.Errorf("open routine webhook token: %w", err)
	}
	return a.AppURL + WebhookPath + token, nil
}
