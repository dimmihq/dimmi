-- migrate: phase=expand
-- Price book 2027-02 charges a monthly plan that includes conversations,
-- and every workspace moves to it. A workspace starts free; free_ended_at
-- is when that ended, by its free conversations or its free days running
-- out. plan_started_at is when the plan began, once it also had a card,
-- and plan_billed_until the end of the last month the plan was billed for.

-- +goose Up
ALTER TABLE billing_accounts ADD COLUMN free_ended_at timestamptz;
ALTER TABLE billing_accounts ADD COLUMN plan_started_at timestamptz;
ALTER TABLE billing_accounts ADD COLUMN plan_billed_until timestamptz;
UPDATE billing_accounts SET price_book = '2027-02' WHERE price_book = '2027-01';

-- +goose Down
UPDATE billing_accounts SET price_book = '2027-01' WHERE price_book = '2027-02';
ALTER TABLE billing_accounts DROP COLUMN plan_billed_until;
ALTER TABLE billing_accounts DROP COLUMN plan_started_at;
ALTER TABLE billing_accounts DROP COLUMN free_ended_at;
