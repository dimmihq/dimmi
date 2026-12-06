-- name: FindOperatorSlackChannel :one
-- FindOperatorSlackChannel returns the workspace's Slack channel where
-- Operator answers any teammate.
SELECT * FROM operator_slack_channels WHERE workspace_id = @workspace_id;

-- name: FindOperatorSlackChannelOf :one
-- FindOperatorSlackChannelOf returns the workspace's Operator channel
-- when it is the Slack channel on the installation.
SELECT * FROM operator_slack_channels
WHERE workspace_id = @workspace_id AND integration_installation_id = @integration_installation_id
  AND slack_channel = @slack_channel;

-- name: SaveOperatorSlackChannel :one
-- SaveOperatorSlackChannel sets the workspace's Operator channel.
INSERT INTO operator_slack_channels (
    workspace_id, integration_installation_id, slack_channel, slack_channel_name, created_at, updated_at
) VALUES (@workspace_id, @integration_installation_id, @slack_channel, @slack_channel_name, @now, @now)
ON CONFLICT (workspace_id) DO UPDATE
SET integration_installation_id = EXCLUDED.integration_installation_id, slack_channel = EXCLUDED.slack_channel,
    slack_channel_name = EXCLUDED.slack_channel_name, updated_at = EXCLUDED.updated_at
RETURNING *;

-- name: DeleteOperatorSlackChannel :execrows
-- DeleteOperatorSlackChannel stops Operator answering in its channel.
DELETE FROM operator_slack_channels WHERE workspace_id = @workspace_id;

-- name: DeleteInstallationOperatorSlackChannel :execrows
-- DeleteInstallationOperatorSlackChannel stops Operator answering in the
-- channel of an installation that was removed.
DELETE FROM operator_slack_channels
WHERE workspace_id = @workspace_id AND integration_installation_id = @integration_installation_id;

-- name: DeleteOperatorSlackChannelOf :execrows
-- DeleteOperatorSlackChannelOf stops Operator answering in the Slack
-- channel on the installation, once it is shared with another
-- organization.
DELETE FROM operator_slack_channels
WHERE workspace_id = @workspace_id AND integration_installation_id = @integration_installation_id
  AND slack_channel = @slack_channel;
