-- migrate: phase=expand
-- Where the buttons, fields and texts of the page are in a screenshot, so
-- a teammate who marks it can click one instead of drawing around it.

-- +goose Up
ALTER TABLE article_captures ADD COLUMN elements jsonb NOT NULL DEFAULT '[]';

-- +goose Down
ALTER TABLE article_captures DROP COLUMN elements;
