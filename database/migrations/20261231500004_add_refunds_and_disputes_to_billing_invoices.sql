-- migrate: phase=expand
-- Refunds and disputes are handled in the payment gateway's dashboard;
-- dimmi only hears about them. A kept gateway event carries the amount a
-- refund returned and where a dispute stands. An invoice adds up what
-- was refunded on it, and keeps where a dispute on its payment stands:
-- none, open, won (the payment stands) or lost (it was returned).

-- +goose Up
ALTER TABLE billing_gateway_events ADD COLUMN amount_minor bigint NOT NULL DEFAULT 0;
ALTER TABLE billing_gateway_events ADD COLUMN dispute_status text NOT NULL DEFAULT '';

ALTER TABLE billing_invoices ADD COLUMN refunded_minor bigint NOT NULL DEFAULT 0
    CHECK (refunded_minor >= 0);
ALTER TABLE billing_invoices ADD COLUMN refunded_at timestamptz;
ALTER TABLE billing_invoices ADD COLUMN dispute_status text NOT NULL DEFAULT 'none'
    CHECK (dispute_status IN ('none', 'open', 'won', 'lost'));
ALTER TABLE billing_invoices ADD COLUMN disputed_at timestamptz;

-- +goose Down
ALTER TABLE billing_invoices DROP COLUMN disputed_at;
ALTER TABLE billing_invoices DROP COLUMN dispute_status;
ALTER TABLE billing_invoices DROP COLUMN refunded_at;
ALTER TABLE billing_invoices DROP COLUMN refunded_minor;
ALTER TABLE billing_gateway_events DROP COLUMN dispute_status;
ALTER TABLE billing_gateway_events DROP COLUMN amount_minor;
