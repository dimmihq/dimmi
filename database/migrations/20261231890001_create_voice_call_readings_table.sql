-- migrate: phase=expand
-- What the voice of a call said out loud, beside the words it was given to
-- say, and the times it could not make out the caller. The conversation
-- only shows what was meant to be said, so a voice that says something
-- else leaves no trace there. Rows are a debugging trace: they go after the
-- same days as the payloads of AI runs.

-- +goose Up
CREATE TABLE voice_call_readings (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    workspace_id uuid NOT NULL REFERENCES workspaces ON DELETE CASCADE,
    voice_call_id uuid NOT NULL REFERENCES voice_calls ON DELETE CASCADE,
    outcome text NOT NULL CHECK (outcome IN ('whole', 'interrupted', 'strayed', 'unclear', 'nothing')),
    script text NOT NULL DEFAULT '',
    spoken text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX voice_call_readings_voice_call_id_index ON voice_call_readings (voice_call_id);
CREATE INDEX voice_call_readings_workspace_id_created_at_index ON voice_call_readings (workspace_id, created_at);

ALTER TABLE voice_call_readings ENABLE ROW LEVEL SECURITY;
CREATE POLICY voice_call_readings_tenant ON voice_call_readings
    USING (workspace_id = ANY (dimmi_visible_workspaces()));

-- +goose Down
DROP TABLE voice_call_readings;
