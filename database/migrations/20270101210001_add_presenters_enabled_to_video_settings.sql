-- migrate: phase=expand
-- +goose Up
-- Whether the workspace turned presenters on or off; null when it never
-- chose. They then work only on a server that brings its own key for them.
ALTER TABLE video_settings ADD COLUMN presenters_enabled boolean;

-- +goose Down
ALTER TABLE video_settings DROP COLUMN presenters_enabled;
