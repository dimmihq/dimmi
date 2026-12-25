-- name: CreateArticleCapture :one
-- CreateArticleCapture opens a capture that is about to be taken.
INSERT INTO article_captures (
    workspace_id, connection_id, ai_run_id, created_by_member_id, description, created_at, updated_at
) VALUES (
    @workspace_id, @connection_id, @ai_run_id, @created_by_member_id, @description, @now::timestamptz,
    @now::timestamptz
)
RETURNING *;

-- name: FindArticleCapture :one
-- FindArticleCapture returns one capture.
SELECT * FROM article_captures WHERE workspace_id = @workspace_id AND id = @id;

-- name: LockArticleCapture :one
-- LockArticleCapture returns one capture and holds it until the
-- transaction ends.
SELECT * FROM article_captures WHERE workspace_id = @workspace_id AND id = @id FOR UPDATE;

-- name: ListArticleCapturesByPath :many
-- ListArticleCapturesByPath returns the captures behind pictures, by any
-- address a picture of theirs was ever served at.
SELECT * FROM article_captures
WHERE workspace_id = @workspace_id AND paths && @paths::text[]
ORDER BY created_at, id;

-- name: FinishArticleCapture :one
-- FinishArticleCapture stores a picture that was taken, the first time
-- or again.
UPDATE article_captures SET
    status = 'ready', failure = NULL, page_title = @page_title, page_address = @page_address,
    original_path = @original_path, paths = paths || @path::text, width = @width, height = @height, scale = @scale,
    marks = @marks, crop = @crop, elements = @elements, recipe = @recipe, taken_at = @now::timestamptz, updated_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND id = @id
RETURNING *;

-- name: FailArticleCapture :one
-- FailArticleCapture says why a picture could not be taken.
UPDATE article_captures SET status = 'failed', failure = @failure, updated_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND id = @id
RETURNING *;

-- name: MarkArticleCapture :one
-- MarkArticleCapture stores new marks and crop, and the picture drawn
-- with them.
UPDATE article_captures SET
    marks = @marks, crop = @crop, recipe = recipe || '{"edited": true}', paths = paths || @path::text, updated_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND id = @id
RETURNING *;

-- name: DetachArticleCaptures :exec
-- DetachArticleCaptures forgets which product the captures are of, once
-- it is no longer connected. The pictures stay.
UPDATE article_captures SET connection_id = NULL, updated_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND connection_id = @connection_id;
