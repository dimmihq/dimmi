package billing

import (
	"context"
	"fmt"
	"time"

	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/queue"

	"github.com/dimmihq/dimmi/app/auth/authz"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/models"
)

/*
retryAfter is when a past-due invoice is tried again, counted from the
first decline. When the last try fails, the workspace is suspended.
*/
func retryAfter() []time.Duration {
	const day = 24 * time.Hour

	return []time.Duration{day, 3 * day, 7 * day, 15 * day}
}

/*
SuspendReason is the reason billing suspends a workspace with, and the
only suspension it lifts.
*/
const SuspendReason = "unpaid"

/*
Suspender freezes and thaws workspaces, by slug.
*/
type Suspender interface {
	// Suspend freezes the workspace for the reason.
	Suspend(ctx context.Context, slug, reason string) error
	// Unsuspend thaws the workspace.
	Unsuspend(ctx context.Context, slug string) error
}

/*
nextAttempt returns when to try a past-due invoice again, or nil once the
last try is behind it.
*/
func nextAttempt(since, now time.Time) *time.Time {
	for _, after := range retryAfter() {
		if at := since.Add(after); at.After(now) {
			return &at
		}
	}

	return nil
}

/*
declined records that every card declined the invoice. It schedules the
next try and tells whoever hears about invoices; once the last try has
failed, it suspends the workspace instead.
*/
func (b *Billing) declined(ctx context.Context, invoice models.BillingInvoice) error {
	now := b.Clock.Now()

	since := now
	if invoice.PastDueSince != nil {
		since = *invoice.PastDueSince
	}

	next := nextAttempt(since, now)

	var updated models.BillingInvoice

	err := b.inWorkspace(ctx, invoice.WorkspaceID, func(ctx context.Context, q *models.Queries) error {
		var err error
		if updated, err = q.MarkBillingInvoicePastDue(ctx, models.MarkBillingInvoicePastDueParams{
			ID: invoice.ID, Now: &now, NextAttemptAt: next,
		}); err != nil {
			return fmt.Errorf("mark invoice past due: %w", err)
		}

		return q.SetBillingAccountStatus(ctx, models.SetBillingAccountStatusParams{
			WorkspaceID: invoice.WorkspaceID, Status: "past_due", Now: now,
		})
	})
	if err != nil {
		return err
	}

	if next == nil {
		return b.suspend(ctx, updated)
	}

	if err := b.Queue.Push(ctx, ChargeInvoiceArgs{
		WorkspaceID: invoice.WorkspaceID, InvoiceID: invoice.ID, Attempt: int(updated.Attempts),
	}, queue.At(*next)); err != nil {
		return fmt.Errorf("schedule invoice retry: %w", err)
	}

	return b.sendPaymentFailed(ctx, updated)
}

/*
suspend freezes the workspace for an unpaid invoice and tells whoever
hears about invoices.
*/
func (b *Billing) suspend(ctx context.Context, invoice models.BillingInvoice) error {
	workspace, err := b.workspace(ctx, invoice.WorkspaceID)
	if err != nil {
		return err
	}

	if b.Suspender != nil {
		if err := b.Suspender.Suspend(ctx, workspace.Slug, SuspendReason); err != nil {
			return fmt.Errorf("suspend unpaid workspace: %w", err)
		}
	}

	if err := b.inWorkspace(ctx, invoice.WorkspaceID, func(ctx context.Context, q *models.Queries) error {
		return q.SetBillingAccountStatus(ctx, models.SetBillingAccountStatusParams{
			WorkspaceID: invoice.WorkspaceID, Status: "suspended", Now: b.Clock.Now(),
		})
	}); err != nil {
		return fmt.Errorf("mark account suspended: %w", err)
	}

	return b.sendSuspended(ctx, invoice)
}

/*
settled brings the account back once an invoice is paid: when nothing is
left unpaid, the card is on file again and a workspace billing suspended
is thawed.
*/
func (b *Billing) settled(ctx context.Context, workspaceID ids.UUID) error {
	var unpaid []models.BillingInvoice

	err := b.inWorkspace(ctx, workspaceID, func(ctx context.Context, q *models.Queries) error {
		var err error
		if unpaid, err = q.ListUnpaidBillingInvoices(ctx, workspaceID); err != nil {
			return fmt.Errorf("list unpaid invoices: %w", err)
		}

		if len(unpaid) > 0 {
			return nil
		}

		return q.SetBillingAccountStatus(ctx, models.SetBillingAccountStatusParams{
			WorkspaceID: workspaceID, Status: "card_on_file", Now: b.Clock.Now(),
		})
	})
	if err != nil || len(unpaid) > 0 {
		return err
	}

	workspace, err := b.workspace(ctx, workspaceID)
	if err != nil {
		return err
	}

	if b.Suspender == nil || workspace.SuspendedAt == nil || deref(workspace.SuspendedReason) != SuspendReason {
		return nil
	}

	if err := b.Suspender.Unsuspend(ctx, workspace.Slug); err != nil {
		return fmt.Errorf("thaw paid workspace: %w", err)
	}

	return nil
}

/*
retryUnpaid tries the workspace's past-due invoices again now, such as
right after a new card is saved.
*/
func (b *Billing) retryUnpaid(ctx context.Context, workspaceID ids.UUID) error {
	var unpaid []models.BillingInvoice

	err := b.inWorkspace(ctx, workspaceID, func(ctx context.Context, q *models.Queries) error {
		var err error
		unpaid, err = q.ListUnpaidBillingInvoices(ctx, workspaceID)

		return err
	})
	if err != nil {
		return fmt.Errorf("list unpaid invoices: %w", err)
	}

	for _, invoice := range unpaid {
		if invoice.Status != InvoicePastDue {
			continue
		}

		if err := b.Queue.Push(ctx, ChargeInvoiceArgs{
			WorkspaceID: workspaceID, InvoiceID: invoice.ID, Attempt: int(invoice.Attempts) + 1000,
		}); err != nil {
			return fmt.Errorf("queue invoice retry: %w", err)
		}
	}

	return nil
}

/*
PayNow charges an unpaid invoice straight away, when a teammate asks.
*/
func (b *Billing) PayNow(ctx context.Context, m authz.Membership, invoiceID ids.UUID) (Invoice, error) {
	if !m.Can("billing:write") {
		return Invoice{}, exceptions.ErrForbidden
	}

	invoice, err := b.ShowInvoice(ctx, m, invoiceID)
	if err != nil {
		return Invoice{}, err
	}

	status := invoice.Invoice.Status
	if status != InvoiceOpen && status != InvoicePastDue {
		return invoice, nil
	}

	if err := b.ChargeInvoice(ctx, m.Workspace.ID, invoiceID); err != nil {
		return Invoice{}, err
	}

	return b.ShowInvoice(ctx, m, invoiceID)
}

func (b *Billing) workspace(ctx context.Context, workspaceID ids.UUID) (models.Workspace, error) {
	var out models.Workspace

	err := b.inWorkspace(ctx, workspaceID, func(ctx context.Context, q *models.Queries) error {
		var err error
		out, err = q.FindWorkspace(ctx, workspaceID)

		return err
	})
	if err != nil {
		return models.Workspace{}, fmt.Errorf("find workspace: %w", err)
	}

	return out, nil
}
