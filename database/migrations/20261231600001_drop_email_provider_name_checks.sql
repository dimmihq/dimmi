-- migrate: phase=contract
-- Mail providers are drivers now: any registered driver can send, receive
-- or report bounces, so the columns that name one no longer keep a closed
-- list of provider names. A sending domain's driver, a sent email's
-- transport, a received email's source and a suppression's source (which
-- names the transport that reported the bounce) take any driver's name.
-- Going down restores the old checks unvalidated, so rows from other
-- drivers are kept rather than refused.

-- +goose Up
ALTER TABLE email_domains DROP CONSTRAINT IF EXISTS email_domains_driver_check;
ALTER TABLE outbound_emails DROP CONSTRAINT IF EXISTS outbound_emails_transport_check;
ALTER TABLE inbound_emails DROP CONSTRAINT IF EXISTS inbound_emails_source_check;
ALTER TABLE email_suppressions DROP CONSTRAINT IF EXISTS email_suppressions_source_check;

-- +goose Down
ALTER TABLE email_suppressions ADD CONSTRAINT email_suppressions_source_check CHECK (
    source IN ('ses', 'provider', 'dsn', 'arf', 'one_click', 'link', 'api', 'manual')
) NOT VALID;

ALTER TABLE inbound_emails ADD CONSTRAINT inbound_emails_source_check CHECK (source IN (
    'ses', 'postmark', 'mailgun', 'sendgrid', 'resend', 'cloudflare', 'imap', 'gmail', 'microsoft', 'test'
)) NOT VALID;

ALTER TABLE outbound_emails ADD CONSTRAINT outbound_emails_transport_check CHECK (transport IN (
    'ses', 'smtp', 'postmark', 'resend', 'mailgun', 'sendgrid', 'log', 'gmail', 'microsoft'
)) NOT VALID;

ALTER TABLE email_domains ADD CONSTRAINT email_domains_driver_check CHECK (
    driver IN ('ses', 'smtp', 'postmark', 'resend', 'mailgun', 'sendgrid')
) NOT VALID;
