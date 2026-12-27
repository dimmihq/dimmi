-- migrate: phase=expand
-- +goose Up
ALTER TABLE video_settings ALTER COLUMN presenter_style SET DEFAULT 'panel';
UPDATE video_settings SET presenter_style = 'panel' WHERE presenter = '';

-- +goose Down
ALTER TABLE video_settings ALTER COLUMN presenter_style SET DEFAULT 'desk';
