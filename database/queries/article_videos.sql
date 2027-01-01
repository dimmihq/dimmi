-- name: CreateArticleVideo :one
-- CreateArticleVideo opens a video that is about to be rehearsed.
INSERT INTO article_videos (
    workspace_id, connection_id, ai_run_id, created_by_member_id, kind, title, request, brief, created_at, updated_at
) VALUES (
    @workspace_id, @connection_id, @ai_run_id, @created_by_member_id, @kind, @title, @request, @brief, @now::timestamptz,
    @now::timestamptz
)
RETURNING *;

-- name: FindArticleVideo :one
-- FindArticleVideo returns one video.
SELECT * FROM article_videos WHERE workspace_id = @workspace_id AND id = @id;

-- name: ListArticleVideosByPath :many
-- ListArticleVideosByPath returns the videos behind addresses, by any
-- address a video of theirs was ever served at.
SELECT * FROM article_videos
WHERE workspace_id = @workspace_id AND paths && @paths::text[]
ORDER BY created_at, id;

-- name: MoveArticleVideo :one
-- MoveArticleVideo says where the making of a video is.
UPDATE article_videos SET status = @status, failure = NULL, updated_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND id = @id
RETURNING *;

-- name: RehearsedArticleVideo :one
-- RehearsedArticleVideo stores the steps a rehearsal found, to be
-- recorded next.
UPDATE article_videos SET status = 'waiting', failure = NULL, recipe = @recipe, updated_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND id = @id
RETURNING *;

-- name: FinishArticleVideo :one
-- FinishArticleVideo stores a finished video, the first one or a new one.
UPDATE article_videos SET
    status = 'ready', failure = NULL, style = @style, plan = @plan, captions = @captions, seconds = @seconds,
    paths = paths || @path::text, made_at = @now::timestamptz, updated_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND id = @id
RETURNING *;

-- name: FailArticleVideo :one
-- FailArticleVideo says why a video could not be made. One that has an
-- earlier video keeps it.
UPDATE article_videos SET status = 'failed', failure = @failure, updated_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND id = @id
RETURNING *;

-- name: DetachArticleVideos :exec
-- DetachArticleVideos forgets which product the videos are of, once it is
-- no longer connected. The videos stay.
UPDATE article_videos SET connection_id = NULL, updated_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND connection_id = @connection_id;

-- name: FindVideoSettings :one
-- FindVideoSettings returns how a workspace's videos sound and look.
SELECT * FROM video_settings WHERE workspace_id = @workspace_id;

-- name: SaveVideoSettings :one
-- SaveVideoSettings stores how a workspace's videos sound and look.
INSERT INTO video_settings (
    workspace_id, voice, language, backdrop, captions, accent, music, music_path, music_name, pronunciations,
    presenter, presenter_place, presenter_style, caption_font, caption_size, caption_color, caption_box,
    presenters_enabled, updated_by_member_id, created_at, updated_at
) VALUES (
    @workspace_id, @voice, @language, @backdrop, @captions, @accent, @music, @music_path, @music_name,
    @pronunciations, @presenter, @presenter_place, @presenter_style, @caption_font, @caption_size,
    @caption_color, @caption_box, @presenters_enabled, @updated_by_member_id, @now::timestamptz, @now::timestamptz
)
ON CONFLICT (workspace_id) DO UPDATE SET
    voice = excluded.voice, language = excluded.language, backdrop = excluded.backdrop,
    captions = excluded.captions, accent = excluded.accent, music = excluded.music,
    music_path = excluded.music_path, music_name = excluded.music_name, pronunciations = excluded.pronunciations,
    presenter = excluded.presenter, presenter_place = excluded.presenter_place,
    presenter_style = excluded.presenter_style,
    caption_font = excluded.caption_font, caption_size = excluded.caption_size,
    caption_color = excluded.caption_color, caption_box = excluded.caption_box,
    presenters_enabled = excluded.presenters_enabled,
    updated_by_member_id = excluded.updated_by_member_id, updated_at = excluded.updated_at
RETURNING *;

-- name: ListVideoPresets :many
-- ListVideoPresets returns how a workspace wants its kinds of video.
SELECT * FROM video_presets WHERE workspace_id = @workspace_id ORDER BY kind;

-- name: SaveVideoPreset :one
-- SaveVideoPreset stores how a workspace wants one kind of video.
INSERT INTO video_presets (
    workspace_id, kind, wishes, look, updated_by_member_id, created_at, updated_at
) VALUES (
    @workspace_id, @kind, @wishes, @look, @updated_by_member_id, @now::timestamptz, @now::timestamptz
)
ON CONFLICT (workspace_id, kind) DO UPDATE SET
    wishes = excluded.wishes, look = excluded.look, updated_by_member_id = excluded.updated_by_member_id,
    updated_at = excluded.updated_at
RETURNING *;

-- name: DeleteVideoPreset :exec
-- DeleteVideoPreset forgets how a workspace wants one kind of video.
DELETE FROM video_presets WHERE workspace_id = @workspace_id AND kind = @kind;

-- name: BriefArticleVideo :one
-- BriefArticleVideo stores another brief, to be made next.
UPDATE article_videos SET status = 'waiting', failure = NULL, brief = @brief, updated_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND id = @id
RETURNING *;
