-- migrate: phase=contract
-- A phone running the dimmi app registers for push like a browser does,
-- through dimmi's relay, so a subscription's platform may now be dimmi.
-- Widening the check replaces it, which the lint counts as a contract
-- change; no code relies on the narrower check.

-- +goose Up
ALTER TABLE push_subscriptions
    DROP CONSTRAINT push_subscriptions_platform_check,
    ADD CONSTRAINT push_subscriptions_platform_check
        CHECK (platform IN ('apple', 'google', 'mozilla', 'microsoft', 'dimmi', 'other'));

-- +goose Down
DELETE FROM push_subscriptions WHERE platform = 'dimmi';
ALTER TABLE push_subscriptions
    DROP CONSTRAINT push_subscriptions_platform_check,
    ADD CONSTRAINT push_subscriptions_platform_check
        CHECK (platform IN ('apple', 'google', 'mozilla', 'microsoft', 'other'));
