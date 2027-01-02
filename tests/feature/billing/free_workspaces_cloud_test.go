//go:build cloud

package billing_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/models"
	"github.com/dimmihq/dimmi/tests"
)

func TestFreeWorkspacesAreNeverBilled(t *testing.T) {
	t.Parallel()

	october := time.Date(2026, 10, 20, 9, 0, 0, 0, time.UTC)
	november := time.Date(2026, 11, 1, 2, 0, 0, 0, time.UTC)

	t.Run("keeps its dashboard, its agent and its videos without a card", func(t *testing.T) {
		t.Parallel()
		tc, _ := newBillingCase(t)
		owner := tc.ActingAsOwner()
		workspace := tc.Workspace.Workspace.ID
		seedOctober(t, tc, owner, 420)
		tc.Clock.Freeze(october)

		closed, err := tc.App.Billing.GateCards(t.Context())
		require.NoError(t, err)
		require.Equal(t, 1, closed)
		owner.GetJSON("/api/v1/tags").AssertStatus(402)

		// The gate opens at once, and the next sweep starts the agent again.
		tc.App.Billing.FreeWorkspaces = []ids.UUID{workspace}
		owner.GetJSON("/api/v1/tags").AssertOK()

		for range 2 {
			closed, err = tc.App.Billing.GateCards(t.Context())
			require.NoError(t, err)
			assert.Equal(t, 0, closed)
		}

		owner.GetJSON("/api/v1/billing").AssertOK().
			AssertJSONPath("data.card_required_at", nil).AssertJSONPath("data.ai_paused_at", nil)
		require.NoError(t, tc.App.Billing.RequireCard(t.Context(), workspace))
		require.NoError(t, tc.App.Billing.CheckVideo(t.Context(), workspace))
	})

	t.Run("charges no card it has, neither for the plan nor for a month", func(t *testing.T) {
		t.Parallel()
		tc, gateway := newBillingCase(t)
		owner := tc.ActingAsOwner()
		seedOctober(t, tc, owner, 420)
		tc.Clock.Freeze(october)
		closed, err := tc.App.Billing.GateCards(t.Context())
		require.NoError(t, err)
		require.Equal(t, 1, closed, "its free start ended")

		// Adding a card would start the plan of any other workspace.
		tc.App.Billing.FreeWorkspaces = []ids.UUID{tc.Workspace.Workspace.ID}
		saveCard(owner, gateway)
		_, err := tc.App.Billing.GateCards(t.Context())
		require.NoError(t, err)

		tc.Clock.Freeze(november)
		issued, err := tc.App.Billing.CloseMonth(t.Context(), november)
		require.NoError(t, err)
		tc.Drain()

		assert.Equal(t, 0, issued)
		assert.Empty(t, gateway.charges)
	})

	t.Run("is named by its public id in the settings", func(t *testing.T) {
		t.Parallel()
		own, demo := ids.New(), ids.New()
		tc := tests.New(t, tests.WithEnv(
			"DIMMI_BILLING__PAYSTACK__SECRET_KEY=sk_test_billing",
			"DIMMI_BILLING__PAYSTACK__WEBHOOK_SECRET="+webhookSecret,
			"DIMMI_BILLING__FREE_WORKSPACES="+models.PublicID(models.PrefixWorkspace, own)+
				","+models.PublicID(models.PrefixWorkspace, demo),
		))

		assert.Equal(t, []ids.UUID{own, demo}, tc.App.Billing.FreeWorkspaces)
	})

	t.Run("still asks every other workspace for a card", func(t *testing.T) {
		t.Parallel()
		tc, _ := newBillingCase(t)
		owner := tc.ActingAsOwner()
		tc.App.Billing.FreeWorkspaces = []ids.UUID{ids.New()}
		seedOctober(t, tc, owner, 420)
		tc.Clock.Freeze(october)

		closed, err := tc.App.Billing.GateCards(t.Context())
		require.NoError(t, err)
		assert.Equal(t, 1, closed)
		require.ErrorIs(t, tc.App.Billing.RequireCard(t.Context(), tc.Workspace.Workspace.ID),
			exceptions.ErrCardRequired)
	})
}
