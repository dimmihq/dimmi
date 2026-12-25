-- name: CreateProductConnection :one
-- CreateProductConnection stores a new connection; its credentials are
-- sealed in a second statement once the row has its id.
INSERT INTO product_connections (
    workspace_id, name, address, sign_in_address, username, instructions, hosts, allow_changes,
    created_by_member_id, created_at, updated_at
) VALUES (
    @workspace_id, @name, @address, @sign_in_address, @username, @instructions, @hosts, @allow_changes,
    @created_by_member_id, @now::timestamptz, @now::timestamptz
)
RETURNING *;

-- name: FindProductConnection :one
-- FindProductConnection returns the live connection with the id.
SELECT * FROM product_connections
WHERE workspace_id = @workspace_id AND id = @id AND deleted_at IS NULL;

-- name: ListProductConnections :many
-- ListProductConnections returns the workspace's live connections,
-- oldest first.
SELECT * FROM product_connections
WHERE workspace_id = @workspace_id AND deleted_at IS NULL
ORDER BY created_at, id;

-- name: UpdateProductConnection :one
-- UpdateProductConnection replaces a connection's fields, and forgets
-- the last visit's sign-in, which may be another account's now.
UPDATE product_connections SET
    name = @name, address = @address, sign_in_address = @sign_in_address, username = @username,
    instructions = @instructions, hosts = @hosts, allow_changes = @allow_changes, session_encrypted = NULL,
    updated_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND id = @id AND deleted_at IS NULL
RETURNING *;

-- name: SetProductConnectionCredentials :one
-- SetProductConnectionCredentials replaces the sealed password and
-- authenticator seed; null clears them.
UPDATE product_connections SET
    credentials_encrypted = @credentials_encrypted, session_encrypted = NULL, updated_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND id = @id AND deleted_at IS NULL
RETURNING *;

-- name: RecordProductSignIn :exec
-- RecordProductSignIn keeps what a visit was signed in with, clearing
-- the last error.
UPDATE product_connections SET
    session_encrypted = @session_encrypted, signed_in_at = @now::timestamptz, last_error = NULL, last_error_at = NULL
WHERE workspace_id = @workspace_id AND id = @id AND deleted_at IS NULL;

-- name: RecordProductSignInFailure :exec
-- RecordProductSignInFailure notes why a visit could not sign in, and
-- forgets the sign-in it tried to start from.
UPDATE product_connections SET
    session_encrypted = NULL, last_error = @last_error, last_error_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND id = @id AND deleted_at IS NULL;

-- name: DeleteProductConnection :execrows
-- DeleteProductConnection soft-deletes the connection and shreds its
-- secrets.
UPDATE product_connections SET
    credentials_encrypted = NULL, session_encrypted = NULL, deleted_at = @now::timestamptz,
    updated_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND id = @id AND deleted_at IS NULL;
