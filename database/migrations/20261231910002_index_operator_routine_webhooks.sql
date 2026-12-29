-- +goose NO TRANSACTION
-- migrate: phase=expand
-- A call finds its routine by the hash of its token, and the sweep looks
-- every minute for routines with calls still waiting.

-- +goose Up
CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS operator_routines_webhook_token_hash_key
    ON operator_routines (webhook_token_hash) WHERE webhook_token_hash IS NOT NULL;
CREATE INDEX CONCURRENTLY IF NOT EXISTS operator_routines_webhook_run_at_index
    ON operator_routines (webhook_run_at, id)
    WHERE status = 'active' AND webhook_run_at IS NOT NULL AND deleted_at IS NULL;

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS operator_routines_webhook_run_at_index;
DROP INDEX CONCURRENTLY IF EXISTS operator_routines_webhook_token_hash_key;
