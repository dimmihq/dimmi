-- migrate: phase=expand
-- A phone running the dimmi app registers for push once for notifications
-- and once for calls, which ring instead.

-- +goose Up
ALTER TABLE push_subscriptions ADD COLUMN IF NOT EXISTS purpose text NOT NULL DEFAULT 'notifications'
    CHECK (purpose IN ('notifications', 'calls'));

-- +goose Down
ALTER TABLE push_subscriptions DROP COLUMN IF EXISTS purpose;
