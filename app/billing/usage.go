package billing

import (
	"context"
	"fmt"
	"time"

	"github.com/dimmihq/dimmi/app/auth/authz"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/models"
)

/*
Period is a calendar month in UTC: from its first instant to the next
month's.
*/
type Period struct {
	Start time.Time
	End   time.Time
}

/*
MonthOf returns the calendar month, in UTC, that holds the time.
*/
func MonthOf(t time.Time) Period {
	t = t.UTC()
	start := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)

	return Period{Start: start, End: start.AddDate(0, 1, 0)}
}

/*
Statement is a period's usage rated for a workspace: the usage, the
free conversations its price book gives, how many of them are used, and
the bill it comes to on that price book in its currency. The free
conversations are given once, so FreeUsed counts from the workspace's
first, and goes past Free when the workspace did. FreeEndsAt is when the
free start ends at the latest, or when it did. Videos is how many videos
of the period cost nothing. Plan is what the price
book asks of the workspace each month; its fee is not part of the bill,
because it is charged for the month ahead.
*/
type Statement struct {
	Period     Period
	PriceBook  string
	Usage      Usage
	Free       int64
	FreeUsed   int64
	FreeEndsAt time.Time
	FreeEnded  bool
	Videos     int64
	Plan       Plan
	Bill       Bill
}

/*
Plan is a workspace's monthly plan: its fee in the currency's minor
unit, how many conversations it includes and how many of them the period
used, and since and until when it is billed, nil before it starts.
*/
type Plan struct {
	FeeMinor     int64
	Included     int64
	IncludedUsed int64
	StartedAt    *time.Time
	BilledUntil  *time.Time
}

/*
ThisMonth returns the workspace's usage so far this month, rated as it
would be billed if the month ended now.
*/
func (b *Billing) ThisMonth(ctx context.Context, m authz.Membership) (Statement, error) {
	if !m.Can("billing:read") {
		return Statement{}, exceptions.ErrForbidden
	}

	period := MonthOf(b.Clock.Now())
	period.End = b.Clock.Now()

	var out Statement

	err := b.inWorkspace(ctx, m.Workspace.ID, func(ctx context.Context, q *models.Queries) error {
		account, err := b.ensure(ctx, q, m.Workspace.ID)
		if err != nil {
			return err
		}

		out, err = b.statement(ctx, q, account, period)

		return err
	})
	if err != nil {
		return Statement{}, err
	}

	out.Period.End = MonthOf(period.Start).End

	return out, nil
}

/*
reading is what usage is read with: the account it belongs to and the
prices it is counted for.
*/
type reading struct {
	q       *models.Queries
	account models.BillingAccount
	prices  Prices
}

/*
statement meters the account's usage in the period and rates it.
*/
func (b *Billing) statement(
	ctx context.Context, q *models.Queries, account models.BillingAccount, period Period,
) (Statement, error) {
	prices, err := b.prices(account)
	if err != nil {
		return Statement{}, err
	}

	meter := reading{q: q, account: account, prices: prices}

	usage, err := meter.all(ctx, period)
	if err != nil {
		return Statement{}, err
	}

	usedBefore, err := b.freeUsedBefore(ctx, q, account, period.Start)
	if err != nil {
		return Statement{}, err
	}

	freeUsed := usedBefore + usage.Conversations()

	usage.FreeLeft, err = meter.freeLeft(ctx, period, prices.FreeConversations-usedBefore)
	if err != nil {
		return Statement{}, err
	}

	if account.FreeEndedAt != nil {
		freeUsed = min(freeUsed, usedBefore+usage.FreeLeft)
	}

	endsAt, err := meter.freeEndsAt(ctx)
	if err != nil {
		return Statement{}, err
	}

	return Statement{
		Period:     period,
		PriceBook:  account.PriceBook,
		Usage:      usage,
		Free:       prices.FreeConversations,
		FreeUsed:   freeUsed,
		FreeEndsAt: endsAt,
		FreeEnded:  account.FreeEndedAt != nil,
		Videos:     usage.videosAllowed(prices),
		Plan:       meter.plan(usage),
		Bill:       Rate(Currency(account.Currency), prices, usage),
	}, nil
}

/*
plan is the workspace's plan, and how much of it the usage took.
*/
func (r reading) plan(usage Usage) Plan {
	included := r.prices.IncludedConversations

	return Plan{
		FeeMinor: r.prices.MonthlyFee, Included: included,
		IncludedUsed: min(max(usage.Conversations()-usage.FreeLeft, 0), included),
		StartedAt:    r.account.PlanStartedAt, BilledUntil: r.account.PlanBilledUntil,
	}
}

/*
freeLeft returns how many free conversations may still come off the
period, of the left ones. Once the free start ended, only what began
before it ended is free, and the rest lapsed.
*/
func (r reading) freeLeft(ctx context.Context, period Period, left int64) (int64, error) {
	ended := r.account.FreeEndedAt

	switch {
	case left <= 0 || (ended != nil && !ended.After(period.Start)):
		return 0, nil
	case ended == nil || !ended.Before(period.End):
		return left, nil
	}

	began, err := r.conversations(ctx, Period{Start: period.Start, End: *ended})
	if err != nil {
		return 0, err
	}

	return min(left, began.Conversations()), nil
}

