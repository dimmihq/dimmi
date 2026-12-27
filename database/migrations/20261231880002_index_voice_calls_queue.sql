-- +goose NO TRANSACTION
-- migrate: phase=expand
-- The queue walks the callers waiting in a workspace, longest first, each
-- time one comes, leaves or is picked up.

-- +goose Up
CREATE INDEX CONCURRENTLY IF NOT EXISTS voice_calls_queue_index ON voice_calls (workspace_id, queued_at)
    WHERE state IN ('waiting', 'ringing');

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS voice_calls_queue_index;
