-- migrate: phase=contract
-- An invoice has the flat price of videos with a presenter on a line of their
-- own. The check only widens, added unvalidated and validated after.

-- +goose Up
ALTER TABLE billing_invoice_lines DROP CONSTRAINT billing_invoice_lines_kind_check;
ALTER TABLE billing_invoice_lines ADD CONSTRAINT billing_invoice_lines_kind_check CHECK (kind IN (
    'conversations_ai', 'conversations_human', 'free_conversations', 'credits', 'free_credits', 'videos',
    'presenter_videos', 'email', 'voice_calls', 'carried'
)) NOT VALID;
ALTER TABLE billing_invoice_lines VALIDATE CONSTRAINT billing_invoice_lines_kind_check;

-- +goose Down
DELETE FROM billing_invoice_lines WHERE kind = 'presenter_videos';
ALTER TABLE billing_invoice_lines DROP CONSTRAINT billing_invoice_lines_kind_check;
ALTER TABLE billing_invoice_lines ADD CONSTRAINT billing_invoice_lines_kind_check CHECK (kind IN (
    'conversations_ai', 'conversations_human', 'free_conversations', 'credits', 'free_credits', 'videos', 'email',
    'voice_calls', 'carried'
));
