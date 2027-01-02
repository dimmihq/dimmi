//go:build cloud

package billing_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/mail"
	"github.com/dimmihq/dimmi/framework/testkit"

	appmail "github.com/dimmihq/dimmi/app/mail"
)

func TestBillingIsDashboardOnly(t *testing.T) {
	t.Parallel()

	tc, _ := newBillingCase(t)
	token := tc.ActingAsToken(tc.Workspace.Owner, "billing:read", "billing:write")

	token.GetJSON("/api/v1/billing").AssertStatus(403).AssertJSONPath("code", "first_party_only")
	token.GetJSON("/api/v1/billing/usage").AssertStatus(403)
	token.PostJSON("/api/v1/billing/card-checks", map[string]any{}).AssertStatus(403)
	tc.ActingAsOwner().GetJSON("/api/v1/billing").AssertOK()
}

func TestCardGate(t *testing.T) {
	t.Parallel()

	t.Run("closes the dashboard past the free conversations and opens it once a card is added", func(t *testing.T) {
		t.Parallel()
		tc, gateway := newBillingCase(t)
		owner := tc.ActingAsOwner()
		token := tc.ActingAsToken(tc.Workspace.Owner, "conversations:read")
		outbox := tc.Mail()
		seedOctober(t, tc, owner, 150)
		tc.Clock.Freeze(time.Date(2026, 10, 20, 9, 0, 0, 0, time.UTC))

		closed, err := tc.App.Billing.GateCards(t.Context())
		require.NoError(t, err)
		assert.Equal(t, 1, closed)
		closed, err = tc.App.Billing.GateCards(t.Context())
		require.NoError(t, err)
		assert.Equal(t, 0, closed, "a workspace already asked is not asked again")
		tc.Drain()
		mail.AssertSent(t, outbox, func(m appmail.BillingCardRequiredMail) bool {
			return m.Workspace != "" && m.AIPaused
		})
		assert.NotEmpty(t, owner.GetJSON("/api/v1/billing").AssertOK().String("data.ai_paused_at"))

		owner.GetJSON("/api/v1/tags").AssertStatus(402).AssertJSONPath("code", "card_required")
		owner.PostJSON("/api/v1/tags", testkit.JSON{"name": "vip"}).AssertStatus(402)
		owner.GetJSON("/api/v1/billing").AssertOK().AssertJSONPath("data.status", "free")
		owner.GetJSON("/api/v1/workspace").AssertOK()
		owner.GetJSON("/api/v1/me").AssertOK()
		token.GetJSON("/api/v1/tags").AssertOK()

		owner.PostJSON("/api/v1/billing/card-checks", map[string]any{}).AssertCreated()
		owner.PostJSON("/api/v1/billing/card-check-confirmations", map[string]any{
			"reference": gateway.lastReference(),
		}).AssertOK().AssertJSONPath("data.card_required_at", nil).
			AssertJSONPath("data.ai_paused_at", nil)
		owner.GetJSON("/api/v1/tags").AssertOK()
	})

	t.Run("leaves a workspace inside its free conversations open", func(t *testing.T) {
		t.Parallel()
		tc, _ := newBillingCase(t)
		owner := tc.ActingAsOwner()
		owner.PatchJSON("/api/v1/billing", map[string]any{"billing_email": "accounts@example.com"}).AssertOK()
		outbox := tc.Mail()
		seedOctober(t, tc, owner, 50)
		tc.Clock.Freeze(time.Date(2026, 10, 20, 9, 0, 0, 0, time.UTC))

		for range 2 {
			closed, err := tc.App.Billing.GateCards(t.Context())
			require.NoError(t, err)
			assert.Equal(t, 0, closed)
		}
		tc.Drain()
		owner.GetJSON("/api/v1/tags").AssertOK()

		notices := freeNotices(outbox)
		require.Len(t, notices, 1, "each share is told once")
		assert.Equal(t, appmail.BillingFreeUsedMail{
			Name: notices[0].Name, Workspace: tc.Workspace.Workspace.Name, Used: 50, Free: 100,
			Ends: notices[0].Ends, Fee: "$19", Included: 300,
			BillingURL: notices[0].BillingURL,
		}, notices[0])
		for _, sent := range outbox.Sent() {
			for _, to := range sent.Message.To {
				assert.NotEqual(t, "accounts@example.com", to.Email, "only owners and admins hear about cards")
			}
		}
		owner.GetJSON("/api/v1/billing/usage").AssertOK().AssertJSONPath("data.free_conversations", float64(100)).
			AssertJSONPath("data.free_conversations_once", true).
			AssertJSONPath("data.free_conversations_used", float64(50))
	})

	t.Run("says the last free conversation is used at 100", func(t *testing.T) {
		t.Parallel()
		tc, _ := newBillingCase(t)
		owner := tc.ActingAsOwner()
		outbox := tc.Mail()
		seedOctober(t, tc, owner, 100)
		tc.Clock.Freeze(time.Date(2026, 10, 20, 9, 0, 0, 0, time.UTC))

		closed, err := tc.App.Billing.GateCards(t.Context())
		require.NoError(t, err)
		assert.Equal(t, 0, closed, "the 100th conversation is still free")
		tc.Drain()

		notices := freeNotices(outbox)
		require.Len(t, notices, 1, "only the largest share passed is told")
		assert.Equal(t, int64(100), notices[0].Used)
	})
}

