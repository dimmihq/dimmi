package billing

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/auth/authz"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/models"
)

/*
The ways an invoice stands.
*/
const (
	InvoiceOpen    = "open"
	InvoicePaid    = "paid"
	InvoiceCarried = "carried"
	InvoicePastDue = "past_due"
)

const kindInvoice = "invoice"

/*
The kinds of invoice: a closed month with the plan for the next one, or
the first charge of a plan that started inside a month.
*/
const (
	invoiceOfMonth     = "month"
	invoiceOfPlanStart = "plan_start"
)

/*
Invoice is an invoice with its lines.
*/
type Invoice struct {
	Invoice models.BillingInvoice
	Lines   []models.BillingInvoiceLine
}

/*
CloseMonth invoices every billing account for the month before the
time: it meters and rates the month, adds the plan for the month ahead
and what earlier months carried, and queues a charge for each invoice
that is due. A month with nothing to pay makes no invoice. It is safe to
run again: a month already invoiced is left as it is.
*/
func (b *Billing) CloseMonth(ctx context.Context, at time.Time) (int, error) {
	period := MonthOf(MonthOf(at).Start.AddDate(0, 0, -1))

	var workspaces []ids.UUID

	err := b.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		var err error
		workspaces, err = models.New(tx).ListWorkspacesToInvoice(ctx)

		return err
	})
	if err != nil {
		return 0, fmt.Errorf("list workspaces to invoice: %w", err)
	}

	issued := 0

	for _, workspaceID := range workspaces {
		ok, err := b.invoiceMonth(ctx, workspaceID, period)
		if err != nil {
			return issued, fmt.Errorf("invoice %s: %w", workspaceID, err)
		}
		if ok {
			issued++
		}
	}

	return issued, nil
}

/*
invoiceMonth invoices one workspace for the period, and reports whether
it made an invoice.
*/
func (b *Billing) invoiceMonth(ctx context.Context, workspaceID ids.UUID, period Period) (bool, error) {
	var due *models.BillingInvoice

	err := b.inWorkspace(ctx, workspaceID, func(ctx context.Context, q *models.Queries) error {
		account, err := q.LockBillingAccount(ctx, workspaceID)
		if b.free(workspaceID) || errors.Is(err, database.ErrNotFound) || (err == nil && !open(account, period)) {
			// A workspace that never opened billing, or is never billed, has nothing to invoice.
			return nil
		}
		if err != nil {
			return fmt.Errorf("lock billing account: %w", err)
		}

		due, err = b.closeAccount(ctx, q, account, period)

		return err
	})
	if err != nil || due == nil {
		return false, err
	}

	if due.Status == InvoiceOpen {
		if err := b.Queue.Push(ctx, ChargeInvoiceArgs{WorkspaceID: workspaceID, InvoiceID: due.ID}); err != nil {
			return true, fmt.Errorf("queue invoice charge: %w", err)
		}
	}

	return true, nil
}

/*
closeAccount rates the account's month, adds the plan for the month ahead
when it is due, and records both. It returns the invoice, or nil when
there is nothing to pay.
*/
func (b *Billing) closeAccount(
	ctx context.Context, q *models.Queries, account models.BillingAccount, period Period,
) (*models.BillingInvoice, error) {
	statement, err := b.statement(ctx, q, account, period)
	if err != nil {
		return nil, err
	}

	ahead := MonthOf(period.End)
	billed := planDue(account, ahead)

	if billed {
		statement.Bill.charge(planLine(ahead, statement.Plan.FeeMinor))
	}

	due, err := b.issue(ctx, q, account, statement)
	if err != nil {
		return nil, err
	}

	if billed && due != nil {
		if err := b.recordPlanCharge(ctx, q, account, ahead); err != nil {
			return nil, err
		}
	}

	return due, b.closeFree(ctx, q, account, statement)
}

/*
open reports whether the account still has the month to invoice: it was
opened before the month ended, and the month is not closed. A closed
month's free conversations are already counted as used, so rating it
again would charge for them.
*/
func open(account models.BillingAccount, period Period) bool {
	closed := account.FreeUsedUntil != nil && !account.FreeUsedUntil.Before(period.End)

	return account.CreatedAt.Before(period.End) && !closed
}

