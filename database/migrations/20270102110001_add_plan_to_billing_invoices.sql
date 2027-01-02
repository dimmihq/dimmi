-- migrate: phase=contract
-- The plan's first charge is an invoice of its own, made the day the plan
-- starts for the days left in that month. kind tells it from the invoice
-- of a closed month, so a plan that starts on the 1st can have both. An
-- invoice has the plan, and the conversations and videos it includes, on
-- lines of their own. The line check only widens, added unvalidated and validated
-- after.

-- +goose Up
ALTER TABLE billing_invoices ADD COLUMN kind text NOT NULL DEFAULT 'month' CHECK (kind IN ('month', 'plan_start'));
ALTER TABLE billing_invoices DROP CONSTRAINT billing_invoices_workspace_id_period_start_key;
ALTER TABLE billing_invoices ADD CONSTRAINT billing_invoices_workspace_period_kind_key
    UNIQUE (workspace_id, period_start, kind);
ALTER TABLE billing_invoice_lines DROP CONSTRAINT billing_invoice_lines_kind_check;
ALTER TABLE billing_invoice_lines ADD CONSTRAINT billing_invoice_lines_kind_check CHECK (kind IN (
    'plan', 'conversations_ai', 'conversations_human', 'free_conversations', 'included_conversations', 'credits',
    'free_credits', 'videos', 'included_videos', 'presenter_videos', 'email', 'voice_calls', 'carried'
)) NOT VALID;
ALTER TABLE billing_invoice_lines VALIDATE CONSTRAINT billing_invoice_lines_kind_check;

-- +goose Down
DELETE FROM billing_invoice_lines WHERE kind IN ('plan', 'included_conversations', 'included_videos');
ALTER TABLE billing_invoice_lines DROP CONSTRAINT billing_invoice_lines_kind_check;
ALTER TABLE billing_invoice_lines ADD CONSTRAINT billing_invoice_lines_kind_check CHECK (kind IN (
    'conversations_ai', 'conversations_human', 'free_conversations', 'credits', 'free_credits', 'videos',
    'presenter_videos', 'email', 'voice_calls', 'carried'
));
DELETE FROM billing_invoices WHERE kind = 'plan_start';
ALTER TABLE billing_invoices DROP CONSTRAINT billing_invoices_workspace_period_kind_key;
ALTER TABLE billing_invoices ADD CONSTRAINT billing_invoices_workspace_id_period_start_key
    UNIQUE (workspace_id, period_start);
ALTER TABLE billing_invoices DROP COLUMN kind;
