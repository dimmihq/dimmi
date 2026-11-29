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

-- name: SetBillingCurrency :one
-- SetBillingCurrency changes the currency the workspace is billed in.
UPDATE billing_accounts SET currency = @currency, updated_at = @now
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
    gateway, event, kind, reference, refund_status, metadata, dedupe_key, payload
) VALUES (
    @gateway, @event, @kind, @reference, @refund_status, @metadata, @dedupe_key, @payload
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