/*
closeFree records how much of what is given free once is used by the end
of the statement's month.
*/
func (b *Billing) closeFree(
	ctx context.Context, q *models.Queries, account models.BillingAccount, statement Statement,
) error {
	if err := q.CloseBillingFreeMonth(ctx, models.CloseBillingFreeMonthParams{
		FreeUsed:         min(statement.FreeUsed, statement.Free),
		FreeCreditMicros: statement.Usage.CreditMicrosBefore + statement.Usage.CreditCostMicros,
		Until:            &statement.Period.End, Now: b.Clock.Now(), WorkspaceID: account.WorkspaceID,
	}); err != nil {
		return fmt.Errorf("record free usage: %w", err)
	}

	return nil
}

/*
issue writes the statement as an invoice, with what earlier months
carried. A total under the price book's carry-over amount is carried to
the next month instead of charged, unless it holds the plan; nothing to
pay makes no invoice.
*/
func (b *Billing) issue(
	ctx context.Context, q *models.Queries, account models.BillingAccount, statement Statement,
) (*models.BillingInvoice, error) {
	prices, err := b.prices(account)
	if err != nil {
		return nil, err
	}

	carried, err := q.ListCarriedBillingInvoices(ctx, models.ListCarriedBillingInvoicesParams{
		WorkspaceID: account.WorkspaceID, Currency: account.Currency,
		Before: database.Date(statement.Period.Start),
	})
	if err != nil {
		return nil, fmt.Errorf("list carried invoices: %w", err)
	}

	lines, total := withCarried(statement.Bill, carried)
	if total <= 0 {
		return nil, nil
	}

	status := InvoiceOpen
	if !statement.Bill.hasPlan() && total < prices.CarryUnder {
		status = InvoiceCarried
	}

	invoice, err := createInvoice(ctx, q, draft{
		account: account, statement: statement, kind: invoiceOfMonth, status: status, total: total,
	})
	if err != nil || invoice == nil {
		return nil, err
	}

	if err := writeLines(ctx, q, *invoice, lines); err != nil {
		return nil, err
	}

	for _, earlier := range carried {
		if err := q.RollBillingInvoice(ctx, models.RollBillingInvoiceParams{
			ID: earlier.ID, RolledIntoID: &invoice.ID, Now: b.Clock.Now(),
		}); err != nil {
			return nil, fmt.Errorf("roll carried invoice: %w", err)
		}
	}

	return invoice, nil
}

/*
draft is an invoice about to be recorded: whose, the month it rates, its
kind, how it stands, and its total with what earlier months carried.
*/
type draft struct {
	account   models.BillingAccount
	statement Statement
	kind      string
	status    string
	total     int64
}

/*
createInvoice records the invoice with the details it prints. A month
already invoiced returns nil.
*/
func createInvoice(ctx context.Context, q *models.Queries, d draft) (*models.BillingInvoice, error) {
	account, statement := d.account, d.statement

	details, err := json.Marshal(map[string]any{
		"legal_name": account.LegalName, "address": account.Address, "country": account.Country,
		"tax_id": account.TaxID, "billing_email": account.BillingEmail,
	})
	if err != nil {
		return nil, fmt.Errorf("encode invoice details: %w", err)
	}

	invoice, err := q.CreateBillingInvoice(ctx, models.CreateBillingInvoiceParams{
		WorkspaceID: account.WorkspaceID, PeriodStart: database.Date(statement.Period.Start),
		PeriodEnd: database.Date(statement.Period.End), Currency: account.Currency, PriceBook: account.PriceBook,
		Status: d.status, SubtotalMinor: statement.Bill.Total, TotalMinor: d.total, Details: details,
		Kind: d.kind,
	})
	if errors.Is(err, database.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("create invoice: %w", err)
	}

	return &invoice, nil
}

/*
withCarried adds what earlier months carried to the bill, a line each.
*/
func withCarried(bill Bill, carried []models.BillingInvoice) ([]Line, int64) {
	lines := bill.Lines
	total := bill.Total

	for _, earlier := range carried {
		lines = append(lines, Line{
			Kind:        LineCarried,
			Description: "Carried from " + earlier.PeriodStart.Time.Format("January 2006"),
			AmountMinor: earlier.TotalMinor,
		})
		total += earlier.TotalMinor
	}

	return lines, total
}

func writeLines(ctx context.Context, q *models.Queries, invoice models.BillingInvoice, lines []Line) error {
	for i, line := range lines {
		if err := q.CreateBillingInvoiceLine(ctx, models.CreateBillingInvoiceLineParams{
			InvoiceID: invoice.ID, WorkspaceID: invoice.WorkspaceID, Position: int32(i + 1),
			Kind: string(line.Kind), Description: line.Description, Quantity: line.Quantity, Rate: line.Rate,
			AmountMinor: line.AmountMinor,
		}); err != nil {
			return fmt.Errorf("create invoice line: %w", err)
		}
	}

	return nil
}

