-- migrate: phase=expand
-- A workspace without a card hears when it has used half, most and all
-- of the month's free conversations. The account keeps the month of the
-- last notice and how far along it was, so each one goes out once.

-- +goose Up
ALTER TABLE billing_accounts ADD COLUMN free_notice_month date;
ALTER TABLE billing_accounts ADD COLUMN free_notice_percent integer NOT NULL DEFAULT 0
    CHECK (free_notice_percent BETWEEN 0 AND 100);

-- +goose Down
ALTER TABLE billing_accounts DROP COLUMN free_notice_percent;
ALTER TABLE billing_accounts DROP COLUMN free_notice_month;
