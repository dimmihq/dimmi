package billing

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/dimmihq/dimmi/framework/database"
	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/queue"

	"github.com/dimmihq/dimmi/app/models"
)

/*
The statuses a kept event ends in.
*/
const (
	eventProcessed = "processed"
	eventIgnored   = "ignored"
)

/*
Receive keeps a signed gateway webhook and queues it for processing. A
resend of one already kept is accepted and dropped.
*/
func (b *Billing) Receive(ctx context.Context, header fhttp.Header, body []byte) error {
	event, err := b.Gateway.ReadEvent(header, body)
	if err != nil {
		return err
	}

	meta, err := json.Marshal(event.Metadata)
	if err != nil {
		return fmt.Errorf("encode billing event metadata: %w", err)
	}

	return b.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		row, err := models.New(tx).CreateBillingGatewayEvent(ctx, models.CreateBillingGatewayEventParams{
			Gateway: b.Gateway.Name(), Event: event.Name, Kind: string(event.Kind), Reference: event.Reference,
			RefundStatus: string(event.RefundStatus), Metadata: meta, DedupeKey: event.DedupeKey,
			Payload: event.Payload, AmountMinor: event.Amount, DisputeStatus: string(event.Dispute),
		})
		if errors.Is(err, database.ErrNotFound) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("keep billing event: %w", err)
		}

		return b.Queue.PushTx(ctx, tx, ProcessGatewayEventArgs{EventID: row.ID})
	})
}

/*
Process acts on a kept webhook: a succeeded card check saves the card, a
refund or dispute update is recorded, and anything else is kept only. An error
leaves the event pending for the job to try again.
*/
func (b *Billing) Process(ctx context.Context, eventID ids.UUID) error {
	var row models.BillingGatewayEvent

	err := b.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		var err error
		row, err = models.New(tx).StartBillingGatewayEvent(ctx, eventID)

		return err
	})
	if errors.Is(err, database.ErrNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("start billing event: %w", err)
	}

	status, note, err := b.act(ctx, row)
	if err != nil {
		return err
	}

	return b.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		now := b.Clock.Now()

		return models.New(tx).FinishBillingGatewayEvent(ctx, models.FinishBillingGatewayEventParams{
			ID: row.ID, Status: status, Error: note, Now: &now,
		})
	})
}

/*
act processes one event. It returns the event's final status and a note
on why, or an error to try again later.
*/
func (b *Billing) act(ctx context.Context, row models.BillingGatewayEvent) (string, string, error) {
	workspaceID, ok := eventWorkspace(row)
	if !ok {
		return eventIgnored, "names no workspace", nil
	}

	switch EventKind(row.Kind) {
	case EventPaymentSucceeded:
		return b.actOnPayment(ctx, row, workspaceID)
	case EventRefundUpdated:
		refund := Refund{Reference: row.Reference, Status: RefundStatus(row.RefundStatus), Amount: row.AmountMinor}
		if err := b.recordRefund(ctx, workspaceID, refund); err != nil {
			return "", "", err
		}

		return eventProcessed, "", nil
	case EventDispute:
		if err := b.recordDispute(ctx, workspaceID, row.Reference, DisputeStatus(row.DisputeStatus)); err != nil {
			return "", "", err
		}

		return eventProcessed, "", nil
	case EventOther:
		return eventIgnored, "", nil
	}

	return eventIgnored, "", nil
}

/*
actOnPayment finishes the card check a succeeded payment belongs to.
*/
func (b *Billing) actOnPayment(ctx context.Context, row models.BillingGatewayEvent, workspaceID ids.UUID) (
	string, string, error,
) {
	switch eventMetadata(row)[metaKind] {
	case kindInvoice:
		if err := b.completeInvoiceCharge(ctx, workspaceID, row.Reference); err != nil {
			return "", "", err
		}

		return eventProcessed, "", nil
	case kindCardCheck:
	default:
		return eventIgnored, "", nil
	}

	err := b.completeCardCheck(ctx, workspaceID, row.Reference)
	if errors.Is(err, ErrNoCard) {
		return eventProcessed, err.Error(), nil
	}
	if err != nil {
		return "", "", err
	}

	return eventProcessed, "", nil
}

