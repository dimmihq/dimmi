-- migrate: phase=expand
-- A narrated video of a customer's product, made for a help article. The
-- recipe is the steps a rehearsal found, so the video can be recorded
-- again without looking for the way, and undo what puts the product back
-- after each recording. A finished video is served under the newest of
-- paths, with its poster and its captions beside it.

-- +goose Up
CREATE TABLE article_videos (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    workspace_id uuid NOT NULL REFERENCES workspaces ON DELETE CASCADE,
    connection_id uuid REFERENCES product_connections ON DELETE SET NULL,
    ai_run_id uuid REFERENCES ai_runs ON DELETE SET NULL,
    created_by_member_id uuid REFERENCES workspace_members ON DELETE SET NULL,
    status text NOT NULL DEFAULT 'rehearsing'
        CHECK (status IN ('rehearsing', 'waiting', 'recording', 'writing', 'speaking', 'rendering', 'ready', 'failed')),
    failure text,
    title text NOT NULL,
    request text NOT NULL,
    recipe jsonb NOT NULL DEFAULT '{}',
    style jsonb NOT NULL DEFAULT '{}',
    plan jsonb NOT NULL DEFAULT '{}',
    captions jsonb NOT NULL DEFAULT '[]',
    paths text[] NOT NULL DEFAULT '{}',
    seconds real NOT NULL DEFAULT 0,
    made_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX article_videos_workspace_id_created_at_index ON article_videos (workspace_id, created_at DESC);
CREATE INDEX article_videos_paths_index ON article_videos USING gin (paths);
CREATE INDEX article_videos_connection_id_index ON article_videos (connection_id) WHERE connection_id IS NOT NULL;
CREATE INDEX article_videos_ai_run_id_index ON article_videos (ai_run_id) WHERE ai_run_id IS NOT NULL;
CREATE INDEX article_videos_created_by_member_id_index
    ON article_videos (created_by_member_id) WHERE created_by_member_id IS NOT NULL;

ALTER TABLE article_videos ENABLE ROW LEVEL SECURITY;
CREATE POLICY article_videos_tenant ON article_videos
    USING (workspace_id = ANY (dimmi_visible_workspaces()));

-- +goose Down
DROP TABLE article_videos;
