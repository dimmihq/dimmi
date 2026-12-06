-- name: FindOperatorSlackThread :one
-- FindOperatorSlackThread returns the Operator thread of a Slack thread,
-- on a channel connection or, without one, on the installation.
SELECT * FROM operator_slack_threads
WHERE workspace_id = @workspace_id
  AND channel_connection_id IS NOT DISTINCT FROM sqlc.narg(channel_connection_id)::uuid
  AND integration_installation_id IS NOT DISTINCT FROM sqlc.narg(integration_installation_id)::uuid
  AND slack_channel = @slack_channel AND thread_ts = @thread_ts;

-- name: CreateOperatorSlackThread :one
-- CreateOperatorSlackThread ties a Slack thread to an Operator thread.
INSERT INTO operator_slack_threads (
    workspace_id, operator_thread_id, channel_connection_id, integration_installation_id, slack_channel, thread_ts,
    created_at
) VALUES (
    @workspace_id, @operator_thread_id, sqlc.narg(channel_connection_id), sqlc.narg(integration_installation_id),
    @slack_channel, @thread_ts, @now
)
RETURNING *;

-- name: DeleteInstallationOperatorThreads :execrows
-- DeleteInstallationOperatorThreads deletes the talks with Operator held
-- in Slack on an installation made without channels, and with them which
-- Slack threads they were.
DELETE FROM operator_threads t
USING operator_slack_threads s
WHERE t.workspace_id = @workspace_id AND s.workspace_id = t.workspace_id AND s.operator_thread_id = t.id
  AND s.integration_installation_id = @integration_installation_id::uuid;
