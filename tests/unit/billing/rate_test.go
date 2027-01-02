package billing_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/app/billing"
)

func prices(t *testing.T, currency billing.Currency) billing.Prices {
	t.Helper()

	book, err := billing.LoadPriceBook("2027-01")
	require.NoError(t, err)
	p, err := book.In(currency)
	require.NoError(t, err)

	return p
}

func TestRate(t *testing.T) {
	t.Parallel()

	t.Run("matches the pricing page's 1,000 conversations at 70% AI", func(t *testing.T) {
		t.Parallel()
		bill := billing.Rate(billing.USD, prices(t, billing.USD), billing.Usage{AIManaged: 700, Human: 300})

		// 400 × 15¢ + 200 × 12¢ for AI past the free 100, 300 × 7.5¢ for human.
		assert.Equal(t, int64(6000+2400+2250), bill.Total)
		assert.Equal(t, "AI conversations, 101–500", bill.Lines[0].Description)
		assert.Equal(t, "$0.15", bill.Lines[0].Rate)
		assert.Equal(t, billing.LineFreeConversations, bill.Lines[len(bill.Lines)-1].Kind)
	})

	t.Run("costs nothing inside the free 100", func(t *testing.T) {
		t.Parallel()
		bill := billing.Rate(billing.NGN, prices(t, billing.NGN), billing.Usage{AIManaged: 60, Human: 40})

		assert.Equal(t, int64(0), bill.Total)
	})

	t.Run("gives the free 100 once", func(t *testing.T) {
		t.Parallel()
		usage := billing.Usage{AIManaged: 90, Human: 20}

		usage.FreeUsedBefore = 70
		bill := billing.Rate(billing.USD, prices(t, billing.USD), usage)
		assert.Equal(t, int64(60*15+20*7.5), bill.Total, "only 30 are left")
		assert.Equal(t, "First 100 conversations, free once", bill.Lines[len(bill.Lines)-1].Description)
		assert.Equal(t, int64(30), bill.Lines[len(bill.Lines)-1].Quantity)

		usage.FreeUsedBefore = 100
		bill = billing.Rate(billing.USD, prices(t, billing.USD), usage)
		assert.Equal(t, int64(90*15+20*7.5), bill.Total)
		assert.Equal(t, "AI conversations, 1–90", bill.Lines[0].Description)
		assert.Len(t, bill.Lines, 2, "no free line once they are used up")
	})

	t.Run("prices AI on the workspace's own key at the human rate, above dimmi's AI", func(t *testing.T) {
		t.Parallel()
		bill := billing.Rate(billing.NGN, prices(t, billing.NGN), billing.Usage{AIManaged: 150, AIOwn: 50})

		// 50 managed past the free 100 at ₦100, then 50 own-key at ₦50.
		assert.Equal(t, int64(50*10000+50*5000), bill.Total)
		assert.Equal(t, "AI conversations on your own key, 151–200", bill.Lines[1].Description)
	})

	t.Run("counts every 10 AI replies as one more conversation", func(t *testing.T) {
		t.Parallel()
		bill := billing.Rate(billing.USD, prices(t, billing.USD), billing.Usage{AIManaged: 100, AIManagedExtra: 3})

		assert.Equal(t, int64(3*15), bill.Total)
	})

	t.Run("adds the flat price of each video with a presenter", func(t *testing.T) {
		t.Parallel()
		usage := billing.Usage{PresenterVideos: 3, PresenterMicros: 1_500_000}
		bill := billing.Rate(billing.USD, prices(t, billing.USD), usage)

		assert.Equal(t, int64(150), bill.Total)
		assert.Equal(t, billing.LinePresenterVideos, bill.Lines[0].Kind)
		assert.Equal(t, int64(3), bill.Lines[0].Quantity)
		assert.Equal(t, "$0.50", bill.Lines[0].Rate)
	})

	t.Run("charges credits past the free allowance in the bill's currency", func(t *testing.T) {
		t.Parallel()
		// $3 of model cost is $6 of credits, ₦9,000 at the book's rate; ₦3,000 is free.
		usage := billing.Usage{CreditRuns: 12, CreditCostMicros: 3_000_000}
		bill := billing.Rate(billing.NGN, prices(t, billing.NGN), usage)

		assert.Equal(t, int64(900000-300000), bill.Total)
		assert.Equal(t, "First ₦3000 of AI credits, free once", bill.Lines[1].Description)
	})

	t.Run("gives the free credits once", func(t *testing.T) {
		t.Parallel()
		// $0.75 of earlier model cost used $1.50 of the $2, so 50¢ is left.
		usage := billing.Usage{CreditRuns: 4, CreditCostMicros: 1_000_000, CreditMicrosBefore: 750_000}
		assert.Equal(t, int64(150), billing.Rate(billing.USD, prices(t, billing.USD), usage).Total)

		usage.CreditMicrosBefore = 5_000_000
		assert.Equal(t, int64(200), billing.Rate(billing.USD, prices(t, billing.USD), usage).Total)
	})

	t.Run("prices broadcast email per thousand", func(t *testing.T) {
		t.Parallel()
		bill := billing.Rate(billing.USD, prices(t, billing.USD), billing.Usage{Emails: 4000})

		assert.Equal(t, int64(200), bill.Total)
		assert.Equal(t, "$0.50 per 1,000", bill.Lines[0].Rate)
	})
}
