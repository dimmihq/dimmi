-- migrate: phase=expand
-- A screenshot of a customer's product, taken for a help article. The
-- clean picture stays on the disk under original_path and is shown to
-- teammates only; readers get it drawn with its marks, under the newest
-- of paths. The recipe is the steps that led to it, so it can be taken
-- again without an AI.

-- +goose Up
CREATE TABLE article_captures (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    workspace_id uuid NOT NULL REFERENCES workspaces ON DELETE CASCADE,
    connection_id uuid REFERENCES product_connections ON DELETE SET NULL,
    ai_run_id uuid REFERENCES ai_runs ON DELETE SET NULL,
    created_by_member_id uuid REFERENCES workspace_members ON DELETE SET NULL,
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'ready', 'failed')),
    failure text,
    description text NOT NULL,
    page_title text NOT NULL DEFAULT '',
    page_address text NOT NULL DEFAULT '',
    original_path text,
    paths text[] NOT NULL DEFAULT '{}',
    width real NOT NULL DEFAULT 0,
    height real NOT NULL DEFAULT 0,
    scale real NOT NULL DEFAULT 1,
    marks jsonb NOT NULL DEFAULT '[]',
    crop jsonb NOT NULL DEFAULT '{}',
    recipe jsonb NOT NULL DEFAULT '{}',
    taken_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX article_captures_workspace_id_created_at_index ON article_captures (workspace_id, created_at DESC);
CREATE INDEX article_captures_paths_index ON article_captures USING gin (paths);
CREATE INDEX article_captures_connection_id_index ON article_captures (connection_id) WHERE connection_id IS NOT NULL;
CREATE INDEX article_captures_ai_run_id_index ON article_captures (ai_run_id) WHERE ai_run_id IS NOT NULL;
CREATE INDEX article_captures_created_by_member_id_index
    ON article_captures (created_by_member_id) WHERE created_by_member_id IS NOT NULL;

ALTER TABLE article_captures ENABLE ROW LEVEL SECURITY;
CREATE POLICY article_captures_tenant ON article_captures
    USING (workspace_id = ANY (dimmi_visible_workspaces()));

-- +goose Down
DROP TABLE article_captures;
