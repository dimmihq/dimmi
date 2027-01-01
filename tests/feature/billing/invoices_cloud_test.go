//go:build cloud

package billing_test

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/mail"
	"github.com/dimmihq/dimmi/framework/testkit"

	"github.com/dimmihq/dimmi/app/drivers/billing/paystack"
	appmail "github.com/dimmihq/dimmi/app/mail"
	"github.com/dimmihq/dimmi/app/models"
	"github.com/dimmihq/dimmi/database/factories"
	"github.com/dimmihq/dimmi/tests"
)

func TestMonthlyInvoices(t *testing.T) {
	t.Parallel()

	t.Run("invoices October by the counting rules and tries the cards in turn", func(t *testing.T) {
		t.Parallel()
		tc, gateway := newBillingCase(t)
		owner := tc.ActingAsOwner()
		save := func() string {
			owner.PostJSON("/api/v1/billing/card-checks", map[string]any{}).AssertCreated()
			reference := gateway.lastReference()
			owner.PostJSON("/api/v1/billing/card-check-confirmations", map[string]any{"reference": reference}).
				AssertOK()

			return reference
		}
		older, newer := save(), save()
		gateway.declines["AUTH_"+newer] = true
		outbox := tc.Mail()

		inbox, err := factories.DefaultInbox(t.Context(), tc.App, tc.Workspace.Workspace)
		require.NoError(t, err)
		owner.PostJSON("/api/v1/conversations", map[string]any{
			"inbox_id": models.PublicID(models.PrefixInbox, inbox.Inbox.ID), "author": "contact",
			"subject": "Seed", "body": "Seed", "contact": map[string]any{"email": "ann@example.com", "name": "Ann"},
		}).AssertCreated()

		// 600 conversations a customer opened in October: the first 40 the
		// agent answered on the workspace's own key, the rest only people
		// did. A spam one and a test one are never billed, and a message
		// within 7 days of the last opens nothing new.
		_, err = tc.Operator().Exec(t.Context(), `
			INSERT INTO conversations (workspace_id, number, inbox_id, channel_connection_id, contact_id, status)
			SELECT workspace_id, number + g, inbox_id, channel_connection_id, contact_id, status
			FROM conversations, generate_series(1, 602) AS g;
			UPDATE conversations SET spam = true WHERE number = (SELECT max(number) FROM conversations);
			UPDATE conversations SET is_test = true WHERE number = (SELECT max(number) - 1 FROM conversations);
			INSERT INTO messages (workspace_id, conversation_id, type, author_type, body, created_at)
			SELECT workspace_id, id, 'message', 'contact', 'Help', '2026-10-05T10:00:00Z' FROM conversations
			WHERE number > (SELECT min(number) FROM conversations);
			INSERT INTO messages (workspace_id, conversation_id, type, author_type, body, created_at)
			SELECT workspace_id, id, 'message', 'contact', 'Still there?', '2026-10-08T10:00:00Z' FROM conversations
			WHERE number > (SELECT min(number) FROM conversations);
			INSERT INTO messages (workspace_id, conversation_id, type, author_type, body, created_at)
			SELECT workspace_id, id, 'message', 'agent', 'Here to help', '2026-10-05T10:01:00Z' FROM conversations
			WHERE number BETWEEN (SELECT min(number) + 1 FROM conversations)
				AND (SELECT min(number) + 40 FROM conversations);
			UPDATE billing_accounts SET created_at = '2026-09-01T00:00:00Z';`)
		require.NoError(t, err)

		issued, err := tc.App.Billing.CloseMonth(t.Context(), time.Date(2026, 11, 1, 2, 0, 0, 0, time.UTC))
		require.NoError(t, err)
		assert.Equal(t, 1, issued)
		tc.Drain()

		// 40 AI on the workspace's key and 560 human; the free 100 take the
		// 40 and 60 human, leaving 440 at 7.5¢ and 60 at 6¢.
		invoices := owner.GetJSON("/api/v1/billing/invoices").AssertOK().
			AssertJSONPath("data.0.status", "paid").
			AssertJSONPath("data.0.currency", "USD").
			AssertJSONPath("data.0.total_minor", 440*7.5+60*6)
		id := invoices.String("data.0.id")

		owner.GetJSON("/api/v1/billing/invoices/"+id).AssertOK().
			AssertJSONPath("data.lines.0.description", "Human conversations, 61–500").
			AssertJSONPath("data.lines.0.quantity", 440).
			AssertJSONPath("data.lines.1.description", "Human conversations, 501–560").
			AssertJSONPath("data.lines.2.quantity", 100)

		require.Len(t, gateway.charges, 2)
		assert.Equal(t, "AUTH_"+newer, gateway.charges[0]["authorization_code"])
		assert.Equal(t, "AUTH_"+older, gateway.charges[1]["authorization_code"])
		owner.GetJSON("/api/v1/billing").AssertOK().
			AssertJSONPath("data.cards.0.last4", older[len(older)-4:]).
			AssertJSONPath("data.cards.0.is_default", true)

		mail.AssertSent(t, outbox, func(m appmail.BillingReceiptMail) bool {
			return m.Month == "October 2026" && m.Total == "USD 36.60" && bytes.HasPrefix(m.PDF, []byte("%PDF"))
		})
		outbox.AssertMessage(t, func(sent mail.SentMessage) bool {
			attached := sent.Message.Attachments
			return len(attached) == 1 && attached[0].ContentType == "application/pdf"
		})

		pdf := owner.GetJSON("/api/v1/billing/invoices/"+id+"/pdf").AssertOK().
			AssertHeader("Content-Type", "application/pdf")
		assert.True(t, bytes.HasPrefix(pdf.Body, []byte("%PDF")))

		again, err := tc.App.Billing.CloseMonth(t.Context(), time.Date(2026, 11, 1, 3, 0, 0, 0, time.UTC))
		require.NoError(t, err)
		assert.Equal(t, 0, again, "a month already invoiced is left as it is")
	})

	t.Run("bills narrated videos at cost, and a flat price for those with a presenter", func(t *testing.T) {
		t.Parallel()
		tc, _ := newBillingCase(t)
		owner := tc.ActingAsOwner()
		owner.GetJSON("/api/v1/billing").AssertOK()
		_, err := tc.Operator().Exec(t.Context(), `
			WITH run AS (
				INSERT INTO ai_runs (workspace_id, agent_id, kind, status, config_snapshot, created_at)
				SELECT workspace_id, id, 'task', 'completed', '{"purpose": "video"}', '2026-10-05T10:00:00Z'
				FROM ai_agents LIMIT 1 RETURNING id, workspace_id
			)
			INSERT INTO ai_run_steps (workspace_id, run_id, seq, kind, provider, status, cost_micros)
			SELECT workspace_id, id, seq, 'tool_call', provider, 'ok', cost FROM run, (VALUES
				(1, 'voice:fish-audio', 12000000), (2, 'own:presenter:muse', 2000000),
				(3, 'video:presenter', 500000), (4, 'video:presenter', 500000)) AS made (seq, provider, cost);
			UPDATE billing_accounts SET created_at = '2026-09-01T00:00:00Z';`)
		require.NoError(t, err)

		_, err = tc.App.Billing.CloseMonth(t.Context(), time.Date(2026, 11, 1, 2, 0, 0, 0, time.UTC))
		require.NoError(t, err)

		id := owner.GetJSON("/api/v1/billing/invoices").AssertOK().
			AssertJSONPath("data.0.total_minor", 1300).String("data.0.id")
		owner.GetJSON("/api/v1/billing/invoices/"+id).AssertOK().AssertJSONPath("data.lines.0.kind", "videos").
			AssertJSONPath("data.lines.1.kind", "presenter_videos").AssertJSONPath("data.lines.1.quantity", 2).
			AssertJSONPath("data.lines.1.rate", "$0.50").AssertJSONPath("data.lines.1.amount_minor", 100)
	})

	t.Run("carries a small month into the next one", func(t *testing.T) {
		t.Parallel()
		tc, _ := newBillingCase(t)
		owner := tc.ActingAsOwner()
		owner.GetJSON("/api/v1/billing").AssertOK()

		inbox, err := factories.DefaultInbox(t.Context(), tc.App, tc.Workspace.Workspace)
		require.NoError(t, err)
		owner.PostJSON("/api/v1/conversations", map[string]any{
			"inbox_id": models.PublicID(models.PrefixInbox, inbox.Inbox.ID), "author": "contact",
			"subject": "Seed", "body": "Seed", "contact": map[string]any{"email": "ann@example.com", "name": "Ann"},
		}).AssertCreated()
		_, err = tc.Operator().Exec(t.Context(), `
			INSERT INTO conversations (workspace_id, number, inbox_id, channel_connection_id, contact_id, status)
			SELECT workspace_id, number + g, inbox_id, channel_connection_id, contact_id, status
			FROM conversations, generate_series(1, 120) AS g;
			INSERT INTO messages (workspace_id, conversation_id, type, author_type, body, created_at)
			SELECT workspace_id, id, 'message', 'contact', 'Help', '2026-09-05T10:00:00Z' FROM conversations
			WHERE number > (SELECT min(number) FROM conversations);
			INSERT INTO messages (workspace_id, conversation_id, type, author_type, body, created_at)
			SELECT workspace_id, id, 'message', 'contact', 'Help again', '2026-10-20T10:00:00Z' FROM conversations
			WHERE number > (SELECT min(number) FROM conversations);
			UPDATE billing_accounts SET created_at = '2026-08-01T00:00:00Z';`)
		require.NoError(t, err)

		_, err = tc.App.Billing.CloseMonth(t.Context(), time.Date(2026, 10, 1, 2, 0, 0, 0, time.UTC))
		require.NoError(t, err)
		_, err = tc.App.Billing.CloseMonth(t.Context(), time.Date(2026, 11, 1, 2, 0, 0, 0, time.UTC))
		require.NoError(t, err)

		// September: 120, 20 past the free 100 at 7.5¢ is $1.50, carried.
		// October: the same again, with September's $1.50: $3.00, carried too.
		invoices := owner.GetJSON("/api/v1/billing/invoices").AssertOK().
			AssertJSONPath("data.0.status", "carried").
			AssertJSONPath("data.0.total_minor", 300).
			AssertJSONPath("data.1.status", "carried").
			AssertJSONPath("data.1.total_minor", 150)
		owner.GetJSON("/api/v1/billing/invoices/"+invoices.String("data.0.id")).AssertOK().
			AssertJSONPath("data.lines.2.description", "Carried from September 2026")
		owner.GetJSON("/api/v1/billing/usage").AssertOK().AssertJSONPath("data.currency", "USD")
	})
}

