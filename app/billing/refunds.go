package billing

import (
	"context"
	"errors"
	"fmt"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/models"
)

/*
recordRefund records where a refund on a charge stands. Refunds are made
in the gateway's dashboard; a finished one on an invoice's charge is
added to the invoice, by amount, or in full when the gateway sends none.
*/
func (b *Billing) recordRefund(ctx context.Context, workspaceID ids.UUID, refund Refund) error {
	return b.inWorkspace(ctx, workspaceID, func(ctx context.Context, q *models.Queries) error {
		charge, err := q.LockBillingChargeByReference(ctx, models.LockBillingChargeByReferenceParams{
			WorkspaceID: workspaceID, Gateway: b.Gateway.Name(), Reference: refund.Reference,
		})
		if errors.Is(err, database.ErrNotFound) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("lock refunded charge: %w", err)
		}

		now := b.Clock.Now()
		if err := q.SetBillingChargeRefund(ctx, models.SetBillingChargeRefundParams{
			ID: charge.ID, RefundStatus: string(refund.Status), Now: now,
		}); err != nil {
			return fmt.Errorf("record refund: %w", err)
		}

		if refund.Status != RefundProcessed || charge.InvoiceID == nil {
			return nil
		}

		amount := refund.Amount
		if amount <= 0 {
			amount = charge.AmountMinor
		}

		if _, err := q.RefundBillingInvoice(ctx, models.RefundBillingInvoiceParams{
			ID: *charge.InvoiceID, AmountMinor: amount, Now: &now,
		}); err != nil {
			return fmt.Errorf("refund invoice: %w", err)
		}

		return nil
	})
}

/*
recordDispute records where a dispute on an invoice's charge stands.
Disputes are answered in the gateway's dashboard; money a lost one
returns arrives as a refund.
*/
func (b *Billing) recordDispute(
	ctx context.Context, workspaceID ids.UUID, reference string, status DisputeStatus,
) error {
	return b.inWorkspace(ctx, workspaceID, func(ctx context.Context, q *models.Queries) error {
		charge, err := q.LockBillingChargeByReference(ctx, models.LockBillingChargeByReferenceParams{
			WorkspaceID: workspaceID, Gateway: b.Gateway.Name(), Reference: reference,
		})
		if errors.Is(err, database.ErrNotFound) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("lock disputed charge: %w", err)
		}

		if charge.InvoiceID == nil {
			return nil
		}

		now := b.Clock.Now()
		if _, err := q.SetBillingInvoiceDispute(ctx, models.SetBillingInvoiceDisputeParams{
			ID: *charge.InvoiceID, DisputeStatus: string(status), Now: now,
		}); err != nil {
			return fmt.Errorf("record dispute: %w", err)
		}

		return nil
	})
}
