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
free conversations its price book gives each month, and the bill it
comes to on that price book in its currency.
*/
type Statement struct {
	Period    Period
	PriceBook string
	Usage     Usage
	Free      int64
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

	return Statement{
		Period:    period,
		PriceBook: account.PriceBook,
		Usage:     usage,
		Free:      prices.FreeConversations,
		Bill:      Rate(Currency(account.Currency), prices, usage),
	}, nil
}

/*
meter counts what the workspace used in the period, straight from the
conversations, runs and sends that record it.
*/
func meter(ctx context.Context, q *models.Queries, workspaceID ids.UUID, period Period) (Usage, error) {
	conversations, err := q.BillingConversationUsage(ctx, models.BillingConversationUsageParams{
		WorkspaceID: workspaceID, Since: period.Start, Until: period.End,
	})
	if err != nil {
		return Usage{}, fmt.Errorf("meter conversations: %w", err)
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

	presenters, err := q.BillingPresenterVideoUsage(ctx, models.BillingPresenterVideoUsageParams{
		WorkspaceID: workspaceID, Since: period.Start, Until: period.End,
	})
	if err != nil {
		return Usage{}, fmt.Errorf("meter presenter videos: %w", err)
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

	return Usage{
		AIManaged:        conversations.AiManaged,
		AIOwn:            conversations.AiOwn,
		Human:            conversations.Human,
		AIManagedExtra:   conversations.AiManagedExtra,
		AIOwnExtra:       conversations.AiOwnExtra,
		CreditRuns:       credits.Runs,
		CreditCostMicros: credits.CostMicros,
		VideoCostMicros:  videos.CostMicros,
		PresenterVideos:  presenters.Videos,
		PresenterMicros:  presenters.CostMicros,
		Emails:           emails,
		Calls:            calls.Calls,
		CallCostMicros:   calls.CostMicros,
	}, nil
}
