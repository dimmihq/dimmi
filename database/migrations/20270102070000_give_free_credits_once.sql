-- migrate: phase=expand
-- Price book 2027-01 gives its free AI credits once too, not every month.
-- free_credit_micros is what the runs of the closed months cost on dimmi's
-- models, in US dollar micros, so deleting old runs never gives any back.
-- Price book 2026-12, the last with a monthly allowance, is gone, so an
-- account an older server opened on it during a release moves too.

-- +goose Up
ALTER TABLE billing_accounts ADD COLUMN free_credit_micros bigint NOT NULL DEFAULT 0 CHECK (free_credit_micros >= 0);

UPDATE billing_accounts SET price_book = '2027-01' WHERE price_book = '2026-12';

-- +goose Down
ALTER TABLE billing_accounts DROP COLUMN free_credit_micros;