/*
ChargeInvoice charges an open invoice to the workspace's cards: the
default first, then each other card, newest first, until one passes. The
card that passes becomes the default. A card that needs the customer
stops the run and leaves the invoice open with the page to finish it on;
when every card fails, the invoice is past due and tried again on the
dunning schedule.
*/
func (b *Billing) ChargeInvoice(ctx context.Context, workspaceID, invoiceID ids.UUID) error {
	var invoice models.BillingInvoice
	var cards []models.BillingPaymentMethod
	var email string

	err := b.inWorkspace(ctx, workspaceID, func(ctx context.Context, q *models.Queries) error {
		var err error
		if invoice, err = q.GetBillingInvoice(ctx, models.GetBillingInvoiceParams{
			WorkspaceID: workspaceID, ID: invoiceID,
		}); err != nil {
			return fmt.Errorf("find invoice: %w", err)
		}

		if cards, err = q.ListBillingPaymentMethods(ctx, workspaceID); err != nil {
			return fmt.Errorf("list cards: %w", err)
		}

		account, err := q.GetBillingAccount(ctx, workspaceID)
		if err != nil {
			return fmt.Errorf("find billing account: %w", err)
		}
		email = deref(account.BillingEmail)

		return nil
	})
	if err != nil {
		return err
	}

	if b.free(workspaceID) || (invoice.Status != InvoiceOpen && invoice.Status != InvoicePastDue) {
		return nil
	}

	if done, err := b.tryCards(ctx, invoice, cards, email); err != nil || done {
		return err
	}

	return b.declined(ctx, invoice)
}

/*
tryCards tries each card in the invoice's currency in turn, and reports
whether one ended the run.
*/
func (b *Billing) tryCards(
	ctx context.Context, invoice models.BillingInvoice, cards []models.BillingPaymentMethod, email string,
) (bool, error) {
	for _, card := range cards {
		if card.Currency != invoice.Currency {
			continue
		}

		done, err := b.chargeCard(ctx, invoice, card, email)
		if err != nil || done {
			return done, err
		}
	}

	return false, nil
}

/*
chargeCard tries one card for the invoice. It reports whether the run
ends here: the card paid, or the customer must finish the payment.
*/
func (b *Billing) chargeCard(
	ctx context.Context, invoice models.BillingInvoice, card models.BillingPaymentMethod, billingEmail string,
) (bool, error) {
	token, err := b.CardToken(ctx, card)
	if err != nil {
		return false, fmt.Errorf("open card: %w", err)
	}

	charge, err := b.recordInvoiceCharge(ctx, invoice, card)
	if err != nil {
		return false, err
	}

	// A card is bound to the email that saved it, so it is charged with that one.
	email := card.Email
	if email == "" {
		email = billingEmail
	}

	payment, err := b.Gateway.Charge(ctx, ChargeRequest{
		Token: token, Email: email, AmountMinor: invoice.TotalMinor, Currency: Currency(invoice.Currency),
		Reference: charge.Reference,
		Metadata: map[string]string{
			metaWorkspace: invoice.WorkspaceID.String(), metaKind: kindInvoice, "invoice": invoice.Number,
		},
	})
	if err != nil {
		return false, b.finish(ctx, charge, PaymentFailed, err.Error())
	}

	if err := b.finish(ctx, charge, payment.Status, payment.GatewayResponse); err != nil {
		return false, err
	}

	switch payment.Status {
	case PaymentSucceeded:
		return true, b.settleInvoice(ctx, invoice, card, payment.PaidAt)
	case PaymentPending:
		if err := b.recordAttempt(ctx, invoice, models.RecordBillingInvoiceAttemptParams{
			Status: InvoiceOpen, CheckoutUrl: optional(payment.CheckoutURL),
		}); err != nil {
			return true, err
		}

		return true, b.sendPaymentAction(ctx, invoice, payment.CheckoutURL)
	case PaymentFailed, PaymentAbandoned:
		return false, nil
	}

	return false, nil
}

