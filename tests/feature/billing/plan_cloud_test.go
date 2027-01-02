//go:build cloud

package billing_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/testkit"

	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/tests"
)

func TestMonthlyPlan(t *testing.T) {
	t.Parallel()

	t.Run("charges the days left once the free start ends, then each month ahead", func(t *testing.T) {
		t.Parallel()
		tc, gateway := newBillingCase(t)
		owner := tc.ActingAsOwner()
		saveCard(owner, gateway)
		seedOctober(t, tc, owner, 420)
		tc.Clock.Freeze(time.Date(2026, 10, 20, 9, 0, 0, 0, time.UTC))

		for range 2 {
			closed, err := tc.App.Billing.GateCards(t.Context())
			require.NoError(t, err)
			assert.Equal(t, 0, closed, "a workspace with a card keeps its dashboard")
		}
		tc.Drain()

		// 12 of October's 31 days are left: $19 × 12 / 31.
		require.Len(t, gateway.charges, 1, "the plan starts once")
		assert.InDelta(t, 735, gateway.charges[0]["amount"], 0)
		first := owner.GetJSON("/api/v1/billing/invoices").AssertOK().
			AssertJSONPath("data.0.status", "paid").String("data.0.id")
		owner.GetJSON("/api/v1/billing/invoices/"+first).AssertOK().
			AssertJSONPath("data.lines.0.kind", "plan").
			AssertJSONPath("data.lines.0.description", "dimmi plan, 20 to 31 October 2026")
		owner.GetJSON("/api/v1/billing/usage").AssertOK().
			AssertJSONPath("data.free_ended", true).
			AssertJSONPath("data.plan_amount_minor", float64(1900)).
			AssertJSONPath("data.plan_billed_until", "2026-11-01T00:00:00Z")

		november := time.Date(2026, 11, 1, 2, 0, 0, 0, time.UTC)
		tc.Clock.Freeze(november)
		for _, want := range []int{1, 0} {
			issued, err := tc.App.Billing.CloseMonth(t.Context(), november)
			require.NoError(t, err)
			assert.Equal(t, want, issued)
		}
		_, err := tc.App.Billing.GateCards(t.Context())
		require.NoError(t, err)
		tc.Drain()

		// November's $19, and October's 20 past the free 100 and the 300.
		require.Len(t, gateway.charges, 2)
		assert.InDelta(t, 1900+150, gateway.charges[1]["amount"], 0)
		owner.GetJSON("/api/v1/billing/usage").AssertOK().
			AssertJSONPath("data.plan_billed_until", "2026-12-01T00:00:00Z")
	})

	t.Run("ends the free start after 30 days without a single conversation", func(t *testing.T) {
		t.Parallel()
		tc, gateway := newBillingCase(t)
		owner := tc.ActingAsOwner()
		ends, err := time.Parse(time.RFC3339, owner.GetJSON("/api/v1/billing/usage").AssertOK().
			String("data.free_ends_at"))
		require.NoError(t, err)

		tc.Clock.Freeze(ends.Add(-time.Hour))
		owner = tc.ActingAsOwner()
		closed, err := tc.App.Billing.GateCards(t.Context())
		require.NoError(t, err)
		assert.Equal(t, 0, closed)
		owner.GetJSON("/api/v1/tags").AssertOK()

		tc.Clock.Freeze(ends.Add(time.Hour))
		closed, err = tc.App.Billing.GateCards(t.Context())
		require.NoError(t, err)
		assert.Equal(t, 1, closed)
		owner.GetJSON("/api/v1/tags").AssertStatus(402)
		assert.NotEmpty(t, owner.GetJSON("/api/v1/billing").AssertOK().String("data.ai_paused_at"))
		assert.Empty(t, gateway.charges)

		saveCard(owner, gateway)
		tc.Drain()
		assert.Len(t, gateway.charges, 1, "adding the card starts the plan")
		owner.GetJSON("/api/v1/tags").AssertOK()
	})

	t.Run("charges nothing during the free start, card or not", func(t *testing.T) {
		t.Parallel()
		tc, gateway := newBillingCase(t)
		owner := tc.ActingAsOwner()
		saveCard(owner, gateway)
		seedOctober(t, tc, owner, 60)
		tc.Clock.Freeze(time.Date(2026, 10, 20, 9, 0, 0, 0, time.UTC))
		_, err := tc.App.Billing.GateCards(t.Context())
		require.NoError(t, err)
		issued, err := tc.App.Billing.CloseMonth(t.Context(), time.Date(2026, 11, 1, 2, 0, 0, 0, time.UTC))
		require.NoError(t, err)
		tc.Drain()

		assert.Equal(t, 0, issued)
		assert.Empty(t, gateway.charges)
	})

	t.Run("does not charge a suspended workspace for the month ahead", func(t *testing.T) {
		t.Parallel()
		tc, gateway := newBillingCase(t)
		owner := tc.ActingAsOwner()
		saveCard(owner, gateway)
		_, err := tc.Operator().Exec(t.Context(), `UPDATE billing_accounts SET created_at = '2026-09-01T00:00:00Z',
			free_ended_at = '2026-09-10T00:00:00Z', plan_started_at = '2026-09-10T00:00:00Z',
			plan_billed_until = '2026-10-01T00:00:00Z', status = 'suspended'`)
		require.NoError(t, err)

		issued, err := tc.App.Billing.CloseMonth(t.Context(), time.Date(2026, 11, 1, 2, 0, 0, 0, time.UTC))
		require.NoError(t, err)
		assert.Equal(t, 0, issued)
	})
}

