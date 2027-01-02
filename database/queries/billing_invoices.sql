-- name: CreateBillingInvoice :one
-- CreateBillingInvoice records an invoice with the next number: a closed
-- month's, or the first charge of a plan. One already made for the period
-- returns no row.
INSERT INTO billing_invoices (
    workspace_id, number, period_start, period_end, currency, price_book, status,
    subtotal_minor, total_minor, details, kind
) VALUES (
    @workspace_id, 'DIM-' || lpad(nextval('billing_invoice_numbers')::text, 6, '0'),
    @period_start, @period_end, @currency, @price_book, @status, @subtotal_minor, @total_minor, @details, @kind
)
ON CONFLICT (workspace_id, period_start, kind) DO NOTHING
RETURNING *;

-- name: CreateBillingInvoiceLine :exec
-- CreateBillingInvoiceLine adds a line to an invoice.
INSERT INTO billing_invoice_lines (
    invoice_id, workspace_id, position, kind, description, quantity, rate, amount_minor
) VALUES (
    @invoice_id, @workspace_id, @position, @kind, @description, @quantity, @rate, @amount_minor
);

-- name: ListCarriedBillingInvoices :many
-- ListCarriedBillingInvoices returns the workspace's carried invoices in a
-- currency not yet rolled into a later one, oldest first, locked.
SELECT * FROM billing_invoices
WHERE workspace_id = @workspace_id AND status = 'carried' AND rolled_into_id IS NULL
  AND currency = @currency AND period_start < @before
ORDER BY period_start
FOR UPDATE;

-- name: RollBillingInvoice :exec
-- RollBillingInvoice marks a carried invoice as rolled into a later one.
UPDATE billing_invoices SET rolled_into_id = @rolled_into_id, updated_at = @now
WHERE id = @id;

-- name: ListBillingInvoices :many
-- ListBillingInvoices returns the workspace's invoices, newest first.
SELECT * FROM billing_invoices WHERE workspace_id = @workspace_id
ORDER BY period_start DESC
LIMIT @row_limit;

-- name: GetBillingInvoice :one
-- GetBillingInvoice returns one of the workspace's invoices.
SELECT * FROM billing_invoices WHERE workspace_id = @workspace_id AND id = @id;

-- name: LockBillingInvoice :one
-- LockBillingInvoice returns one of the workspace's invoices, locked.
SELECT * FROM billing_invoices WHERE workspace_id = @workspace_id AND id = @id FOR UPDATE;

-- name: ListBillingInvoiceLines :many
-- ListBillingInvoiceLines returns an invoice's lines in order.
SELECT * FROM billing_invoice_lines WHERE workspace_id = @workspace_id AND invoice_id = @invoice_id
ORDER BY position;

-- name: RecordBillingInvoiceAttempt :one
-- RecordBillingInvoiceAttempt records how an attempt to charge an invoice
-- ended: paid with a card, waiting on the customer at a checkout, or
-- past due once every card failed.
UPDATE billing_invoices SET
    status = @status,
    attempts = attempts + 1,
    last_attempt_at = @now,
    paid_at = sqlc.narg(paid_at),
    next_attempt_at = NULL,
    paid_with_id = sqlc.narg(paid_with_id),
    checkout_url = sqlc.narg(checkout_url),
    updated_at = @now
WHERE id = @id
RETURNING *;

-- name: ListWorkspacesToInvoice :many
-- ListWorkspacesToInvoice returns the workspaces not deleted, the oldest
-- first. Each is invoiced inside its own scope, where its billing
-- account can be read and its opening date checked.
SELECT id FROM workspaces
WHERE deleted_at IS NULL
ORDER BY created_at;

-- name: CountPaidBillingInvoices :one
-- CountPaidBillingInvoices counts the workspace's paid invoices.
SELECT count(*)::bigint FROM billing_invoices WHERE workspace_id = @workspace_id AND status = 'paid';

-- name: CreateBillingInvoiceCharge :one
-- CreateBillingInvoiceCharge records an attempt to charge an invoice to a
-- card.
INSERT INTO billing_charges (
    workspace_id, gateway, kind, reference, amount_minor, currency, payment_method_id, invoice_id
) VALUES (
    @workspace_id, @gateway, 'invoice', @reference, @amount_minor, @currency, @payment_method_id, @invoice_id
)
RETURNING *;

-- name: ListBillingRecipients :many
-- ListBillingRecipients returns the active owners and admins who hear
-- about the workspace's invoices when it has no billing email.
SELECT sqlc.embed(u) FROM workspace_members m
JOIN users u ON u.id = m.user_id
WHERE m.workspace_id = @workspace_id AND m.role IN ('owner', 'admin') AND m.status = 'active'
ORDER BY m.created_at, m.id;

-- name: MarkBillingInvoicePastDue :one
-- MarkBillingInvoicePastDue records that every card declined the invoice:
-- since when, the first time, and when it is tried next.
UPDATE billing_invoices SET
    status = 'past_due',
    attempts = attempts + 1,
    last_attempt_at = @now,
    past_due_since = coalesce(past_due_since, @now),
    next_attempt_at = sqlc.narg(next_attempt_at),
    updated_at = @now
WHERE id = @id
RETURNING *;

-- name: ListUnpaidBillingInvoices :many
-- ListUnpaidBillingInvoices returns the workspace's invoices still waiting
-- to be paid, oldest first.
SELECT * FROM billing_invoices
WHERE workspace_id = @workspace_id AND status IN ('open', 'past_due')
ORDER BY period_start;

-- name: SetBillingAccountStatus :exec
-- SetBillingAccountStatus records where the workspace's billing stands.
UPDATE billing_accounts SET status = @status, updated_at = @now
WHERE workspace_id = @workspace_id;

-- name: RefundBillingInvoice :one
-- RefundBillingInvoice adds a refund the gateway finished to the invoice,
-- never past its total.
UPDATE billing_invoices SET
    refunded_minor = least(total_minor, refunded_minor + @amount_minor),
    refunded_at = @now,
    updated_at = @now
WHERE id = @id
RETURNING *;

-- name: SetBillingInvoiceDispute :one
-- SetBillingInvoiceDispute records where a dispute on the invoice's
-- payment stands. A late reminder never reopens a settled dispute.
UPDATE billing_invoices SET
    dispute_status = CASE
        WHEN @dispute_status::text = 'open' AND dispute_status IN ('won', 'lost') THEN dispute_status
        ELSE @dispute_status::text
    END,
    disputed_at = coalesce(disputed_at, @now),
    updated_at = @now
WHERE id = @id
RETURNING *;
