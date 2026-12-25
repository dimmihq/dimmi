-- migrate: phase=expand
-- Voice calls are off until an admin turns them on. dimmi reviews
-- businesses by hand, because the voice provider's terms allow neither
-- sites for children nor medical advice, and sets calls_blocked_at to
-- take calls away from a workspace. No screen or API writes that column.

-- +goose Up
ALTER TABLE widget_settings
    ADD COLUMN IF NOT EXISTS calls_enabled boolean NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS calls_voice text;

ALTER TABLE workspaces ADD COLUMN IF NOT EXISTS calls_blocked_at timestamptz;

-- +goose Down
ALTER TABLE workspaces DROP COLUMN IF EXISTS calls_blocked_at;

ALTER TABLE widget_settings
    DROP COLUMN IF EXISTS calls_voice,
    DROP COLUMN IF EXISTS calls_enabled;