func TestInvoicePaymentFailed(t *testing.T) {
	t.Parallel()

	t.Run("marks the invoice past due and tells the owner when every card is declined", func(t *testing.T) {
		t.Parallel()
		tc, gateway := newBillingCase(t)
		owner := tc.ActingAsOwner()
		owner.PostJSON("/api/v1/billing/card-checks", map[string]any{}).AssertCreated()
		reference := gateway.lastReference()
		owner.PostJSON("/api/v1/billing/card-check-confirmations", map[string]any{"reference": reference}).AssertOK()
		gateway.declines["AUTH_"+reference] = true
		outbox := tc.Mail()

		inbox, err := factories.DefaultInbox(t.Context(), tc.App, tc.Workspace.Workspace)
		require.NoError(t, err)
		owner.PostJSON("/api/v1/conversations", map[string]any{
			"inbox_id": models.PublicID(models.PrefixInbox, inbox.Inbox.ID), "author": "contact",
			"subject": "Seed", "body": "Seed", "contact": map[string]any{"email": "ann@example.com", "name": "Ann"},
		}).AssertCreated()
		_, err = tc.Operator().Exec(t.Context(), `
			INSERT INTO conversations (workspace_id, number, inbox_id, channel_connection_id, contact_id, status)
			SELECT workspace_id, number + g, inbox_id, channel_connection_id, contact_id, status
			FROM conversations, generate_series(1, 400) AS g;
			INSERT INTO messages (workspace_id, conversation_id, type, author_type, body, created_at)
			SELECT workspace_id, id, 'message', 'contact', 'Help', '2026-10-05T10:00:00Z' FROM conversations
			WHERE number > (SELECT min(number) FROM conversations);
			UPDATE billing_accounts SET created_at = '2026-09-01T00:00:00Z';`)
		require.NoError(t, err)

		_, err = tc.App.Billing.CloseMonth(t.Context(), time.Date(2026, 11, 1, 2, 0, 0, 0, time.UTC))
		require.NoError(t, err)
		tc.Drain()

		owner.GetJSON("/api/v1/billing/invoices").AssertOK().AssertJSONPath("data.0.status", "past_due")
		mail.AssertSent(t, outbox, func(m appmail.BillingPaymentFailedMail) bool {
			return m.Month == "October 2026" && m.Total == "USD 22.50" &&
				strings.HasSuffix(m.BillingURL, "/settings/billing")
		})
	})
}

