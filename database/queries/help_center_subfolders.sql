-- name: FindHelpCenterSubfolder :one
-- FindHelpCenterSubfolder returns the folder of the team's site a help
-- center answers in, if any.
SELECT * FROM help_center_subfolders WHERE workspace_id = @workspace_id AND help_center_id = @help_center_id;

-- name: FindHelpCenterSubfolderByID :one
-- FindHelpCenterSubfolderByID returns a folder to check.
SELECT * FROM help_center_subfolders WHERE workspace_id = @workspace_id AND id = @id;

-- name: FindHelpCenterSubfolderForUpdate :one
-- FindHelpCenterSubfolderForUpdate locks a folder to store its check.
SELECT * FROM help_center_subfolders WHERE workspace_id = @workspace_id AND id = @id FOR UPDATE;

-- name: CreateHelpCenterSubfolder :one
-- CreateHelpCenterSubfolder stores a folder to verify, due a check at
-- once.
INSERT INTO help_center_subfolders (
    id, workspace_id, help_center_id, hostname, path, verification_token, next_check_at, created_at, updated_at
) VALUES (
    @id, @workspace_id, @help_center_id, @hostname, @path, @verification_token, @now::timestamptz,
    @now::timestamptz, @now::timestamptz
)
RETURNING *;

-- name: SaveHelpCenterSubfolderCheck :one
-- SaveHelpCenterSubfolderCheck stores what a check found and when to look
-- again.
UPDATE help_center_subfolders SET
    status = @status, failure_reason = sqlc.narg(failure_reason), check_count = @check_count,
    first_checked_at = sqlc.narg(first_checked_at), last_checked_at = sqlc.narg(last_checked_at),
    next_check_at = sqlc.narg(next_check_at), verified_at = sqlc.narg(verified_at), updated_at = @now
WHERE workspace_id = @workspace_id AND id = @id
RETURNING *;

-- name: RestartHelpCenterSubfolderChecks :one
-- RestartHelpCenterSubfolderChecks makes a folder due a check now,
-- starting its schedule over.
UPDATE help_center_subfolders SET
    status = CASE WHEN status = 'failed' THEN 'pending' ELSE status END, check_count = 0,
    first_checked_at = NULL, next_check_at = @now::timestamptz, updated_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND id = @id
RETURNING *;

-- name: DeleteHelpCenterSubfolder :exec
-- DeleteHelpCenterSubfolder forgets a help center's folder.
DELETE FROM help_center_subfolders WHERE workspace_id = @workspace_id AND help_center_id = @help_center_id;

-- name: SetHelpCenterSubfolderURL :exec
-- SetHelpCenterSubfolderURL names the verified folder a help center
-- answers in, or none, and moves its cache version on.
UPDATE help_centers SET subfolder_url = sqlc.narg(subfolder_url), cache_version = cache_version + 1, updated_at = @now
WHERE workspace_id = @workspace_id AND id = @id;

-- name: ResolveHelpCenterSubfolder :one
-- ResolveHelpCenterSubfolder finds the folder of the help center on a
-- subdomain, before any workspace is known.
SELECT r.hostname::text AS hostname, r.path::text AS path, r.verification_token::text AS verification_token,
    r.status::text AS status
FROM help_center_resolve_subfolder(@subdomain::citext) AS r;

-- name: OwnsHelpCenterSubfolderHost :one
-- OwnsHelpCenterSubfolderHost reports whether one of the workspace's help
-- centers answers in a verified folder of the site.
SELECT EXISTS (
    SELECT 1 FROM help_center_subfolders
    WHERE workspace_id = @workspace_id AND hostname = @hostname::citext AND status = 'verified'
)::boolean AS owns;

-- name: ListHelpCenterSubfoldersDue :many
-- ListHelpCenterSubfoldersDue returns the folders of any workspace due a
-- check.
SELECT d.workspace_id::uuid AS workspace_id, d.id::uuid AS id
FROM help_center_subfolders_due(@due_at::timestamptz, @row_limit::integer) AS d;