func TestFreeConversationsAreGivenOnce(t *testing.T) {
	t.Parallel()

	t.Run("never renews the free conversations, even after old ones are deleted", func(t *testing.T) {
		t.Parallel()
		tc, _ := newBillingCase(t)
		owner := tc.ActingAsOwner()
		owner.GetJSON("/api/v1/billing").AssertOK()
		outbox := tc.Mail()
		seedOctober(t, tc, owner, 80)
		november := time.Date(2026, 11, 1, 2, 0, 0, 0, time.UTC)
		tc.Clock.Freeze(november)

		// October comes to nothing, so it makes no invoice, but it is closed
		// once: closing it again must not charge for its own conversations.
		for range 2 {
			issued, err := tc.App.Billing.CloseMonth(t.Context(), november)
			require.NoError(t, err)
			assert.Equal(t, 0, issued)
		}

		_, err := tc.Operator().Exec(t.Context(), `
			UPDATE conversations SET deleted_at = '2026-11-01T00:00:00Z'
			WHERE number <= (SELECT min(number) + 50 FROM conversations);
			INSERT INTO messages (workspace_id, conversation_id, type, author_type, body, created_at)
			SELECT workspace_id, id, 'message', 'contact', 'Hello again', '2026-11-02T10:00:00Z' FROM conversations
			WHERE deleted_at IS NULL`)
		require.NoError(t, err)
		tc.Clock.Freeze(time.Date(2026, 11, 3, 9, 0, 0, 0, time.UTC))

		// 30 more make 110: the last 10 are past the free start, so the plan is due.
		owner.GetJSON("/api/v1/billing/usage").AssertOK().
			AssertJSONPath("data.free_conversations_used", float64(100)).
			AssertJSONPath("data.lines.0.quantity", float64(20))
		closed, err := tc.App.Billing.GateCards(t.Context())
		require.NoError(t, err)
		assert.Equal(t, 1, closed)
		tc.Drain()
		mail.AssertSent(t, outbox, func(m appmail.BillingCardRequiredMail) bool { return m.AIPaused })
	})

	t.Run("says the agent stopped when the dashboard was already closed", func(t *testing.T) {
		t.Parallel()
		tc, _ := newBillingCase(t)
		owner := tc.ActingAsOwner()
		seedOctober(t, tc, owner, 101)
		tc.Clock.Freeze(time.Date(2026, 10, 20, 9, 0, 0, 0, time.UTC))
		require.Error(t, tc.App.Billing.RequireCard(t.Context(), tc.Workspace.Workspace.ID))
		owner.GetJSON("/api/v1/billing").AssertOK().AssertJSONPath("data.ai_paused_at", nil)
		outbox := tc.Mail()

		for range 2 {
			_, err := tc.App.Billing.GateCards(t.Context())
			require.NoError(t, err)
		}
		tc.Drain()

		told := 0
		for _, sent := range outbox.Sent() {
			if m, ok := sent.Mailable.(appmail.BillingCardRequiredMail); ok && m.AIPaused {
				told++
			}
		}
		assert.Equal(t, 1, told)
	})
}