func TestDunning(t *testing.T) {
	t.Parallel()

	t.Run("retries on days 1, 3, 7 and 15, suspends, and comes back once paid", func(t *testing.T) {
		t.Parallel()
		tc, gateway := newBillingCase(t)
		owner := tc.ActingAsOwner()
		owner.PostJSON("/api/v1/billing/card-checks", map[string]any{}).AssertCreated()
		declined := gateway.lastReference()
		owner.PostJSON("/api/v1/billing/card-check-confirmations", map[string]any{"reference": declined}).AssertOK()
		gateway.declines["AUTH_"+declined] = true
		outbox := tc.Mail()
		seedOctober(t, tc, owner, 400)

		start := time.Date(2026, 11, 1, 2, 0, 0, 0, time.UTC)
		tc.Clock.Freeze(start)
		_, err := tc.App.Billing.CloseMonth(t.Context(), start)
		require.NoError(t, err)
		id := owner.GetJSON("/api/v1/billing/invoices").AssertOK().String("data.0.id")
		invoiceID, err := tc.App.IDs.Decode(string(models.PrefixBillingInvoice), id)
		require.NoError(t, err)

		charge := func() {
			t.Helper()
			require.NoError(t, tc.App.Billing.ChargeInvoice(t.Context(), tc.Workspace.Workspace.ID, invoiceID))
		}

		charge()
		tc.Table("billing_invoices").AssertCount(1, map[string]any{
			"status": "past_due", "next_attempt_at": start.Add(24 * time.Hour),
		})
		tc.Table("billing_accounts").AssertCount(1, map[string]any{"status": "past_due"})

		for _, day := range []int{1, 3, 7} {
			tc.Clock.Freeze(start.AddDate(0, 0, day))
			charge()
		}
		tc.Table("billing_invoices").AssertCount(1, map[string]any{
			"status": "past_due", "next_attempt_at": start.AddDate(0, 0, 15),
		})
		tc.Table("workspaces").AssertCount(0, map[string]any{"suspended_reason": "unpaid"})

		tc.Clock.Freeze(start.AddDate(0, 0, 15))
		charge()
		tc.Table("workspaces").AssertCount(1, map[string]any{"suspended_reason": "unpaid"})
		tc.Table("billing_accounts").AssertCount(1, map[string]any{"status": "suspended"})
		tc.Drain()
		mail.AssertSent(t, outbox, func(m appmail.BillingSuspendedMail) bool { return m.Month == "October 2026" })

		// The rest of the workspace refuses changes, but billing stays open
		// so the owner can add a card that works, which pays at once.
		owner.PostJSON("/api/v1/tags", map[string]any{"name": "vip"}).
			AssertJSONPath("code", "workspace_suspended")
		owner.PostJSON("/api/v1/billing/card-checks", map[string]any{}).AssertCreated()
		owner.PostJSON("/api/v1/billing/card-check-confirmations", map[string]any{
			"reference": gateway.lastReference(),
		}).AssertOK()
		tc.Drain()

		owner.GetJSON("/api/v1/billing/invoices").AssertOK().AssertJSONPath("data.0.status", "paid")
		tc.Table("workspaces").AssertCount(0, map[string]any{"suspended_reason": "unpaid"})
		tc.Table("billing_accounts").AssertCount(1, map[string]any{"status": "card_on_file"})
	})
}

