-- migrate: phase=expand
-- In the mobile app Operator drafts a reply when a teammate opens a
-- conversation that waits for one. It is on until an admin turns it off.

-- +goose Up
ALTER TABLE operator_settings ADD COLUMN IF NOT EXISTS draft_on_open boolean NOT NULL DEFAULT true;

-- +goose Down
ALTER TABLE operator_settings DROP COLUMN IF EXISTS draft_on_open;
