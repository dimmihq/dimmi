-- migrate: phase=expand
-- What an article tells search engines and link previews (its search
-- title, its picture and whether search engines skip it) is part of its
-- working copy, on articles.seo. Each version keeps its own copy, so
-- those settings go live when the article is published, and come back
-- when a version is restored.

-- +goose Up
ALTER TABLE article_versions ADD COLUMN seo jsonb NOT NULL DEFAULT '{}';

-- +goose Down
ALTER TABLE article_versions DROP COLUMN seo;
