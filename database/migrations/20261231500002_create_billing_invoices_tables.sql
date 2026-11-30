-- migrate: phase=expand
-- A workspace's monthly invoice: what its usage in a calendar month came
-- to, rated on its price book in its currency, and how paying it went.
-- An invoice under the price book's carry-over amount is carried: it is
-- not charged, and its total rolls into the next invoice as a line.
-- Lines are kept as they were rated, so an invoice reads the same after
-- prices change. details keeps the name, address and tax ID printed on
-- it. Invoice numbers come from one sequence across workspaces.

-- +goose Up
CREATE SEQUENCE billing_invoice_numbers;

CREATE TABLE billing_invoices (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    workspace_id uuid NOT NULL REFERENCES workspaces ON DELETE CASCADE,
    number text NOT NULL UNIQUE,
    period_start date NOT NULL,
    period_end date NOT NULL,
    currency text NOT NULL CHECK (currency IN ('USD', 'NGN')),
    price_book text NOT NULL,
    status text NOT NULL CHECK (status IN ('open', 'paid', 'carried', 'past_due', 'void')),
    subtotal_minor bigint NOT NULL,
    total_minor bigint NOT NULL CHECK (total_minor >= 0),
    details jsonb NOT NULL DEFAULT '{}',
    rolled_into_id uuid REFERENCES billing_invoices ON DELETE SET NULL,
    checkout_url text,
    attempts integer NOT NULL DEFAULT 0,
    last_attempt_at timestamptz,
    paid_at timestamptz,
    paid_with_id uuid REFERENCES billing_payment_methods ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, period_start)
);

CREATE INDEX billing_invoices_workspace ON billing_invoices (workspace_id, period_start DESC);

CREATE TABLE billing_invoice_lines (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    invoice_id uuid NOT NULL REFERENCES billing_invoices ON DELETE CASCADE,
    workspace_id uuid NOT NULL REFERENCES workspaces ON DELETE CASCADE,
    position integer NOT NULL,
    kind text NOT NULL CHECK (kind IN ('conversations_ai', 'conversations_human', 'free_conversations',
        'credits', 'free_credits', 'email', 'carried')),
    description text NOT NULL,
    quantity bigint NOT NULL DEFAULT 0,
    rate text NOT NULL DEFAULT '',
    amount_minor bigint NOT NULL,
    UNIQUE (invoice_id, position)
);

ALTER TABLE billing_charges ADD COLUMN invoice_id uuid REFERENCES billing_invoices ON DELETE SET NULL;

ALTER TABLE billing_invoices ENABLE ROW LEVEL SECURITY;
CREATE POLICY billing_invoices_tenant ON billing_invoices
    USING (workspace_id = ANY (dimmi_visible_workspaces()));

ALTER TABLE billing_invoice_lines ENABLE ROW LEVEL SECURITY;
CREATE POLICY billing_invoice_lines_tenant ON billing_invoice_lines
    USING (workspace_id = ANY (dimmi_visible_workspaces()));

-- +goose Down
ALTER TABLE billing_charges DROP COLUMN invoice_id;
DROP TABLE billing_invoice_lines;
DROP TABLE billing_invoices;
DROP SEQUENCE billing_invoice_numbers;
