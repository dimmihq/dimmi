package billing

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/models"
)

/*
The monthly plan. A workspace starts free. Once its free start ended and
it has a card, the plan starts: the days left in that month are charged
at once, and from then on each month is charged on the 1st, for the month
ahead, on the invoice that closes the month before.
*/

/*
planDue reports whether the plan is to be charged for the month: it
started, and is not billed that far yet. A workspace suspended for an
unpaid invoice is not charged for months it can't use.
*/
func planDue(account models.BillingAccount, month Period) bool {
	return account.PlanStartedAt != nil && account.Status != "suspended" &&
		(account.PlanBilledUntil == nil || account.PlanBilledUntil.Before(month.End))
}

/*
planStarts reports whether the plan is to be charged for what is left of
the month that holds the time: it never started, or the month was closed
while the workspace was suspended. Before the month's close ran, the
charge is left to it.
*/
func planStarts(account models.BillingAccount, month Period) bool {
	if account.FreeEndedAt == nil || account.Status == "suspended" {
		return false
	}

	if account.PlanStartedAt == nil {
		return true
	}

	closed := account.FreeUsedUntil != nil && !account.FreeUsedUntil.Before(month.Start)

	return closed && planDue(account, month)
}

/*
planLine is the plan on an invoice, for the month or what is left of it.
*/
func planLine(month Period, amount int64) Line {
	description := "dimmi plan, " + month.Start.Format("January 2006")
	if month.Start.Day() > 1 {
		last := month.End.AddDate(0, 0, -1)
		description = fmt.Sprintf("dimmi plan, %d to %s", month.Start.Day(), last.Format("2 January 2006"))
	}

	return Line{Kind: LinePlan, Description: description, Quantity: 1, AmountMinor: amount}
}

/*
charge puts the line at the top of the bill.
*/
func (b *Bill) charge(line Line) {
	b.Lines = append([]Line{line}, b.Lines...)
	b.Total += line.AmountMinor
}

/*
hasPlan reports whether the plan is on the bill.
*/
func (b *Bill) hasPlan() bool {
	return len(b.Lines) > 0 && b.Lines[0].Kind == LinePlan
}

/*
prorated returns the part of the monthly fee for the days left in the
month, the day of the time included.
*/
func prorated(fee int64, at time.Time) int64 {
	month := MonthOf(at)
	days := month.End.AddDate(0, 0, -1).Day()
	left := days - at.UTC().Day() + 1

	return int64(math.Round(float64(fee) * float64(left) / float64(days)))
}

/*
startPlan starts the plan of a workspace whose free start ended and that
has a card, and queues its first charge. A workspace that is not there
yet, or whose plan already runs, is left as it is, so it is safe to call
at any time. Callers leave out a workspace that is never billed. What is
left of the month is free when it comes to less than the smallest amount
a card is charged.
*/
func (b *Billing) startPlan(ctx context.Context, workspaceID ids.UUID) error {
	var due *models.BillingInvoice

	err := b.inWorkspace(ctx, workspaceID, func(ctx context.Context, q *models.Queries) error {
		account, err := q.LockBillingAccount(ctx, workspaceID)
		if errors.Is(err, database.ErrNotFound) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("lock billing account: %w", err)
		}

		now := b.Clock.Now().UTC()
		month := MonthOf(now)

		if !planStarts(account, month) {
			return nil
		}

		cards, err := q.ListBillingPaymentMethods(ctx, workspaceID)
		if err != nil {
			return fmt.Errorf("list cards: %w", err)
		}

		if len(cards) == 0 {
			return nil
		}

		if due, err = b.issuePlanStart(ctx, q, account, now); err != nil {
			return err
		}

		return b.recordPlanCharge(ctx, q, account, month)
	})
	if err != nil || due == nil {
		return err
	}

	if err := b.Queue.Push(ctx, ChargeInvoiceArgs{WorkspaceID: workspaceID, InvoiceID: due.ID}); err != nil {
		return fmt.Errorf("queue plan charge: %w", err)
	}

	return nil
}

/*
issuePlanStart writes the invoice for the days left in the month, or
none when they come to too little to charge.
*/
func (b *Billing) issuePlanStart(
	ctx context.Context, q *models.Queries, account models.BillingAccount, now time.Time,
) (*models.BillingInvoice, error) {
	prices, err := b.prices(account)
	if err != nil {
		return nil, err
	}

	amount := prorated(prices.MonthlyFee, now)
	if amount < prices.CardCheck {
		return nil, nil
	}

	rest := MonthOf(now)
	rest.Start = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	statement := Statement{Period: rest, PriceBook: account.PriceBook, Bill: Bill{Currency: Currency(account.Currency)}}
	statement.Bill.charge(planLine(rest, amount))

	invoice, err := createInvoice(ctx, q, draft{
		account: account, statement: statement, kind: invoiceOfPlanStart, status: InvoiceOpen, total: amount,
	})
	if err != nil || invoice == nil {
		return nil, err
	}

	return invoice, writeLines(ctx, q, *invoice, statement.Bill.Lines)
}

/*
recordPlanCharge records that the plan is billed to the end of the month.
*/
func (b *Billing) recordPlanCharge(
	ctx context.Context, q *models.Queries, account models.BillingAccount, month Period,
) error {
	now := b.Clock.Now()

	if err := q.RecordBillingPlanCharge(ctx, models.RecordBillingPlanChargeParams{
		WorkspaceID: account.WorkspaceID, StartedAt: &now, BilledUntil: &month.End, Now: now,
	}); err != nil {
		return fmt.Errorf("record plan charge: %w", err)
	}

	return nil
}

/*
freeOver reports whether the statement's workspace is past its free
start: it went past the free conversations, or its days are over.
*/
func freeOver(statement Statement, now time.Time) bool {
	return statement.FreeEnded || statement.FreeUsed > statement.Free || !now.Before(statement.FreeEndsAt)
}

/*
endFree records when the workspace's free start ended: now, or the
moment its days were over.
*/
func (b *Billing) endFree(ctx context.Context, workspaceID ids.UUID, statement Statement) error {
	if statement.FreeEnded {
		return nil
	}

	now := b.Clock.Now()

	ended := now
	if statement.FreeEndsAt.Before(now) {
		ended = statement.FreeEndsAt
	}

	err := b.inWorkspace(ctx, workspaceID, func(ctx context.Context, q *models.Queries) error {
		if _, err := b.ensure(ctx, q, workspaceID); err != nil {
			return err
		}

		_, err := q.EndBillingFreeStart(ctx, models.EndBillingFreeStartParams{
			WorkspaceID: workspaceID, EndedAt: &ended, Now: now,
		})

		return err
	})
	if err != nil {
		return fmt.Errorf("end free start: %w", err)
	}

	return nil
}