func TestLongAIConversations(t *testing.T) {
	t.Parallel()
	tc, _ := newBillingCase(t)
	owner := tc.ActingAsOwner()
	seedOctober(t, tc, owner, 1)

	// One conversation with 2 AI replies that cost 25 cents on dimmi's
	// models: 2 further units, where the replies alone would add none.
	_, err := tc.Operator().Exec(t.Context(), `
		WITH talk AS (SELECT id, workspace_id FROM conversations ORDER BY number DESC LIMIT 1),
		said AS (
			INSERT INTO messages (workspace_id, conversation_id, type, author_type, body, created_at)
			SELECT workspace_id, id, 'message', 'agent', 'Here to help',
				'2026-10-05T10:01:00Z'::timestamptz + g * interval '1 minute'
			FROM talk, generate_series(1, 2) AS g
		), run AS (
			INSERT INTO ai_runs (workspace_id, agent_id, conversation_id, kind, status, config_snapshot, created_at)
			SELECT t.workspace_id, a.id, t.id, 'conversation', 'completed', '{}', '2026-10-05T10:01:00Z'
			FROM talk t, (SELECT id FROM ai_agents LIMIT 1) a RETURNING id, workspace_id
		), key AS (
			INSERT INTO ai_provider_keys (workspace_id, provider, name, auth_type, status)
			SELECT workspace_id, 'dimmi', 'Built-in', 'managed', 'valid' FROM run
			ON CONFLICT DO NOTHING RETURNING id
		)
		INSERT INTO ai_run_steps (workspace_id, run_id, seq, kind, provider, status, cost_micros, provider_key_id)
		SELECT workspace_id, run.id, 1, 'generate', 'dimmi', 'ok', 250000,
			coalesce((SELECT id FROM key), (SELECT id FROM ai_provider_keys WHERE auth_type = 'managed' LIMIT 1))
		FROM run`)
	require.NoError(t, err)
	tc.Clock.Freeze(time.Date(2026, 10, 20, 9, 0, 0, 0, time.UTC))

	owner.GetJSON("/api/v1/billing/usage").AssertOK().
		AssertJSONPath("data.counts.ai_conversations", float64(1)).
		AssertJSONPath("data.counts.extra_ai_units", float64(2)).
		AssertJSONPath("data.free_conversations_used", float64(3))
}

/*
saveCard saves a card that works for the workspace.
*/
func saveCard(owner *testkit.Client, gateway *fakePaystack) {
	owner.PostJSON("/api/v1/billing/card-checks", map[string]any{}).AssertCreated()
	owner.PostJSON("/api/v1/billing/card-check-confirmations", map[string]any{
		"reference": gateway.lastReference(),
	}).AssertOK()
}

func TestFreeVideos(t *testing.T) {
	t.Parallel()

	t.Run("are 3, and the next waits for a card", func(t *testing.T) {
		t.Parallel()
		tc, gateway := newBillingCase(t)
		owner := tc.ActingAsOwner()
		owner.GetJSON("/api/v1/billing").AssertOK()
		tc.Clock.Freeze(time.Date(2026, 10, 20, 9, 0, 0, 0, time.UTC))
		owner = tc.ActingAsOwner()
		workspace := tc.Workspace.Workspace.ID

		seedVideos(t, tc, 2)
		require.NoError(t, tc.App.VideoAllowance.CheckVideo(t.Context(), workspace))

		_, err := tc.Operator().Exec(t.Context(), `
			INSERT INTO article_videos (workspace_id, kind, title, request, status)
			SELECT id, 'how_to', 'Invite a teammate', 'Show it', 'rendering' FROM workspaces`)
		require.NoError(t, err)
		require.ErrorIs(t, tc.App.VideoAllowance.CheckVideo(t.Context(), workspace), exceptions.ErrFreeVideosUsed,
			"one being made counts too")
		owner.GetJSON("/api/v1/tags").AssertOK()
		owner.GetJSON("/api/v1/billing/usage").AssertOK().
			AssertJSONPath("data.counts.videos", 2).
			AssertJSONPath("data.included_videos", 3).
			AssertJSONPath("data.total_minor", 0)

		saveCard(owner, gateway)
		require.NoError(t, tc.App.VideoAllowance.CheckVideo(t.Context(), workspace))
	})

	t.Run("do not come back the next month", func(t *testing.T) {
		t.Parallel()
		tc, _ := newBillingCase(t)
		owner := tc.ActingAsOwner()
		owner.GetJSON("/api/v1/billing").AssertOK()
		seedVideos(t, tc, 2)
		tc.Clock.Freeze(time.Date(2026, 11, 2, 9, 0, 0, 0, time.UTC))

		tc.ActingAsOwner().GetJSON("/api/v1/billing/usage").AssertOK().
			AssertJSONPath("data.counts.videos", 0).
			AssertJSONPath("data.included_videos", 1)
	})
}

/*
seedVideos makes videos on 5 October 2026, on voices that cost money.
*/
func seedVideos(t *testing.T, tc *tests.TestCase, count int) {
	t.Helper()

	_, err := tc.Operator().Exec(t.Context(), `
		WITH run AS (
			INSERT INTO ai_runs (workspace_id, agent_id, kind, status, config_snapshot, created_at)
			SELECT workspace_id, id, 'task', 'completed', '{"purpose": "video"}', '2026-10-05T10:00:00Z'
			FROM (SELECT * FROM ai_agents LIMIT 1) a, generate_series(1, $1) RETURNING id, workspace_id
		)
		INSERT INTO ai_run_steps (workspace_id, run_id, seq, kind, provider, status, cost_micros)
		SELECT workspace_id, id, seq, 'tool_call', provider, 'ok', cost FROM run,
			(VALUES (1, 'voice:fish-audio', 120000), (2, 'video:made', 0)) AS made (seq, provider, cost)`, count)
	require.NoError(t, err)
}
