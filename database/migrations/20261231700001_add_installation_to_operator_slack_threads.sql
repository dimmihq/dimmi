-- migrate: phase=expand
-- Operator answers in Slack for installations made without a channel
-- connection too. Such a thread belongs to the installation instead of a
-- connection; every existing row keeps its connection.

-- +goose Up
ALTER TABLE operator_slack_threads
    ADD COLUMN integration_installation_id uuid REFERENCES integration_installations ON DELETE CASCADE,
    ALTER COLUMN channel_connection_id DROP NOT NULL,
    ADD CONSTRAINT operator_slack_threads_owner_check
        CHECK (num_nonnulls(channel_connection_id, integration_installation_id) = 1);

CREATE UNIQUE INDEX operator_slack_threads_installation_channel_thread_key
    ON operator_slack_threads (integration_installation_id, slack_channel, thread_ts)
    WHERE integration_installation_id IS NOT NULL;

-- +goose Down
DELETE FROM operator_threads t
USING operator_slack_threads s
WHERE s.operator_thread_id = t.id AND s.workspace_id = t.workspace_id AND s.channel_connection_id IS NULL;
DELETE FROM operator_slack_threads WHERE channel_connection_id IS NULL;
DROP INDEX operator_slack_threads_installation_channel_thread_key;
ALTER TABLE operator_slack_threads
    DROP CONSTRAINT operator_slack_threads_owner_check,
    ALTER COLUMN channel_connection_id SET NOT NULL,
    DROP COLUMN integration_installation_id;
