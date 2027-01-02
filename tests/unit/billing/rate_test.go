package billing_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/app/billing"
)

func prices(t *testing.T, currency billing.Currency) billing.Prices {
	t.Helper()

	book, err := billing.LoadPriceBook("2027-02")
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

		// 200 × 15¢ + 200 × 12¢ for AI past the plan's 300, 300 × 7.5¢ for
		// human. With the $19 fee, charged for the month ahead, that is $95.50.
		assert.Equal(t, int64(3000+2400+2250), bill.Total)
		assert.Equal(t, "AI conversations, 301–500", bill.Lines[0].Description)
		assert.Equal(t, "$0.15", bill.Lines[0].Rate)
		included := bill.Lines[len(bill.Lines)-1]
		assert.Equal(t, billing.LineIncluded, included.Kind)
		assert.Equal(t, int64(300), included.Quantity)
		assert.Equal(t, "included", included.Rate)
	})

	t.Run("costs nothing inside the 300 the plan includes, AI or human", func(t *testing.T) {
		t.Parallel()
		bill := billing.Rate(billing.NGN, prices(t, billing.NGN), billing.Usage{AIManaged: 160, Human: 140})

		assert.Equal(t, int64(0), bill.Total)
		assert.Len(t, bill.Lines, 1)
	})

	t.Run("takes what is left of the free start off before the plan's conversations", func(t *testing.T) {
		t.Parallel()
		usage := billing.Usage{AIManaged: 340, Human: 20, FreeLeft: 30}

		bill := billing.Rate(billing.USD, prices(t, billing.USD), usage)
		assert.Equal(t, int64(10*15+20*7.5), bill.Total)
		free := bill.Lines[len(bill.Lines)-2]
		assert.Equal(t, "First 100 conversations, free once", free.Description)
		assert.Equal(t, int64(30), free.Quantity)
		assert.Equal(t, int64(300), bill.Lines[len(bill.Lines)-1].Quantity)
	})

	t.Run("prices AI on the workspace's own key at the human rate, above dimmi's AI", func(t *testing.T) {
		t.Parallel()
		bill := billing.Rate(billing.NGN, prices(t, billing.NGN), billing.Usage{AIManaged: 350, AIOwn: 50})

		// 50 managed past the plan's 300 at ₦100, then 50 own-key at ₦50.
		assert.Equal(t, int64(50*10000+50*5000), bill.Total)
		assert.Equal(t, "AI conversations on your own key, 351–400", bill.Lines[1].Description)
	})

	t.Run("bills the further units of long AI threads like conversations", func(t *testing.T) {
		t.Parallel()
		bill := billing.Rate(billing.USD, prices(t, billing.USD), billing.Usage{AIManaged: 300, AIManagedExtra: 3})

		assert.Equal(t, int64(3*15), bill.Total)
	})

	t.Run("passes the cost of calls on with 10% for taking the payment", func(t *testing.T) {
		t.Parallel()
		usage := billing.Usage{Calls: 2, CallCostMicros: 1_000_000}
		bill := billing.Rate(billing.USD, prices(t, billing.USD), usage)

		assert.Equal(t, int64(110), bill.Lines[0].AmountMinor)
	})

	t.Run("charges for videos past the plan's 25", func(t *testing.T) {
		t.Parallel()
		usd := billing.Rate(billing.USD, prices(t, billing.USD), billing.Usage{Videos: 28})
		ngn := billing.Rate(billing.NGN, prices(t, billing.NGN), billing.Usage{Videos: 28})

		assert.Equal(t, int64(3*25), usd.Total)
		assert.Equal(t, int64(3*37500), ngn.Total)
		assert.Equal(t, billing.Line{
			Kind: billing.LineVideos, Description: "Tutorial videos", Quantity: 3, Rate: "$0.25", AmountMinor: 75,
		}, usd.Lines[0])
		assert.Equal(t, billing.Line{
			Kind: billing.LineIncludedVideos, Description: "Tutorial videos in your plan, 25 a month", Quantity: 25,
			Rate: "included",
		}, usd.Lines[1])
	})

	t.Run("charges for videos past what is left of the free start's 3", func(t *testing.T) {
		t.Parallel()
		bill := billing.Rate(billing.USD, prices(t, billing.USD), billing.Usage{Videos: 2, VideosLeft: new(int64(1))})

		assert.Equal(t, int64(25), bill.Total)
		assert.Equal(t, "First 3 tutorial videos, free once", bill.Lines[1].Description)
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
