-- name: GetBillingAccount :one
-- GetBillingAccount returns the workspace's billing account.
SELECT * FROM billing_accounts WHERE workspace_id = @workspace_id;

-- name: EnsureBillingAccount :one
-- EnsureBillingAccount returns the workspace's billing account, opening
-- it on the price book and in the currency given when it has none yet.
INSERT INTO billing_accounts (workspace_id, price_book, currency, gateway)
VALUES (@workspace_id, @price_book, @currency, @gateway)
ON CONFLICT (workspace_id) DO UPDATE SET workspace_id = excluded.workspace_id
RETURNING *;

-- name: LockBillingAccount :one
-- LockBillingAccount returns the workspace's billing account, locked for
-- the transaction.
SELECT * FROM billing_accounts WHERE workspace_id = @workspace_id FOR UPDATE;

-- name: UpdateBillingAccount :one
-- UpdateBillingAccount changes what the workspace's billing is set to:
-- its currency and the details its invoices print. A null leaves a
-- value as it is.
UPDATE billing_accounts SET
    currency = coalesce(sqlc.narg(currency), currency),
    billing_email = CASE WHEN @set_billing_email::boolean THEN nullif(@billing_email::text, '')
        ELSE billing_email END,
    legal_name = coalesce(sqlc.narg(legal_name), legal_name),
    address = coalesce(sqlc.narg(address), address),
    country = coalesce(sqlc.narg(country), country),
    tax_id = coalesce(sqlc.narg(tax_id), tax_id),
    updated_at = @now
WHERE workspace_id = @workspace_id
RETURNING *;

-- name: MarkBillingCardOnFile :one
-- MarkBillingCardOnFile records that the workspace saved a card: its
-- customer at the gateway, and a status of card_on_file unless it is
-- past due or suspended.
UPDATE billing_accounts SET
    gateway_customer_id = coalesce(sqlc.narg(gateway_customer_id), gateway_customer_id),
    status = CASE WHEN status = 'free' THEN 'card_on_file' ELSE status END,
    card_required_at = NULL,
    ai_paused_at = NULL,
    updated_at = @now
WHERE workspace_id = @workspace_id
RETURNING *;

-- name: ListBillingPaymentMethods :many
-- ListBillingPaymentMethods returns the workspace's saved cards, the
-- default first.
SELECT * FROM billing_payment_methods
WHERE workspace_id = @workspace_id AND deactivated_at IS NULL
ORDER BY is_default DESC, created_at DESC;

-- name: SaveBillingPaymentMethod :one
-- SaveBillingPaymentMethod saves a card, or refreshes the one already
-- saved with the same fingerprint, and makes it the default.
INSERT INTO billing_payment_methods (
    workspace_id, gateway, token_encrypted, fingerprint, email, currency,
    brand, last4, exp_month, exp_year, bank, country_code, is_default
) VALUES (
    @workspace_id, @gateway, @token_encrypted, @fingerprint, @email, @currency,
    @brand, @last4, @exp_month, @exp_year, @bank, @country_code, true
)
ON CONFLICT (workspace_id, gateway, fingerprint, currency) WHERE deactivated_at IS NULL DO UPDATE SET
    token_encrypted = excluded.token_encrypted,
    email = excluded.email,
    exp_month = excluded.exp_month,
    exp_year = excluded.exp_year,
    is_default = true,
    updated_at = now()
RETURNING *;

-- name: ClearOtherDefaultPaymentMethods :exec
-- ClearOtherDefaultPaymentMethods leaves the card given as the only
-- default.
UPDATE billing_payment_methods SET is_default = false, updated_at = @now
WHERE workspace_id = @workspace_id AND id <> @keep_id AND is_default;

-- name: CreateBillingCharge :one
-- CreateBillingCharge records an attempt to take money.
INSERT INTO billing_charges (workspace_id, gateway, kind, reference, amount_minor, currency)
VALUES (@workspace_id, @gateway, @kind, @reference, @amount_minor, @currency)
RETURNING *;

-- name: SetBillingChargeCheckout :exec
-- SetBillingChargeCheckout keeps the hosted page the charge is paid on.
UPDATE billing_charges SET checkout_url = @checkout_url, updated_at = @now
WHERE id = @id;

-- name: LockBillingChargeByReference :one
-- LockBillingChargeByReference returns the workspace's charge with the
-- reference, locked for the transaction.
SELECT * FROM billing_charges
WHERE workspace_id = @workspace_id AND gateway = @gateway AND reference = @reference
FOR UPDATE;

-- name: FinishBillingCharge :one
-- FinishBillingCharge records how the charge ended at the gateway.
UPDATE billing_charges SET
    status = @status,
    gateway_response = @gateway_response,
    payment_method_id = coalesce(sqlc.narg(payment_method_id), payment_method_id),
    paid_at = coalesce(sqlc.narg(paid_at), paid_at),
    updated_at = @now
WHERE id = @id
RETURNING *;

-- name: SetBillingChargeRefund :exec
-- SetBillingChargeRefund records how the charge's refund stands. A
-- processed or failed refund is final, so an older pending update never
-- overwrites it.
UPDATE billing_charges SET refund_status = @refund_status, updated_at = @now
WHERE id = @id AND refund_status NOT IN ('processed', 'failed');

