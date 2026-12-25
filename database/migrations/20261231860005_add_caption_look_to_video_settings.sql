-- migrate: phase=expand
-- How captions look in a workspace's videos, so they fit its brand: the
-- font, the size, the color of the words and that of the box behind them,
-- or none for no box.

-- +goose Up
ALTER TABLE video_settings
    ADD COLUMN caption_font text NOT NULL DEFAULT 'inter',
    ADD COLUMN caption_size text NOT NULL DEFAULT 'medium',
    ADD COLUMN caption_color text NOT NULL DEFAULT '#ffffff',
    ADD COLUMN caption_box text NOT NULL DEFAULT '#0a0e18';

-- +goose Down
ALTER TABLE video_settings
    DROP COLUMN caption_font,
    DROP COLUMN caption_size,
    DROP COLUMN caption_color,
    DROP COLUMN caption_box;
