-- migrate: phase=expand
-- A phone running the dimmi app registers for push like a browser does,
-- through dimmi's relay. It registers once for notifications and once for
-- calls, which ring instead.

-- +goose Up
ALTER TABLE push_subscriptions DROP CONSTRAINT IF EXISTS push_subscriptions_platform_check;
ALTER TABLE push_subscriptions ADD CONSTRAINT push_subscriptions_platform_check
    CHECK (platform IN ('apple', 'google', 'mozilla', 'microsoft', 'dimmi', 'other'));
ALTER TABLE push_subscriptions ADD COLUMN IF NOT EXISTS purpose text NOT NULL DEFAULT 'notifications'
    CHECK (purpose IN ('notifications', 'calls'));

-- +goose Down
DELETE FROM push_subscriptions WHERE platform = 'dimmi';
ALTER TABLE push_subscriptions DROP COLUMN IF EXISTS purpose;
ALTER TABLE push_subscriptions DROP CONSTRAINT IF EXISTS push_subscriptions_platform_check;
ALTER TABLE push_subscriptions ADD CONSTRAINT push_subscriptions_platform_check
    CHECK (platform IN ('apple', 'google', 'mozilla', 'microsoft', 'other'));