/*
seedOctober adds conversations a customer opened in October.
*/
func seedOctober(t *testing.T, tc *tests.TestCase, owner *testkit.Client, count int) {
	t.Helper()

	inbox, err := factories.DefaultInbox(t.Context(), tc.App, tc.Workspace.Workspace)
	require.NoError(t, err)
	owner.PostJSON("/api/v1/conversations", map[string]any{
		"inbox_id": models.PublicID(models.PrefixInbox, inbox.Inbox.ID), "author": "contact",
		"subject": "Seed", "body": "Seed", "contact": map[string]any{"email": "ann@example.com", "name": "Ann"},
	}).AssertCreated()
	_, err = tc.Operator().Exec(t.Context(), `
		INSERT INTO conversations (workspace_id, number, inbox_id, channel_connection_id, contact_id, status)
		SELECT workspace_id, number + g, inbox_id, channel_connection_id, contact_id, status
		FROM conversations, generate_series(1, $1::int) AS g`, count)
	require.NoError(t, err)
	_, err = tc.Operator().Exec(t.Context(), `
		INSERT INTO messages (workspace_id, conversation_id, type, author_type, body, created_at)
		SELECT workspace_id, id, 'message', 'contact', 'Help', '2026-10-05T10:00:00Z' FROM conversations
		WHERE number > (SELECT min(number) FROM conversations);
		UPDATE billing_accounts SET created_at = '2026-09-01T00:00:00Z';`)
	require.NoError(t, err)
}

