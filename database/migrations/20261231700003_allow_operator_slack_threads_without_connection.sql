-- migrate: phase=contract
-- A thread of an installation made without a channel connection has no
-- connection, so a thread names a connection or an installation, never
-- both.

-- +goose Up
ALTER TABLE operator_slack_threads
    ALTER COLUMN channel_connection_id DROP NOT NULL,
    ADD CONSTRAINT operator_slack_threads_owner_check
        CHECK (num_nonnulls(channel_connection_id, integration_installation_id) = 1);

-- +goose Down
DELETE FROM operator_threads t
USING operator_slack_threads s
WHERE s.operator_thread_id = t.id AND s.workspace_id = t.workspace_id AND s.channel_connection_id IS NULL;
DELETE FROM operator_slack_threads WHERE channel_connection_id IS NULL;
ALTER TABLE operator_slack_threads
    DROP CONSTRAINT operator_slack_threads_owner_check,
    ALTER COLUMN channel_connection_id SET NOT NULL;
