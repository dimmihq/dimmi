-- migrate: phase=expand
-- A help center may answer in a folder of the workspace's own site, such
-- as acme.com/help. The team's site forwards the folder to the help
-- center, path and all, and the help center serves its pages with every
-- link starting at the folder. A background check opens a page through
-- the team's site until the help center itself answers it with a token
-- only this folder was given, which proves the site forwards to this
-- help center and no other. Two workspaces may name the same folder,
-- since only the one the site forwards to ever verifies. Once verified,
-- the help center's subfolder_url names the folder, which is what
-- canonical links, sitemaps and mails read.

-- +goose Up
CREATE TABLE help_center_subfolders (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    workspace_id uuid NOT NULL REFERENCES workspaces ON DELETE CASCADE,
    help_center_id uuid NOT NULL REFERENCES help_centers ON DELETE CASCADE,
    hostname citext NOT NULL CHECK (char_length(hostname) BETWEEN 4 AND 253),
    path text NOT NULL CHECK (char_length(path) BETWEEN 2 AND 100 AND path LIKE '/%'),
    verification_token text NOT NULL,
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'verified', 'failed')),
    failure_reason text,
    check_count integer NOT NULL DEFAULT 0,
    first_checked_at timestamptz,
    last_checked_at timestamptz,
    next_check_at timestamptz,
    verified_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX help_center_subfolders_help_center_id_key ON help_center_subfolders (help_center_id);
CREATE INDEX help_center_subfolders_workspace_id_index ON help_center_subfolders (workspace_id);
CREATE INDEX help_center_subfolders_next_check_at_index ON help_center_subfolders (next_check_at)
    WHERE next_check_at IS NOT NULL;

ALTER TABLE help_center_subfolders ENABLE ROW LEVEL SECURITY;
CREATE POLICY help_center_subfolders_tenant ON help_center_subfolders
    USING (workspace_id = ANY (dimmi_visible_workspaces()));

ALTER TABLE help_centers ADD COLUMN subfolder_url text;

CREATE FUNCTION help_center_resolve_subfolder(wanted citext)
    RETURNS TABLE (hostname text, path text, verification_token text, status text)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, public
    AS $$
        SELECT s.hostname::text, s.path, s.verification_token, s.status
        FROM help_center_subfolders s
        JOIN help_centers h ON h.id = s.help_center_id
        JOIN workspaces w ON w.id = h.workspace_id
        WHERE h.subdomain = wanted AND h.deleted_at IS NULL AND h.status = 'active' AND w.deleted_at IS NULL
    $$;

CREATE FUNCTION help_center_subfolders_due(due_at timestamptz, row_limit integer)
    RETURNS TABLE (workspace_id uuid, id uuid)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, public
    AS $$
        SELECT s.workspace_id, s.id
        FROM help_center_subfolders s
        JOIN workspaces w ON w.id = s.workspace_id
        WHERE s.next_check_at <= due_at AND w.deleted_at IS NULL
        ORDER BY s.next_check_at
        LIMIT row_limit
    $$;

-- +goose Down
DROP FUNCTION help_center_subfolders_due(timestamptz, integer);
DROP FUNCTION help_center_resolve_subfolder(citext);
ALTER TABLE help_centers DROP COLUMN subfolder_url;
DROP TABLE help_center_subfolders;