func TestFreeCreditsAreGivenOnce(t *testing.T) {
	t.Parallel()
	tc, _ := newBillingCase(t)
	owner := tc.ActingAsOwner()
	owner.GetJSON("/api/v1/billing").AssertOK()

	// Each run costs 60 cents, which is $1.20 of credits.
	run := func(at string) {
		_, err := tc.Operator().Exec(t.Context(), `
			WITH run AS (
				INSERT INTO ai_runs (workspace_id, agent_id, kind, status, config_snapshot, created_at)
				SELECT workspace_id, id, 'task', 'completed', '{}', $1 FROM ai_agents LIMIT 1 RETURNING id, workspace_id
			)
			INSERT INTO ai_run_steps (workspace_id, run_id, seq, kind, provider, status, cost_micros)
			SELECT workspace_id, id, 1, 'tool_call', 'cloudflare:browser-run', 'ok', 600000 FROM run`, at)
		require.NoError(t, err)
	}

	run("2026-10-05T10:00:00Z")
	_, err := tc.Operator().Exec(t.Context(), `UPDATE billing_accounts SET created_at = '2026-09-01T00:00:00Z'`)
	require.NoError(t, err)

	november := time.Date(2026, 11, 1, 2, 0, 0, 0, time.UTC)
	tc.Clock.Freeze(november)
	_, err = tc.App.Billing.CloseMonth(t.Context(), november)
	require.NoError(t, err)
	_, err = tc.Operator().Exec(t.Context(), `DELETE FROM ai_runs`)
	require.NoError(t, err)

	run("2026-11-02T10:00:00Z")
	tc.Clock.Freeze(time.Date(2026, 11, 3, 9, 0, 0, 0, time.UTC))

	// 80 cents of the $2 were left, so 40 cents are owed. Only running out
	// of free conversations stops the AI agent.
	owner.GetJSON("/api/v1/billing/usage").AssertOK().AssertJSONPath("data.total_minor", float64(40))
	closed, err := tc.App.Billing.GateCards(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 1, closed)
	owner.GetJSON("/api/v1/billing").AssertOK().AssertJSONPath("data.ai_paused_at", nil)
}

func TestBroadcastNeedsACard(t *testing.T) {
	t.Parallel()

	t.Run("asks for a card before the first broadcast", func(t *testing.T) {
		t.Parallel()
		tc, gateway := newBillingCase(t)
		owner := tc.ActingAsOwner()
		id := owner.PostJSON("/api/v1/broadcasts", testkit.JSON{"name": "News", "channel": "chat"}).
			AssertCreated().String("data.id")

		owner.PostJSON("/api/v1/broadcasts/"+id+"/send", nil).
			AssertStatus(402).AssertJSONPath("code", "card_required")
		owner.GetJSON("/api/v1/tags").AssertStatus(402)
		_, err := tc.App.Billing.GateCards(t.Context())
		require.NoError(t, err)
		owner.GetJSON("/api/v1/billing").AssertOK().AssertJSONPath("data.ai_paused_at", nil)

		owner.PostJSON("/api/v1/billing/card-checks", map[string]any{}).AssertCreated()
		owner.PostJSON("/api/v1/billing/card-check-confirmations", map[string]any{
			"reference": gateway.lastReference(),
		}).AssertOK()
		owner.GetJSON("/api/v1/tags").AssertOK()
	})
}

/*
freeNotices returns the free conversation notices sent.
*/
func freeNotices(outbox *mail.Fake) []appmail.BillingFreeUsedMail {
	var out []appmail.BillingFreeUsedMail

	for _, sent := range outbox.Sent() {
		if notice, ok := sent.Mailable.(appmail.BillingFreeUsedMail); ok {
			out = append(out, notice)
		}
	}

	return out
}
