-- migrate: phase=expand
-- A person a workspace had drawn to present its videos. The options are
-- the pictures to choose from and picture is the chosen one. The settings
-- name who presents, empty for nobody: one that comes with dimmi by its
-- key, or one of these by its id. Presenter_place is where they stand.

-- +goose Up
CREATE TABLE video_presenters (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    workspace_id uuid NOT NULL REFERENCES workspaces ON DELETE CASCADE,
    created_by_member_id uuid REFERENCES workspace_members ON DELETE SET NULL,
    status text NOT NULL DEFAULT 'drawing' CHECK (status IN ('drawing', 'choosing', 'ready', 'failed')),
    failure text,
    name text NOT NULL DEFAULT '',
    description text NOT NULL,
    options text[] NOT NULL DEFAULT '{}',
    picture text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX video_presenters_workspace_id_created_at_index ON video_presenters (workspace_id, created_at);
CREATE INDEX video_presenters_created_by_member_id_index
    ON video_presenters (created_by_member_id) WHERE created_by_member_id IS NOT NULL;

ALTER TABLE video_presenters ENABLE ROW LEVEL SECURITY;
CREATE POLICY video_presenters_tenant ON video_presenters
    USING (workspace_id = ANY (dimmi_visible_workspaces()));

ALTER TABLE video_settings
    ADD COLUMN presenter text NOT NULL DEFAULT '',
    ADD COLUMN presenter_place text NOT NULL DEFAULT 'studio';

-- +goose Down
ALTER TABLE video_settings DROP COLUMN presenter_place, DROP COLUMN presenter;
DROP TABLE video_presenters;
