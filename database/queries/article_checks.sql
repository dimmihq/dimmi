-- name: ListArticlesToCheck :many
-- ListArticlesToCheck returns the published articles whose facts are due
-- a check: never checked first, then the longest ago. One that changed
-- since its check is due sooner than one that did not.
SELECT * FROM articles
WHERE workspace_id = @workspace_id AND status = 'published' AND deleted_at IS NULL
  AND (fact_checked_at IS NULL OR fact_checked_at < @checked_before::timestamptz
    OR (fact_checked_hash IS DISTINCT FROM content_hash AND fact_checked_at < @changed_before::timestamptz))
ORDER BY fact_checked_at NULLS FIRST, updated_at, id
LIMIT @row_limit;

-- name: CountArticlesToCheck :one
-- CountArticlesToCheck counts the articles ListArticlesToCheck lists,
-- and all the published ones.
SELECT count(*) FILTER (WHERE fact_checked_at IS NULL OR fact_checked_at < @checked_before::timestamptz
    OR (fact_checked_hash IS DISTINCT FROM content_hash AND fact_checked_at < @changed_before::timestamptz)) AS due,
  count(*) AS published
FROM articles
WHERE workspace_id = @workspace_id AND status = 'published' AND deleted_at IS NULL;

-- name: CreateArticleCheck :exec
-- CreateArticleCheck keeps one check of an article's facts.
INSERT INTO article_checks (workspace_id, article_id, ai_run_id, result, facts, unchecked, created_at)
VALUES (@workspace_id, @article_id, @ai_run_id, @result, @facts, @unchecked, @now::timestamptz);

-- name: SetArticleFactCheck :exec
-- SetArticleFactCheck notes on the article when its facts were last
-- checked, what came of it, and the text that was checked.
UPDATE articles SET fact_checked_at = @now::timestamptz, fact_check_result = @result::text,
    fact_checked_hash = content_hash
WHERE workspace_id = @workspace_id AND id = @id;
