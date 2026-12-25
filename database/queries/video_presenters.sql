-- name: CreateVideoPresenter :one
-- CreateVideoPresenter opens a presenter that is about to be drawn.
INSERT INTO video_presenters (workspace_id, created_by_member_id, description, created_at, updated_at)
VALUES (@workspace_id, @created_by_member_id, @description, @now::timestamptz, @now::timestamptz)
RETURNING *;

-- name: FindVideoPresenter :one
-- FindVideoPresenter returns one presenter.
SELECT * FROM video_presenters WHERE workspace_id = @workspace_id AND id = @id;

-- name: ListVideoPresenters :many
-- ListVideoPresenters returns a workspace's own presenters, oldest first.
SELECT * FROM video_presenters WHERE workspace_id = @workspace_id ORDER BY created_at, id;

-- name: DrawnVideoPresenter :one
-- DrawnVideoPresenter stores the pictures to choose from.
UPDATE video_presenters SET status = 'choosing', failure = NULL, options = @options, updated_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND id = @id
RETURNING *;

-- name: FailVideoPresenter :one
-- FailVideoPresenter says why a presenter could not be drawn.
UPDATE video_presenters SET status = 'failed', failure = @failure, updated_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND id = @id
RETURNING *;

-- name: ChooseVideoPresenter :one
-- ChooseVideoPresenter keeps one of the pictures under a name.
UPDATE video_presenters SET
    status = 'ready', name = @name, picture = @picture::text, updated_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND id = @id
RETURNING *;

-- name: DeleteVideoPresenter :execrows
-- DeleteVideoPresenter forgets a presenter.
DELETE FROM video_presenters WHERE workspace_id = @workspace_id AND id = @id;

-- name: DismissVideoPresenter :exec
-- DismissVideoPresenter has nobody present the videos when the settings
-- still name a presenter that is gone.
UPDATE video_settings SET presenter = '', updated_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND presenter = @presenter;

-- name: CountVideoVersions :one
-- CountVideoVersions counts the videos made for a workspace, each new
-- recording as one more.
SELECT coalesce(sum(cardinality(paths)), 0)::bigint FROM article_videos WHERE workspace_id = @workspace_id;