/*
freeEndsAt returns when the workspace's free start ends at the latest,
counted in days from when it was created, or when it ended.
*/
func (r reading) freeEndsAt(ctx context.Context) (time.Time, error) {
	if r.account.FreeEndedAt != nil {
		return *r.account.FreeEndedAt, nil
	}

	workspace, err := r.q.FindWorkspace(ctx, r.account.WorkspaceID)
	if err != nil {
		return time.Time{}, fmt.Errorf("find workspace: %w", err)
	}

	return workspace.CreatedAt.AddDate(0, 0, r.prices.FreeDays), nil
}

/*
freeUsedBefore counts how many of the free conversations given once the
workspace used before the time: what its closed months recorded, and
anything since the last of them. It never counts past the free ones.
*/
func (b *Billing) freeUsedBefore(
	ctx context.Context, q *models.Queries, account models.BillingAccount, before time.Time,
) (int64, error) {
	prices, err := b.prices(account)
	if err != nil {
		return 0, err
	}

	used := account.FreeUsed

	var since time.Time
	if account.FreeUsedUntil != nil {
		since = *account.FreeUsedUntil
	}

	if used < prices.FreeConversations && since.Before(before) {
		earlier, err := reading{q: q, account: account, prices: prices}.conversations(ctx,
			Period{Start: since, End: before})
		if err != nil {
			return 0, err
		}

		used += earlier.Conversations()
	}

	return min(used, prices.FreeConversations), nil
}

/*
creditMicrosBefore counts what the workspace's runs cost before the time:
what its closed months recorded, and anything since the last of them.
*/
func creditMicrosBefore(
	ctx context.Context, q *models.Queries, account models.BillingAccount, before time.Time,
) (int64, error) {
	var since time.Time
	if account.FreeUsedUntil != nil {
		since = *account.FreeUsedUntil
	}

	if !since.Before(before) {
		return account.FreeCreditMicros, nil
	}

	earlier, err := q.BillingCreditUsage(ctx, models.BillingCreditUsageParams{
		WorkspaceID: account.WorkspaceID, Since: since, Until: before,
	})
	if err != nil {
		return 0, fmt.Errorf("meter earlier credits: %w", err)
	}

	return account.FreeCreditMicros + earlier.CostMicros, nil
}

/*
conversations counts the workspace's billable conversations in the
period.
*/
func (r reading) conversations(ctx context.Context, period Period) (Usage, error) {
	conversations, err := r.q.BillingConversationUsage(ctx, models.BillingConversationUsageParams{
		WorkspaceID: r.account.WorkspaceID, Since: period.Start, Until: period.End,
		MicrosPerUnit: r.prices.AIMicrosPerConversation,
	})
	if err != nil {
		return Usage{}, fmt.Errorf("meter conversations: %w", err)
	}

	return Usage{
		AIManaged:      conversations.AiManaged,
		AIOwn:          conversations.AiOwn,
		Human:          conversations.Human,
		AIManagedExtra: conversations.AiManagedExtra,
		AIOwnExtra:     conversations.AiOwnExtra,
	}, nil
}

/*
all counts what the workspace used in the period, straight from the
conversations, runs and sends that record it, with what came before it of
what is given once.
*/
func (r reading) all(ctx context.Context, period Period) (Usage, error) {
	q, workspaceID := r.q, r.account.WorkspaceID

	usage, err := r.conversations(ctx, period)
	if err != nil {
		return Usage{}, err
	}

	if usage.CreditMicrosBefore, err = creditMicrosBefore(ctx, q, r.account, period.Start); err != nil {
		return Usage{}, err
	}

	if usage.VideosLeft, err = r.freeVideosLeft(ctx, period.Start); err != nil {
		return Usage{}, err
	}

	credits, err := q.BillingCreditUsage(ctx, models.BillingCreditUsageParams{
		WorkspaceID: workspaceID, Since: period.Start, Until: period.End,
	})
	if err != nil {
		return Usage{}, fmt.Errorf("meter credits: %w", err)
	}

	videos, err := q.BillingVideoUsage(ctx, models.BillingVideoUsageParams{
		WorkspaceID: workspaceID, Since: period.Start, Until: period.End,
	})
	if err != nil {
		return Usage{}, fmt.Errorf("meter videos: %w", err)
	}

	emails, err := q.BillingEmailUsage(ctx, models.BillingEmailUsageParams{
		WorkspaceID: workspaceID, Since: &period.Start, Until: &period.End,
	})
	if err != nil {
		return Usage{}, fmt.Errorf("meter emails: %w", err)
	}

	calls, err := q.BillingVoiceCallUsage(ctx, models.BillingVoiceCallUsageParams{
		WorkspaceID: workspaceID, Since: period.Start, Until: period.End,
	})
	if err != nil {
		return Usage{}, fmt.Errorf("meter calls: %w", err)
	}

	usage.CreditRuns = credits.Runs
	usage.CreditCostMicros = credits.CostMicros
	usage.Videos = videos
	usage.Emails = emails
	usage.Calls, usage.CallCostMicros = calls.Calls, calls.CostMicros

	return usage, nil
}
