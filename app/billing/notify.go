package billing

import (
	"context"
	"fmt"
	"strings"

	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/mail"

	appmail "github.com/dimmihq/dimmi/app/mail"
	"github.com/dimmihq/dimmi/app/models"
)

/*
reader is someone who hears about the workspace's invoices: its billing
email, or else each active owner and admin, in their own language.
*/
type reader struct {
	name    string
	pending *mail.PendingMail
}

/*
readers returns who hears about the workspace's invoices, and the
workspace.
*/
func (b *Billing) readers(ctx context.Context, workspaceID ids.UUID) ([]reader, models.Workspace, error) {
	var email string
	var workspace models.Workspace

	err := b.inWorkspace(ctx, workspaceID, func(ctx context.Context, q *models.Queries) error {
		var err error
		if workspace, err = q.FindWorkspace(ctx, workspaceID); err != nil {
			return fmt.Errorf("find workspace: %w", err)
		}

		account, err := q.GetBillingAccount(ctx, workspaceID)
		if err != nil {
			return fmt.Errorf("find billing account: %w", err)
		}

		email = deref(account.BillingEmail)

		return nil
	})
	if err != nil {
		return nil, workspace, err
	}

	if email != "" {
		return []reader{{name: workspace.Name, pending: b.Mail.To(mail.Address{Email: email})}}, workspace, nil
	}

	return b.admins(ctx, workspaceID)
}

/*
admins returns the workspace's active owners and admins, the only people
who can add a card, and the workspace. Unlike invoices, what asks for a
card never goes to the billing email.
*/
func (b *Billing) admins(ctx context.Context, workspaceID ids.UUID) ([]reader, models.Workspace, error) {
	var out []reader
	var workspace models.Workspace

	err := b.inWorkspace(ctx, workspaceID, func(ctx context.Context, q *models.Queries) error {
		var err error
		if workspace, err = q.FindWorkspace(ctx, workspaceID); err != nil {
			return fmt.Errorf("find workspace: %w", err)
		}

		people, err := q.ListBillingRecipients(ctx, workspaceID)
		if err != nil {
			return fmt.Errorf("list billing recipients: %w", err)
		}

		for _, p := range people {
			out = append(out, reader{name: p.User.Name, pending: appmail.ToUser(b.Mail, p.User)})
		}

		return nil
	})

	return out, workspace, err
}

/*
sendReceipt sends the paid invoice, as a PDF, to whoever hears about the
workspace's invoices.
*/
func (b *Billing) sendReceipt(
	ctx context.Context, invoiceID, workspaceID ids.UUID, card models.BillingPaymentMethod,
) error {
	if b.Mail == nil {
		return nil
	}

	invoice, err := b.invoiceWithLines(ctx, workspaceID, invoiceID)
	if err != nil {
		return err
	}

	readers, workspace, err := b.readers(ctx, workspaceID)
	if err != nil {
		return err
	}

	pdf, err := b.Documents.Render(Document(b.Issuer, workspace.Name, invoice))
	if err != nil {
		return fmt.Errorf("render receipt invoice: %w", err)
	}

	inv := invoice.Invoice
	for _, r := range readers {
		if err := r.pending.Queue(ctx, appmail.BillingReceiptMail{
			Name: r.name, Workspace: workspace.Name, Number: inv.Number,
			Month: inv.PeriodStart.Time.Format("January 2006"), Total: amountText(inv.TotalMinor, inv.Currency),
			Card: cardName(card), InvoiceURL: b.invoiceURL(workspace, inv), PDF: pdf,
		}); err != nil {
			return fmt.Errorf("queue receipt: %w", err)
		}
	}

	return nil
}

