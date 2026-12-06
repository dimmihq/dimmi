-- migrate: phase=expand
-- Operator answers in Slack for installations made without a channel
-- connection too. Such a thread belongs to the installation instead of a
-- connection; every existing row keeps its connection. The next
-- migration lets a thread go without a connection.

-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE operator_slack_threads
    ADD COLUMN IF NOT EXISTS integration_installation_id uuid REFERENCES integration_installations ON DELETE CASCADE;

CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS operator_slack_threads_installation_channel_thread_key
    ON operator_slack_threads (integration_installation_id, slack_channel, thread_ts)
    WHERE integration_installation_id IS NOT NULL;

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS operator_slack_threads_installation_channel_thread_key;
ALTER TABLE operator_slack_threads DROP COLUMN IF EXISTS integration_installation_id;