func (b *Billing) recordInvoiceCharge(
	ctx context.Context, invoice models.BillingInvoice, card models.BillingPaymentMethod,
) (models.BillingCharge, error) {
	var charge models.BillingCharge

	err := b.inWorkspace(ctx, invoice.WorkspaceID, func(ctx context.Context, q *models.Queries) error {
		var err error
		charge, err = q.CreateBillingInvoiceCharge(ctx, models.CreateBillingInvoiceChargeParams{
			WorkspaceID: invoice.WorkspaceID, Gateway: b.Gateway.Name(),
			Reference: reference(kindInvoice, invoice.WorkspaceID), AmountMinor: invoice.TotalMinor,
			Currency: invoice.Currency, PaymentMethodID: &card.ID, InvoiceID: &invoice.ID,
		})

		return err
	})
	if err != nil {
		return models.BillingCharge{}, fmt.Errorf("record invoice charge: %w", err)
	}

	return charge, nil
}

/*
settleInvoice marks the invoice paid with the card, and makes the card
the default, since it is the one that works.
*/
func (b *Billing) settleInvoice(
	ctx context.Context, invoice models.BillingInvoice, card models.BillingPaymentMethod, paidAt *time.Time,
) error {
	if paidAt == nil {
		paidAt = new(b.Clock.Now())
	}

	if err := b.recordAttempt(ctx, invoice, models.RecordBillingInvoiceAttemptParams{
		Status: InvoicePaid, PaidAt: paidAt, PaidWithID: &card.ID,
	}); err != nil {
		return err
	}

	if err := b.inWorkspace(ctx, invoice.WorkspaceID, func(ctx context.Context, q *models.Queries) error {
		return b.makeDefault(ctx, q, card)
	}); err != nil {
		return err
	}

	if err := b.settled(ctx, invoice.WorkspaceID); err != nil {
		return err
	}

	return b.sendReceipt(ctx, invoice.ID, invoice.WorkspaceID, card)
}

func (b *Billing) recordAttempt(
	ctx context.Context, invoice models.BillingInvoice, params models.RecordBillingInvoiceAttemptParams,
) error {
	params.ID = invoice.ID
	params.Now = new(b.Clock.Now())

	return b.inWorkspace(ctx, invoice.WorkspaceID, func(ctx context.Context, q *models.Queries) error {
		_, err := q.RecordBillingInvoiceAttempt(ctx, params)
		if err != nil {
			return fmt.Errorf("record invoice attempt: %w", err)
		}

		return nil
	})
}

/*
Invoices returns the workspace's invoices, newest first.
*/
func (b *Billing) Invoices(ctx context.Context, m authz.Membership) ([]models.BillingInvoice, error) {
	if !m.Can("billing:read") {
		return nil, exceptions.ErrForbidden
	}

	var out []models.BillingInvoice

	err := b.inWorkspace(ctx, m.Workspace.ID, func(ctx context.Context, q *models.Queries) error {
		var err error
		out, err = q.ListBillingInvoices(ctx, models.ListBillingInvoicesParams{
			WorkspaceID: m.Workspace.ID, RowLimit: 120,
		})

		return err
	})

	return out, err
}

/*
ShowInvoice returns one of the workspace's invoices with its lines.
*/
func (b *Billing) ShowInvoice(ctx context.Context, m authz.Membership, invoiceID ids.UUID) (Invoice, error) {
	if !m.Can("billing:read") {
		return Invoice{}, exceptions.ErrForbidden
	}

	var out Invoice

	err := b.inWorkspace(ctx, m.Workspace.ID, func(ctx context.Context, q *models.Queries) error {
		invoice, err := q.GetBillingInvoice(ctx, models.GetBillingInvoiceParams{
			WorkspaceID: m.Workspace.ID, ID: invoiceID,
		})
		if errors.Is(err, database.ErrNotFound) {
			return exceptions.ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("find invoice: %w", err)
		}

		lines, err := q.ListBillingInvoiceLines(ctx, models.ListBillingInvoiceLinesParams{
			WorkspaceID: m.Workspace.ID, InvoiceID: invoiceID,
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
HasPaid reports whether the workspace has paid an invoice: the driver
behind contracts.BillingStatus.
*/
func (b *Billing) HasPaid(ctx context.Context, workspaceID ids.UUID) (bool, error) {
	var paid int64

	err := b.inWorkspace(ctx, workspaceID, func(ctx context.Context, q *models.Queries) error {
		var err error
		paid, err = q.CountPaidBillingInvoices(ctx, workspaceID)

		return err
	})

	return paid > 0, err
}
