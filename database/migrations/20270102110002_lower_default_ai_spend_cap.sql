-- migrate: phase=expand
-- New workspaces start with a $10 monthly AI spend cap instead of $25.

-- +goose Up
ALTER TABLE workspace_ai_settings ALTER COLUMN monthly_spend_cap_micros SET DEFAULT 10000000;

-- +goose Down
ALTER TABLE workspace_ai_settings ALTER COLUMN monthly_spend_cap_micros SET DEFAULT 25000000;
