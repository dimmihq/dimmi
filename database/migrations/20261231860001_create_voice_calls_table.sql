-- migrate: phase=expand
-- A visitor's voice call from the messenger. The agent holds it first; it
-- may ring the team and pass to the teammate who answers. What was said is
-- kept as the conversation's messages, never as sound. A call without a
-- conversation ended before the visitor said anything. A call on the
-- workspace's own key is billed by its provider, never by dimmi.

-- +goose Up
CREATE TABLE voice_calls (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    workspace_id uuid NOT NULL REFERENCES workspaces ON DELETE CASCADE,
    widget_id uuid NOT NULL REFERENCES widget_settings ON DELETE CASCADE,
    contact_id uuid NOT NULL REFERENCES contacts ON DELETE CASCADE,
    session_id uuid REFERENCES widget_sessions ON DELETE SET NULL,
    conversation_id uuid REFERENCES conversations ON DELETE CASCADE,
    state text NOT NULL DEFAULT 'agent' CHECK (state IN ('agent', 'ringing', 'teammate', 'ended')),
    provider text NOT NULL CHECK (char_length(provider) BETWEEN 1 AND 40),
    model text NOT NULL CHECK (char_length(model) BETWEEN 1 AND 120),
    own_key boolean NOT NULL DEFAULT false,
    rung_member_ids uuid[] NOT NULL DEFAULT '{}',
    member_id uuid REFERENCES workspace_members ON DELETE SET NULL,
    cost_micros bigint NOT NULL DEFAULT 0 CHECK (cost_micros >= 0),
    started_at timestamptz NOT NULL,
    rang_at timestamptz,
    answered_at timestamptz,
    ended_at timestamptz,
    end_reason text CHECK (end_reason IN ('visitor', 'teammate', 'unanswered', 'time_limit', 'lost', 'failed')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK ((state = 'ended') = (ended_at IS NOT NULL))
);

CREATE INDEX voice_calls_workspace_id_started_at_index ON voice_calls (workspace_id, started_at DESC);
CREATE INDEX voice_calls_conversation_id_index ON voice_calls (conversation_id);
CREATE INDEX voice_calls_contact_id_index ON voice_calls (contact_id);
CREATE INDEX voice_calls_widget_id_index ON voice_calls (widget_id);
CREATE INDEX voice_calls_session_id_index ON voice_calls (session_id);
CREATE INDEX voice_calls_member_id_index ON voice_calls (member_id);

ALTER TABLE voice_calls ENABLE ROW LEVEL SECURITY;
CREATE POLICY voice_calls_tenant ON voice_calls
    USING (workspace_id = ANY (dimmi_visible_workspaces()));

-- +goose Down
DROP TABLE voice_calls;
