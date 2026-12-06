-- migrate: phase=expand
-- The Slack channel where Operator answers anyone in the workspace who
-- is a teammate, like #ask-dimmi. One per workspace, on one of its Slack
-- installations; removing the installation removes it.

-- +goose Up
CREATE TABLE operator_slack_channels (
    workspace_id uuid PRIMARY KEY REFERENCES workspaces ON DELETE CASCADE,
    integration_installation_id uuid NOT NULL REFERENCES integration_installations ON DELETE CASCADE,
    slack_channel text NOT NULL CHECK (char_length(slack_channel) BETWEEN 1 AND 100),
    slack_channel_name text NOT NULL CHECK (char_length(slack_channel_name) <= 200),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX operator_slack_channels_installation_index ON operator_slack_channels (integration_installation_id);

ALTER TABLE operator_slack_channels ENABLE ROW LEVEL SECURITY;
CREATE POLICY operator_slack_channels_tenant ON operator_slack_channels
    USING (workspace_id = ANY (dimmi_visible_workspaces()));

-- +goose Down
DROP TABLE operator_slack_channels;