/*
sendPaymentAction tells whoever hears about the workspace's invoices that
their bank wants them to confirm the payment.
*/
func (b *Billing) sendPaymentAction(ctx context.Context, invoice models.BillingInvoice, confirmURL string) error {
	if b.Mail == nil {
		return nil
	}

	readers, workspace, err := b.readers(ctx, invoice.WorkspaceID)
	if err != nil {
		return err
	}

	for _, r := range readers {
		if err := r.pending.Queue(ctx, appmail.BillingPaymentActionMail{
			Name: r.name, Workspace: workspace.Name, Month: invoice.PeriodStart.Time.Format("January 2006"),
			Total: amountText(invoice.TotalMinor, invoice.Currency), ConfirmURL: confirmURL,
		}); err != nil {
			return fmt.Errorf("queue payment action mail: %w", err)
		}
	}

	return nil
}

/*
sendPaymentFailed tells whoever hears about the workspace's invoices that
every card was declined.
*/
func (b *Billing) sendPaymentFailed(ctx context.Context, invoice models.BillingInvoice) error {
	if b.Mail == nil {
		return nil
	}

	readers, workspace, err := b.readers(ctx, invoice.WorkspaceID)
	if err != nil {
		return err
	}

	for _, r := range readers {
		if err := r.pending.Queue(ctx, appmail.BillingPaymentFailedMail{
			Name: r.name, Workspace: workspace.Name, Month: invoice.PeriodStart.Time.Format("January 2006"),
			Total: amountText(invoice.TotalMinor, invoice.Currency), BillingURL: b.billingURL(workspace),
		}); err != nil {
			return fmt.Errorf("queue payment failed mail: %w", err)
		}
	}

	return nil
}

func (b *Billing) billingURL(workspace models.Workspace) string {
	return b.AppURL + "/" + workspace.Slug + "/settings/billing"
}

func (b *Billing) invoiceURL(workspace models.Workspace, invoice models.BillingInvoice) string {
	return b.billingURL(workspace) + "/invoices/" + models.PublicID(models.PrefixBillingInvoice, invoice.ID)
}

func cardName(card models.BillingPaymentMethod) string {
	brand := card.Brand
	if brand == "" {
		brand = "card"
	}

	return strings.ToUpper(brand[:1]) + brand[1:] + " ending " + card.Last4
}

/*
invoiceWithLines reads one of the workspace's invoices with its lines.
*/
func (b *Billing) invoiceWithLines(ctx context.Context, workspaceID, invoiceID ids.UUID) (Invoice, error) {
	var out Invoice

	err := b.inWorkspace(ctx, workspaceID, func(ctx context.Context, q *models.Queries) error {
		invoice, err := q.GetBillingInvoice(ctx, models.GetBillingInvoiceParams{
			WorkspaceID: workspaceID, ID: invoiceID,
		})
		if err != nil {
			return fmt.Errorf("find invoice: %w", err)
		}

		lines, err := q.ListBillingInvoiceLines(ctx, models.ListBillingInvoiceLinesParams{
			WorkspaceID: workspaceID, InvoiceID: invoiceID,
		})
		if err != nil {
			return fmt.Errorf("list invoice lines: %w", err)
		}

		out = Invoice{Invoice: invoice, Lines: lines}

		return nil
	})

	return out, err
}

/*
InvoiceFile renders an invoice the teammate read as a file to download.
*/
func (b *Billing) InvoiceFile(invoice Invoice, workspace string) ([]byte, error) {
	return b.Documents.Render(Document(b.Issuer, workspace, invoice))
}

/*
sendSuspended tells whoever hears about the workspace's invoices that it
was suspended for an unpaid invoice.
*/
func (b *Billing) sendSuspended(ctx context.Context, invoice models.BillingInvoice) error {
	if b.Mail == nil {
		return nil
	}

	readers, workspace, err := b.readers(ctx, invoice.WorkspaceID)
	if err != nil {
		return err
	}

	for _, r := range readers {
		if err := r.pending.Queue(ctx, appmail.BillingSuspendedMail{
			Name: r.name, Workspace: workspace.Name, Month: invoice.PeriodStart.Time.Format("January 2006"),
			Total: amountText(invoice.TotalMinor, invoice.Currency), BillingURL: b.billingURL(workspace),
		}); err != nil {
			return fmt.Errorf("queue suspended mail: %w", err)
		}
	}

	return nil
}