func TestRefundsAndDisputes(t *testing.T) {
	t.Parallel()

	t.Run("adds up refunds from the dashboard and tracks a dispute until settled", func(t *testing.T) {
		t.Parallel()
		tc, gateway := newBillingCase(t)
		owner := tc.ActingAsOwner()
		owner.PostJSON("/api/v1/billing/card-checks", map[string]any{}).AssertCreated()
		owner.PostJSON("/api/v1/billing/card-check-confirmations", map[string]any{
			"reference": gateway.lastReference(),
		}).AssertOK()
		seedOctober(t, tc, owner, 400)

		start := time.Date(2026, 11, 1, 2, 0, 0, 0, time.UTC)
		tc.Clock.Freeze(start)
		_, err := tc.App.Billing.CloseMonth(t.Context(), start)
		require.NoError(t, err)
		tc.Drain()
		owner.GetJSON("/api/v1/billing/invoices").AssertOK().AssertJSONPath("data.0.status", "paid")

		var reference string
		var total int64
		require.NoError(t, tc.Operator().QueryRow(t.Context(), `
			SELECT c.reference, i.total_minor FROM billing_charges c JOIN billing_invoices i ON i.id = c.invoice_id
			WHERE c.status = 'succeeded'`).Scan(&reference, &total))

		send := func(event string, data map[string]any) {
			t.Helper()
			raw, err := json.Marshal(map[string]any{"event": event, "data": data})
			require.NoError(t, err)
			tc.Client().WithHeader(paystack.SignatureHeader, paystack.Sign(webhookSecret, tc.Clock.Now(), raw)).
				Send("POST", "/webhooks/billing", raw).AssertOK()
			tc.Drain()
		}

		// A partial refund, sent twice, counts once.
		refund := map[string]any{
			"id": 81, "status": "processed", "transaction_reference": reference,
			"amount": strconv.FormatInt(total/4, 10),
		}
		send("refund.processed", refund)
		send("refund.processed", refund)
		tc.Table("billing_invoices").AssertCount(1, map[string]any{"status": "paid", "refunded_minor": total / 4})

		// The rest never takes the refunded amount past the total.
		send("refund.processed", map[string]any{
			"id": 82, "status": "processed", "transaction_reference": reference, "amount": total,
		})
		owner.GetJSON("/api/v1/billing/invoices").AssertOK().AssertJSONPath("data.0.refunded_minor", total)

		dispute := map[string]any{
			"id": 9, "status": "awaiting-merchant-feedback", "transaction": map[string]any{"reference": reference},
		}
		send("charge.dispute.create", dispute)
		owner.GetJSON("/api/v1/billing/invoices").AssertOK().AssertJSONPath("data.0.dispute_status", "open")

		// A reminder after the dispute was settled leaves it settled.
		send("charge.dispute.resolve", map[string]any{
			"id": 9, "status": "resolved", "resolution": "declined",
			"transaction": map[string]any{"reference": reference},
		})
		dispute["status"] = "awaiting-bank-feedback"
		send("charge.dispute.remind", dispute)
		owner.GetJSON("/api/v1/billing/invoices").AssertOK().AssertJSONPath("data.0.dispute_status", "won")
	})
}
