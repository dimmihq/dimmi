-- +goose NO TRANSACTION
-- migrate: phase=expand
-- The sweep looks for routines a merge set to run, every minute.

-- +goose Up
CREATE INDEX CONCURRENTLY IF NOT EXISTS operator_routines_merge_run_at_index
    ON operator_routines (merge_run_at, id)
    WHERE status = 'active' AND merge_run_at IS NOT NULL AND deleted_at IS NULL;

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS operator_routines_merge_run_at_index;
