-- migrate: phase=expand
-- A routine may run when another system calls its own secret address,
-- beside its schedule. The address holds a token, found by its hash and
-- sealed so the admins can read it again. Each call is kept until a run
-- takes it, one run per call, and sets webhook_run_at, which the
-- schedule never touches.

-- +goose Up
ALTER TABLE operator_routines
    ADD COLUMN webhook_token_hash bytea,
    ADD COLUMN webhook_token_encrypted bytea,
    ADD COLUMN webhook_run_at timestamptz;
ALTER TABLE operator_routine_runs ADD COLUMN on_webhook boolean NOT NULL DEFAULT false;

CREATE TABLE operator_routine_calls (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    workspace_id uuid NOT NULL REFERENCES workspaces ON DELETE CASCADE,
    routine_id uuid NOT NULL REFERENCES operator_routines ON DELETE CASCADE,
    run_id uuid REFERENCES operator_routine_runs ON DELETE CASCADE,
    delivery_key text CHECK (char_length(delivery_key) BETWEEN 1 AND 255),
    payload text NOT NULL CHECK (char_length(payload) <= 20000),
    created_at timestamptz NOT NULL DEFAULT now()
);

-- A sender that tries again sends the same key.
CREATE UNIQUE INDEX operator_routine_calls_delivery_key_key
    ON operator_routine_calls (routine_id, delivery_key) WHERE delivery_key IS NOT NULL;
CREATE UNIQUE INDEX operator_routine_calls_run_id_key ON operator_routine_calls (run_id);
CREATE INDEX operator_routine_calls_routine_id_created_at_index
    ON operator_routine_calls (workspace_id, routine_id, created_at);

ALTER TABLE operator_routine_calls ENABLE ROW LEVEL SECURITY;
CREATE POLICY operator_routine_calls_tenant ON operator_routine_calls
    USING (workspace_id = ANY (dimmi_visible_workspaces()));

-- The routine a webhook token belongs to, before the workspace is known.
-- +goose StatementBegin
CREATE FUNCTION dimmi_operator_routine_by_webhook(token_hash bytea)
    RETURNS TABLE (workspace_id uuid, id uuid)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, public
    AS $$
        SELECT r.workspace_id, r.id
        FROM operator_routines r
        JOIN workspaces w ON w.id = r.workspace_id
        WHERE r.webhook_token_hash = token_hash AND r.deleted_at IS NULL AND w.deleted_at IS NULL;
    $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION dimmi_operator_routines_due(at timestamptz, batch integer)
    RETURNS TABLE (workspace_id uuid, id uuid)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, public
    AS $$
        SELECT r.workspace_id, r.id
        FROM operator_routines r
        JOIN workspaces w ON w.id = r.workspace_id
        WHERE r.status = 'active' AND r.deleted_at IS NULL
          AND (r.next_run_at <= at OR r.merge_run_at <= at OR r.webhook_run_at <= at)
          AND w.deleted_at IS NULL
        ORDER BY LEAST(r.next_run_at, r.merge_run_at, r.webhook_run_at), r.id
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
          AND (r.next_run_at <= at OR r.merge_run_at <= at)
          AND w.deleted_at IS NULL
        ORDER BY LEAST(r.next_run_at, r.merge_run_at), r.id
        LIMIT batch;
    $$;
-- +goose StatementEnd
DROP FUNCTION dimmi_operator_routine_by_webhook(bytea);
DROP TABLE operator_routine_calls;
ALTER TABLE operator_routine_runs DROP COLUMN on_webhook;
ALTER TABLE operator_routines
    DROP COLUMN webhook_run_at,
    DROP COLUMN webhook_token_encrypted,
    DROP COLUMN webhook_token_hash;
