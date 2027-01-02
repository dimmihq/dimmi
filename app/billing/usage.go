package billing

import (
	"context"
	"fmt"
	"time"

	"github.com/dimmihq/dimmi/framework/ids"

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
the bill it comes to on that price book in its currency. FreeOnce means
the free conversations are given once, so FreeUsed counts from the
workspace's first; otherwise it counts the period's. FreeUsed goes past
Free when the workspace did.
*/
type Statement struct {
	Period    Period
	PriceBook string
	Usage     Usage
	Free      int64
	FreeOnce  bool
	FreeUsed  int64
	Bill      Bill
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
statement meters the account's usage in the period and rates it.
*/
func (b *Billing) statement(
	ctx context.Context, q *models.Queries, account models.BillingAccount, period Period,
) (Statement, error) {
	prices, err := b.prices(account)
	if err != nil {
		return Statement{}, err
	}

	usage, err := meter(ctx, q, account.WorkspaceID, period)
	if err != nil {
		return Statement{}, err
	}

	if prices.FreeOnce {
		if usage.FreeUsedBefore, err = b.freeUsedBefore(ctx, q, account, period.Start); err != nil {
			return Statement{}, err
		}

		if usage.CreditMicrosBefore, err = creditMicrosBefore(ctx, q, account, period.Start); err != nil {
			return Statement{}, err
		}
	}

	return Statement{
		Period:    period,
		PriceBook: account.PriceBook,
		Usage:     usage,
		Free:      prices.FreeConversations,
		FreeOnce:  prices.FreeOnce,
		FreeUsed:  usage.FreeUsedBefore + usage.Conversations(),
		Bill:      Rate(Currency(account.Currency), prices, usage),
	}, nil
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
		earlier, err := meterConversations(ctx, q, account.WorkspaceID, Period{Start: since, End: before})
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
meterConversations counts the workspace's billable conversations in the
period.
*/
func meterConversations(
	ctx context.Context, q *models.Queries, workspaceID ids.UUID, period Period,
) (Usage, error) {
	conversations, err := q.BillingConversationUsage(ctx, models.BillingConversationUsageParams{
		WorkspaceID: workspaceID, Since: period.Start, Until: period.End,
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
meter counts what the workspace used in the period, straight from the
conversations, runs and sends that record it.
*/
func meter(ctx context.Context, q *models.Queries, workspaceID ids.UUID, period Period) (Usage, error) {
	usage, err := meterConversations(ctx, q, workspaceID, period)
	if err != nil {
		return Usage{}, err
	}

	credits, err := q.BillingCreditUsage(ctx, models.BillingCreditUsageParams{
		WorkspaceID: workspaceID, Since: period.Start, Until: period.End,
	})
	if err != nil {
		return Usage{}, fmt.Errorf("meter credits: %w", err)
	}

	videos, err := meterVideos(ctx, q, workspaceID, period)
	if err != nil {
		return Usage{}, err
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
	usage.VideoCostMicros = videos.VideoCostMicros
	usage.PresenterVideos = videos.PresenterVideos
	usage.PresenterMicros = videos.PresenterMicros
	usage.Emails = emails
	usage.Calls = calls.Calls
	usage.CallCostMicros = calls.CostMicros

	return usage, nil
}

/*
meterVideos counts what the workspace's videos cost in the period, and how
many of them had a presenter.
*/
func meterVideos(ctx context.Context, q *models.Queries, workspaceID ids.UUID, period Period) (Usage, error) {
	videos, err := q.BillingVideoUsage(ctx, models.BillingVideoUsageParams{
		WorkspaceID: workspaceID, Since: period.Start, Until: period.End,
	})
	if err != nil {
		return Usage{}, fmt.Errorf("meter videos: %w", err)
	}

	presenters, err := q.BillingPresenterVideoUsage(ctx, models.BillingPresenterVideoUsageParams{
		WorkspaceID: workspaceID, Since: period.Start, Until: period.End,
	})
	if err != nil {
		return Usage{}, fmt.Errorf("meter presenter videos: %w", err)
	}

	return Usage{
		VideoCostMicros: videos.CostMicros,
		PresenterVideos: presenters.Videos,
		PresenterMicros: presenters.CostMicros,
	}, nil
}
