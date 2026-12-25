-- migrate: phase=expand
-- The kind of a video, such as a guide or a launch, and its brief: what it
-- says besides the recording and how this one is wanted. A preset is how a
-- workspace wants every video of a kind, as its teammates told Operator.
-- The kind "every" holds what goes for all of them.

-- +goose Up
ALTER TABLE article_videos
    ADD COLUMN kind text NOT NULL DEFAULT 'guide',
    ADD COLUMN brief jsonb NOT NULL DEFAULT '{}';

CREATE TABLE video_presets (
    workspace_id uuid NOT NULL REFERENCES workspaces ON DELETE CASCADE,
    kind text NOT NULL,
    wishes text NOT NULL DEFAULT '',
    look jsonb NOT NULL DEFAULT '{}',
    updated_by_member_id uuid REFERENCES workspace_members ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (workspace_id, kind)
);

CREATE INDEX video_presets_updated_by_member_id_index
    ON video_presets (updated_by_member_id) WHERE updated_by_member_id IS NOT NULL;

ALTER TABLE video_presets ENABLE ROW LEVEL SECURITY;
CREATE POLICY video_presets_tenant ON video_presets
    USING (workspace_id = ANY (dimmi_visible_workspaces()));

-- +goose Down
DROP TABLE video_presets;
ALTER TABLE article_videos DROP COLUMN brief, DROP COLUMN kind;