/*
completeInvoiceCharge settles an invoice charge the gateway reports as
paid, such as one the customer finished on the gateway's page. It asks
the gateway again first, and leaves a settled invoice as it is.
*/
func (b *Billing) completeInvoiceCharge(ctx context.Context, workspaceID ids.UUID, reference string) error {
	payment, err := b.Gateway.Verify(ctx, reference)
	if err != nil {
		return fmt.Errorf("%w: verify invoice charge: %w", ErrGateway, err)
	}

	if payment.Status != PaymentSucceeded {
		return nil
	}

	var charge models.BillingCharge
	var invoice models.BillingInvoice
	var card models.BillingPaymentMethod

	err = b.inWorkspace(ctx, workspaceID, func(ctx context.Context, q *models.Queries) error {
		var err error
		if charge, err = q.LockBillingChargeByReference(ctx, models.LockBillingChargeByReferenceParams{
			WorkspaceID: workspaceID, Gateway: b.Gateway.Name(), Reference: reference,
		}); err != nil {
			return fmt.Errorf("lock invoice charge: %w", err)
		}

		if charge.InvoiceID == nil || charge.PaymentMethodID == nil {
			return nil
		}

		if invoice, err = q.LockBillingInvoice(ctx, models.LockBillingInvoiceParams{
			WorkspaceID: workspaceID, ID: *charge.InvoiceID,
		}); err != nil {
			return fmt.Errorf("lock invoice: %w", err)
		}

		card, err = q.LockBillingPaymentMethod(ctx, models.LockBillingPaymentMethodParams{
			WorkspaceID: workspaceID, ID: *charge.PaymentMethodID,
		})

		return err
	})
	if errors.Is(err, database.ErrNotFound) || invoice.Status == InvoicePaid || invoice.ID == (ids.UUID{}) {
		return nil
	}
	if err != nil {
		return err
	}

	if err := b.finish(ctx, charge, PaymentSucceeded, payment.GatewayResponse); err != nil {
		return err
	}

	return b.settleInvoice(ctx, invoice, card, payment.PaidAt)
}

/*
eventWorkspace reads the workspace an event is about: from the metadata
its checkout carried, else from its charge reference.
*/
func eventWorkspace(row models.BillingGatewayEvent) (ids.UUID, bool) {
	if workspaceID, err := ids.Parse(eventMetadata(row)[metaWorkspace]); err == nil {
		return workspaceID, true
	}

	workspaceID, err := workspaceOf(row.Reference)

	return workspaceID, err == nil
}

func eventMetadata(row models.BillingGatewayEvent) map[string]string {
	var meta map[string]string
	_ = json.Unmarshal(row.Metadata, &meta)

	return meta
}

/*
ProcessGatewayEventArgs names the kept webhook to process.
*/
type ProcessGatewayEventArgs struct {
	EventID ids.UUID `json:"event_id"`
}

/*
Kind names the job.
*/
func (ProcessGatewayEventArgs) Kind() string { return "process_billing_gateway_event" }

/*
Options retries a failed run a few times, once per event.
*/
func (ProcessGatewayEventArgs) Options() queue.Options {
	return queue.Options{MaxAttempts: 10, Unique: queue.UniqueOpts{ByArgs: true}}
}

/*
ProcessGatewayEvent is the job that processes kept webhooks.
*/
type ProcessGatewayEvent struct {
	Billing *Billing
}

/*
Handle processes the event.
*/
func (w *ProcessGatewayEvent) Handle(ctx context.Context, job *queue.Job[ProcessGatewayEventArgs]) error {
	return w.Billing.Process(ctx, job.Args.EventID)
}
