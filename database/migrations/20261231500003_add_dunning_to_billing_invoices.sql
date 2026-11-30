-- migrate: phase=expand
-- An invoice every card declined is past due. dimmi tries again 1, 3, 7
-- and 15 days after the first decline, and suspends the workspace when
-- the last try fails. past_due_since is when the first decline came,
-- which the schedule counts from; next_attempt_at is when it tries next.

-- +goose Up
ALTER TABLE billing_invoices ADD COLUMN past_due_since timestamptz;
ALTER TABLE billing_invoices ADD COLUMN next_attempt_at timestamptz;

-- +goose Down
ALTER TABLE billing_invoices DROP COLUMN next_attempt_at;
ALTER TABLE billing_invoices DROP COLUMN past_due_since;
