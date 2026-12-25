-- migrate: phase=expand
-- Voice calls are off until an admin turns them on and confirms the site
-- is not for children and gives no medical advice, which the voice
-- provider's terms do not allow.

-- +goose Up
ALTER TABLE widget_settings
    ADD COLUMN IF NOT EXISTS calls_enabled boolean NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS calls_voice text,
    ADD COLUMN IF NOT EXISTS calls_confirmed_at timestamptz;

-- +goose Down
ALTER TABLE widget_settings
    DROP COLUMN IF EXISTS calls_confirmed_at,
    DROP COLUMN IF EXISTS calls_voice,
    DROP COLUMN IF EXISTS calls_enabled;
