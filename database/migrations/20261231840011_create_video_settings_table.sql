-- migrate: phase=expand
-- How a workspace's videos sound and look: the voice and its language,
-- the background, the captions, the color things are pointed out in, the
-- music, and how the voice says words it would get wrong. A workspace
-- without a row has the defaults.

-- +goose Up
CREATE TABLE video_settings (
    workspace_id uuid PRIMARY KEY REFERENCES workspaces ON DELETE CASCADE,
    voice text NOT NULL,
    language text NOT NULL,
    backdrop text NOT NULL,
    captions text NOT NULL,
    accent text NOT NULL,
    music text NOT NULL DEFAULT '',
    music_path text,
    music_name text,
    pronunciations jsonb NOT NULL DEFAULT '[]',
    updated_by_member_id uuid REFERENCES workspace_members ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX video_settings_updated_by_member_id_index
    ON video_settings (updated_by_member_id) WHERE updated_by_member_id IS NOT NULL;

ALTER TABLE video_settings ENABLE ROW LEVEL SECURITY;
CREATE POLICY video_settings_tenant ON video_settings
    USING (workspace_id = ANY (dimmi_visible_workspaces()));

-- +goose Down
DROP TABLE video_settings;
