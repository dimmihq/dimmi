package billing

import (
	"context"
	"time"

	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/queue"
)

/*
CloseMonthArgs runs the monthly close: every workspace is invoiced for
the month that just ended.
*/
type CloseMonthArgs struct{}

/*
Kind names the job.
*/
func (CloseMonthArgs) Kind() string { return "close_billing_month" }

/*
Options run the close once a day at most, retried a few times; it skips
a month already invoiced, so a retry never invoices twice.
*/
func (CloseMonthArgs) Options() queue.Options {
	return queue.Options{MaxAttempts: 5, Unique: queue.UniqueOpts{ByPeriod: 24 * time.Hour}}
}

/*
CloseMonth is the job that closes the month.
*/
type CloseMonth struct {
	Billing *Billing
}

/*
Handle invoices the month before now.
*/
func (w *CloseMonth) Handle(ctx context.Context, _ *queue.Job[CloseMonthArgs]) error {
	_, err := w.Billing.CloseMonth(ctx, w.Billing.Clock.Now())

	return err
}

/*
ChargeInvoiceArgs names the invoice to charge, and which try this is, so
each scheduled retry is a job of its own.
*/
type ChargeInvoiceArgs struct {
	WorkspaceID ids.UUID `json:"workspace_id"`
	InvoiceID   ids.UUID `json:"invoice_id"`
	Attempt     int      `json:"attempt"`
}

/*
Kind names the job.
*/
func (ChargeInvoiceArgs) Kind() string { return "charge_billing_invoice" }

/*
Options charge each invoice once at a time. A failed run is not retried
by the queue: every card was tried, and dunning tries again on its own
schedule.
*/
func (ChargeInvoiceArgs) Options() queue.Options {
	return queue.Options{MaxAttempts: 1, Unique: queue.UniqueOpts{ByArgs: true}}
}

/*
ChargeInvoice is the job that charges an invoice.
*/
type ChargeInvoice struct {
	Billing *Billing
}

/*
Handle charges the invoice.
*/
func (w *ChargeInvoice) Handle(ctx context.Context, job *queue.Job[ChargeInvoiceArgs]) error {
	return w.Billing.ChargeInvoice(ctx, job.Args.WorkspaceID, job.Args.InvoiceID)
}
