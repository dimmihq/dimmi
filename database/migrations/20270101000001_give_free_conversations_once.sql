-- migrate: phase=expand
-- Price book 2027-01 gives its free conversations once, not every month,
-- and every workspace moves to it. What a workspace used before the move
-- counts. free_used is how many of them the closed months used, and
-- free_used_until the end of the last of those months, so deleting old
-- conversations never gives any back. ai_paused_at is when a workspace
-- without a card went past them, which stops its AI agent until a card
-- is added.

-- +goose Up
ALTER TABLE billing_accounts ADD COLUMN free_used bigint NOT NULL DEFAULT 0 CHECK (free_used >= 0);
ALTER TABLE billing_accounts ADD COLUMN free_used_until timestamptz;
ALTER TABLE billing_accounts ADD COLUMN ai_paused_at timestamptz;
UPDATE billing_accounts SET price_book = '2027-01' WHERE price_book = '2026-12';

-- +goose Down
UPDATE billing_accounts SET price_book = '2026-12' WHERE price_book = '2027-01';
ALTER TABLE billing_accounts DROP COLUMN ai_paused_at;
ALTER TABLE billing_accounts DROP COLUMN free_used_until;
ALTER TABLE billing_accounts DROP COLUMN free_used;
