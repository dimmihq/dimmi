-- migrate: phase=expand
-- Price book 2027-01 gives its free AI credits once too, not every month.
-- free_credit_micros is what the runs of the closed months cost on dimmi's
-- models, in US dollar micros, so deleting old runs never gives any back.

-- +goose Up
ALTER TABLE billing_accounts ADD COLUMN free_credit_micros bigint NOT NULL DEFAULT 0 CHECK (free_credit_micros >= 0);

-- +goose Down
ALTER TABLE billing_accounts DROP COLUMN free_credit_micros;