-- name: CreateBillingGatewayEvent :one
-- CreateBillingGatewayEvent keeps a signed webhook. A resend of one
-- already kept returns no row.
INSERT INTO billing_gateway_events (
    gateway, event, kind, reference, refund_status, metadata, dedupe_key, payload, amount_minor, dispute_status
) VALUES (
    @gateway, @event, @kind, @reference, @refund_status, @metadata, @dedupe_key, @payload, @amount_minor,
    @dispute_status
)
ON CONFLICT (gateway, dedupe_key) DO NOTHING
RETURNING *;

-- name: StartBillingGatewayEvent :one
-- StartBillingGatewayEvent claims a kept webhook for processing.
UPDATE billing_gateway_events SET attempts = attempts + 1
WHERE id = @id AND status = 'pending'
RETURNING *;

-- name: FinishBillingGatewayEvent :exec
-- FinishBillingGatewayEvent records how processing the webhook ended.
UPDATE billing_gateway_events SET status = @status, error = @error, processed_at = @now
WHERE id = @id;

-- name: LockBillingPaymentMethod :one
-- LockBillingPaymentMethod returns one of the workspace's saved cards,
-- locked for the transaction.
SELECT * FROM billing_payment_methods
WHERE workspace_id = @workspace_id AND id = @id AND deactivated_at IS NULL
FOR UPDATE;

-- name: MakeBillingPaymentMethodDefault :exec
-- MakeBillingPaymentMethodDefault makes the card the one charged first.
UPDATE billing_payment_methods SET is_default = true, updated_at = @now
WHERE workspace_id = @workspace_id AND id = @id;

-- name: DeactivateBillingPaymentMethod :exec
-- DeactivateBillingPaymentMethod removes a saved card. The row stays,
-- so charges made with it still name it.
UPDATE billing_payment_methods SET deactivated_at = @now, is_default = false, updated_at = @now
WHERE workspace_id = @workspace_id AND id = @id;

-- name: RequireBillingCard :execrows
-- RequireBillingCard records that the workspace must add a card before
-- its dashboard opens again. A workspace with a card, or already asked,
-- is left as it is.
UPDATE billing_accounts AS a SET card_required_at = @now, updated_at = @now
WHERE a.workspace_id = @workspace_id
    AND a.card_required_at IS NULL
    AND NOT EXISTS (
        SELECT 1 FROM billing_payment_methods AS p
        WHERE p.workspace_id = a.workspace_id AND p.deactivated_at IS NULL
    );

-- name: LiftBillingCardGate :exec
-- LiftBillingCardGate lets the workspace go on without a card: its
-- dashboard opens and its AI agent answers again.
UPDATE billing_accounts SET card_required_at = NULL, ai_paused_at = NULL, updated_at = @now
WHERE workspace_id = @workspace_id AND (card_required_at IS NOT NULL OR ai_paused_at IS NOT NULL);

-- name: RecordBillingFreeNotice :execrows
-- RecordBillingFreeNotice records that the workspace heard it used the
-- percent of its free conversations, unless it already heard as much.
-- A notice with a month is from when they came back monthly, and does
-- not count.
UPDATE billing_accounts SET free_notice_month = NULL, free_notice_percent = @percent, updated_at = @now
WHERE workspace_id = @workspace_id
    AND (free_notice_month IS NOT NULL OR free_notice_percent < @percent);

-- name: PauseBillingAI :execrows
-- PauseBillingAI stops the AI agent of a workspace that used up its free
-- conversations, until it adds a card. A workspace with a card, or
-- already paused, is left as it is.
UPDATE billing_accounts AS a SET ai_paused_at = @now, updated_at = @now
WHERE a.workspace_id = @workspace_id
    AND a.ai_paused_at IS NULL
    AND NOT EXISTS (
        SELECT 1 FROM billing_payment_methods AS p
        WHERE p.workspace_id = a.workspace_id AND p.deactivated_at IS NULL
    );

-- name: BillingAIPaused :one
-- BillingAIPaused reports whether the workspace's AI agent waits for a
-- card. One that never opened billing does not.
SELECT EXISTS (
    SELECT 1 FROM billing_accounts WHERE workspace_id = @workspace_id AND ai_paused_at IS NOT NULL
)::boolean;

-- name: CloseBillingFreeMonth :exec
-- CloseBillingFreeMonth records how much of what is given free once is
-- used by the end of a closed month: the conversations, and what runs
-- cost on dimmi's models.
UPDATE billing_accounts SET free_used = @free_used, free_credit_micros = @free_credit_micros, free_used_until = @until, updated_at = @now
WHERE workspace_id = @workspace_id;

-- name: EndBillingFreeStart :execrows
-- EndBillingFreeStart records when the workspace's free start ended. One
-- that already ended keeps its time.
UPDATE billing_accounts SET free_ended_at = @ended_at, updated_at = @now
WHERE workspace_id = @workspace_id AND free_ended_at IS NULL;

-- name: RecordBillingPlanCharge :exec
-- RecordBillingPlanCharge records that the plan is billed until the time,
-- and when it started, the first time it is.
UPDATE billing_accounts SET
    plan_started_at = coalesce(plan_started_at, @started_at),
    plan_billed_until = @billed_until,
    updated_at = @now
WHERE workspace_id = @workspace_id;
