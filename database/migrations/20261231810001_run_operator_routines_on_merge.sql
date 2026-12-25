-- migrate: phase=expand
-- A routine may run soon after a pull request merges, beside its
-- schedule: a merge sets merge_run_at, which the schedule never touches,
-- and the run it starts says so. A routine is due when either time came.

-- +goose Up
ALTER TABLE operator_routines ADD COLUMN merge_run_at timestamptz;
ALTER TABLE operator_routine_runs ADD COLUMN on_merge boolean NOT NULL DEFAULT false;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION dimmi_operator_routines_due(at timestamptz, batch integer)
    RETURNS TABLE (workspace_id uuid, id uuid)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, public
    AS $$
        SELECT r.workspace_id, r.id
        FROM operator_routines r
        JOIN workspaces w ON w.id = r.workspace_id
        WHERE r.status = 'active' AND r.deleted_at IS NULL
          AND (r.next_run_at <= at OR r.merge_run_at <= at)
          AND w.deleted_at IS NULL
        ORDER BY LEAST(r.next_run_at, r.merge_run_at), r.id
        LIMIT batch;
    $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION dimmi_operator_routines_due(at timestamptz, batch integer)
    RETURNS TABLE (workspace_id uuid, id uuid)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, public
    AS $$
        SELECT r.workspace_id, r.id
        FROM operator_routines r
        JOIN workspaces w ON w.id = r.workspace_id
        WHERE r.status = 'active' AND r.deleted_at IS NULL
          AND r.next_run_at IS NOT NULL AND r.next_run_at <= at
          AND w.deleted_at IS NULL
        ORDER BY r.next_run_at, r.id
        LIMIT batch;
    $$;
-- +goose StatementEnd
ALTER TABLE operator_routine_runs DROP COLUMN on_merge;
ALTER TABLE operator_routines DROP COLUMN merge_run_at;
