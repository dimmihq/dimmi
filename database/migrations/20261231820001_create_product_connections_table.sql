-- migrate: phase=expand
-- A customer's own product, as Operator visits it to take screenshots
-- for help articles and to check what articles say: its address, a test
-- account and how to sign in, in plain words. The password and the
-- authenticator seed are sealed with the workspace's key and never read
-- back; so is what kept the last visit signed in, which the next one
-- starts from. Operator only looks around unless an admin says that the
-- account is there to be changed.

-- +goose Up
CREATE TABLE product_connections (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    workspace_id uuid NOT NULL REFERENCES workspaces ON DELETE CASCADE,
    name text NOT NULL,
    address text NOT NULL,
    sign_in_address text,
    username text,
    instructions text NOT NULL DEFAULT '',
    hosts text[] NOT NULL DEFAULT '{}',
    allow_changes boolean NOT NULL DEFAULT false,
    credentials_encrypted bytea,
    session_encrypted bytea,
    signed_in_at timestamptz,
    last_error text,
    last_error_at timestamptz,
    created_by_member_id uuid REFERENCES workspace_members ON DELETE SET NULL,
    deleted_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX product_connections_workspace_id_lower_name_key
    ON product_connections (workspace_id, lower(name)) WHERE deleted_at IS NULL;

ALTER TABLE product_connections ENABLE ROW LEVEL SECURITY;
CREATE POLICY product_connections_tenant ON product_connections
    USING (workspace_id = ANY (dimmi_visible_workspaces()));

-- +goose Down
DROP TABLE product_connections;
