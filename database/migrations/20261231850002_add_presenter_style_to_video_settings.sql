-- migrate: phase=expand
-- +goose Up
ALTER TABLE video_settings ADD COLUMN presenter_style text NOT NULL DEFAULT 'desk';

-- +goose Down
ALTER TABLE video_settings DROP COLUMN presenter_style;
