-- migrate: phase=expand
-- dimmi Cloud bills each workspace monthly through a payment gateway,
-- Paystack first, which keeps the card and charges it. Nothing here is
-- tied to one gateway: each row names the gateway it came from.
-- billing_accounts is one row per workspace: the currency its invoices
-- are in, USD or NGN, the price book it is billed on, its customer at
-- the gateway, where it stands, and the details its invoices print:
-- legal name, address, country and tax ID. Price books are versioned and a
-- workspace stays on its own until it is moved, so a new price never
-- changes an existing customer's bill by surprise.
-- billing_payment_methods are the cards a workspace saved, each a gateway
-- token sealed at rest and bound to the email that made it.
-- billing_charges is every attempt to take money, the card check first,
-- with a reference unique across the gateway so a retry never charges
-- twice. Amounts are in the currency's minor unit, cents or kobo.
-- billing_gateway_events is the inbox of signed gateway webhooks, kept
-- before they are processed and read into what billing acts on: kind,
-- the payment's reference and the metadata it carries. It is global
-- because an event names its workspace only in that metadata.

-- +goose Up
CREATE TABLE billing_accounts (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    workspace_id uuid NOT NULL UNIQUE REFERENCES workspaces ON DELETE CASCADE,
    currency text NOT NULL DEFAULT 'USD' CHECK (currency IN ('USD', 'NGN')),
    price_book text NOT NULL CHECK (char_length(price_book) BETWEEN 1 AND 50),
    billing_email text CHECK (char_length(billing_email) <= 320),
    legal_name text NOT NULL DEFAULT '' CHECK (char_length(legal_name) <= 200),
    address text NOT NULL DEFAULT '' CHECK (char_length(address) <= 500),
    country text NOT NULL DEFAULT '' CHECK (char_length(country) <= 2),
    tax_id text NOT NULL DEFAULT '' CHECK (char_length(tax_id) <= 50),
    gateway text NOT NULL DEFAULT 'paystack' CHECK (gateway IN ('paystack')),
    gateway_customer_id text,
    status text NOT NULL DEFAULT 'free'
        CHECK (status IN ('free', 'card_on_file', 'past_due', 'suspended')),
    card_required_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE billing_payment_methods (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    workspace_id uuid NOT NULL REFERENCES workspaces ON DELETE CASCADE,
    gateway text NOT NULL CHECK (gateway IN ('paystack')),
    token_encrypted bytea NOT NULL,
    fingerprint text NOT NULL,
    email text NOT NULL,
    currency text NOT NULL CHECK (currency IN ('USD', 'NGN')),
    brand text NOT NULL DEFAULT '',
    last4 text NOT NULL DEFAULT '',
    exp_month text NOT NULL DEFAULT '',
    exp_year text NOT NULL DEFAULT '',
    bank text NOT NULL DEFAULT '',
    country_code text NOT NULL DEFAULT '',
    is_default boolean NOT NULL DEFAULT false,
    deactivated_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX billing_payment_methods_fingerprint
    ON billing_payment_methods (workspace_id, gateway, fingerprint, currency) WHERE deactivated_at IS NULL;

CREATE TABLE billing_charges (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    workspace_id uuid NOT NULL REFERENCES workspaces ON DELETE CASCADE,
    gateway text NOT NULL CHECK (gateway IN ('paystack')),
    kind text NOT NULL CHECK (kind IN ('card_check', 'invoice')),
    reference text NOT NULL CHECK (char_length(reference) BETWEEN 1 AND 100),
    amount_minor bigint NOT NULL CHECK (amount_minor > 0),
    currency text NOT NULL CHECK (currency IN ('USD', 'NGN')),
    status text NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'succeeded', 'failed', 'abandoned')),
    payment_method_id uuid REFERENCES billing_payment_methods ON DELETE SET NULL,
    checkout_url text,
    gateway_response text NOT NULL DEFAULT '',
    refund_status text NOT NULL DEFAULT 'none'
        CHECK (refund_status IN ('none', 'pending', 'processed', 'failed')),
    paid_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (gateway, reference)
);

CREATE INDEX billing_charges_workspace ON billing_charges (workspace_id, created_at DESC);

ALTER TABLE billing_accounts ENABLE ROW LEVEL SECURITY;
CREATE POLICY billing_accounts_tenant ON billing_accounts
    USING (workspace_id = ANY (dimmi_visible_workspaces()));

ALTER TABLE billing_payment_methods ENABLE ROW LEVEL SECURITY;
CREATE POLICY billing_payment_methods_tenant ON billing_payment_methods
    USING (workspace_id = ANY (dimmi_visible_workspaces()));

ALTER TABLE billing_charges ENABLE ROW LEVEL SECURITY;
CREATE POLICY billing_charges_tenant ON billing_charges
    USING (workspace_id = ANY (dimmi_visible_workspaces()));

CREATE TABLE billing_gateway_events (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    gateway text NOT NULL CHECK (gateway IN ('paystack')),
    event text NOT NULL CHECK (char_length(event) BETWEEN 1 AND 100),
    kind text NOT NULL CHECK (kind IN ('payment_succeeded', 'refund_updated', 'dispute', 'other')),
    reference text NOT NULL DEFAULT '',
    refund_status text NOT NULL DEFAULT '',
    metadata jsonb NOT NULL DEFAULT '{}',
    dedupe_key text NOT NULL CHECK (char_length(dedupe_key) BETWEEN 1 AND 200),
    payload jsonb NOT NULL,
    status text NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'processed', 'ignored', 'failed')),
    attempts integer NOT NULL DEFAULT 0,
    error text NOT NULL DEFAULT '',
    received_at timestamptz NOT NULL DEFAULT now(),
    processed_at timestamptz,
    UNIQUE (gateway, dedupe_key)
);

-- +goose Down
DROP TABLE billing_gateway_events;
DROP TABLE billing_charges;
DROP TABLE billing_payment_methods;
DROP TABLE billing_accounts;
