package billing

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/queue"

	"github.com/dimmihq/dimmi/app/exceptions"
	appmail "github.com/dimmihq/dimmi/app/mail"
	"github.com/dimmihq/dimmi/app/models"
)

/*
CardRequired reports whether the workspace's dashboard waits for a card.
A workspace that never opened billing does not.
*/
func (b *Billing) CardRequired(ctx context.Context, workspaceID ids.UUID) (bool, error) {
	if b.free(workspaceID) {
		return false, nil
	}

	var required bool

	err := b.inWorkspace(ctx, workspaceID, func(ctx context.Context, q *models.Queries) error {
		account, err := q.GetBillingAccount(ctx, workspaceID)
		if errors.Is(err, database.ErrNotFound) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("find billing account: %w", err)
		}

		required = account.CardRequiredAt != nil

		return nil
	})

	return required, err
}

/*
HasCard reports whether the workspace has a card on file.
*/
func (b *Billing) HasCard(ctx context.Context, workspaceID ids.UUID) (bool, error) {
	var cards int

	err := b.inWorkspace(ctx, workspaceID, func(ctx context.Context, q *models.Queries) error {
		saved, err := q.ListBillingPaymentMethods(ctx, workspaceID)
		cards = len(saved)

		return err
	})
	if err != nil {
		return false, fmt.Errorf("list cards: %w", err)
	}

	return cards > 0, nil
}

/*
RequireCard returns nil when the workspace has a card. Without one it
closes the dashboard until a card is added, tells the owners and
admins, and returns [exceptions.ErrCardRequired].
*/
func (b *Billing) RequireCard(ctx context.Context, workspaceID ids.UUID) error {
	if b.free(workspaceID) {
		return nil
	}

	has, err := b.HasCard(ctx, workspaceID)
	if err != nil || has {
		return err
	}

	if err := b.closeDashboard(ctx, workspaceID); err != nil {
		return err
	}

	return exceptions.ErrCardRequired
}

/*
freeNotices are the shares of its free conversations, in percent, a
workspace without a card hears it has used, the largest first.
*/
func freeNotices() []int32 {
	return []int32{100, 80, 50}
}

/*
GateCards looks at every workspace. One without a card whose free start
ended has its dashboard closed and its AI agent paused, and one that
owes money for anything else has its dashboard closed; one on its way
there hears how much of its free conversations it used. One with a card
has its plan started once its free start ended. It returns how many
dashboards it closed.
*/
func (b *Billing) GateCards(ctx context.Context) (int, error) {
	var workspaces []ids.UUID

	err := b.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		var err error
		workspaces, err = models.New(tx).ListWorkspacesToInvoice(ctx)

		return err
	})
	if err != nil {
		return 0, fmt.Errorf("list workspaces to gate: %w", err)
	}

	closed := 0

	for _, workspaceID := range workspaces {
		shut, err := b.gateCard(ctx, workspaceID)
		if err != nil {
			return closed, fmt.Errorf("gate %s: %w", workspaceID, err)
		}

		if shut {
			closed++
		}
	}

	return closed, nil
}

/*
gateCard closes the dashboard of a workspace without a card that needs
one, or tells one that does not yet how much of the free conversations
it used, and reports whether it closed the dashboard. The AI agent stops
only when the free start ended: a card asked for before a broadcast
leaves it answering. A workspace with a card starts its plan instead.
*/
func (b *Billing) gateCard(ctx context.Context, workspaceID ids.UUID) (bool, error) {
	if b.free(workspaceID) {
		return false, b.liftCardGate(ctx, workspaceID)
	}

	month, err := b.ungated(ctx, workspaceID)
	if err != nil || month == nil {
		return false, err
	}

	statement := month.statement
	over := freeOver(statement, b.Clock.Now())
	paused := false

	if over {
		if err := b.endFree(ctx, workspaceID, statement); err != nil {
			return false, err
		}
	}

	if month.carded {
		return false, b.startPlan(ctx, workspaceID)
	}

	if over {
		if paused, err = b.pauseAI(ctx, workspaceID); err != nil {
			return false, err
		}
	}

	if month.asked {
		if !paused {
			return false, nil
		}

		// They heard about the dashboard before; the agent stopping is news.
		return false, b.sendCardRequired(ctx, workspaceID)
	}

	if over || statement.Bill.Total > 0 {
		return true, b.closeDashboard(ctx, workspaceID)
	}

	return false, b.noticeFree(ctx, workspaceID, statement)
}

/*
gatedMonth is the month so far of a workspace, whether it has a card,
and whether it was already asked for one.
*/
type gatedMonth struct {
	statement Statement
	carded    bool
	asked     bool
}

/*
ungated returns the month so far of a workspace there is something left
to do for, or nil for one whose plan is billed or that waits for a card
with its dashboard closed and its agent paused. A workspace that never
opened billing is rated on the price book new workspaces start on.
*/
func (b *Billing) ungated(ctx context.Context, workspaceID ids.UUID) (*gatedMonth, error) {
	var out *gatedMonth

	err := b.inWorkspace(ctx, workspaceID, func(ctx context.Context, q *models.Queries) error {
		account, err := q.GetBillingAccount(ctx, workspaceID)
		switch {
		case errors.Is(err, database.ErrNotFound):
			account = models.BillingAccount{WorkspaceID: workspaceID, PriceBook: b.PriceBook, Currency: string(USD)}
		case err != nil:
			return fmt.Errorf("find billing account: %w", err)
		case account.CardRequiredAt != nil && account.AiPausedAt != nil:
			return nil
		}

		period := MonthOf(b.Clock.Now())
		if account.FreeEndedAt != nil && account.PlanStartedAt != nil && !planStarts(account, period) {
			return nil
		}

		cards, err := q.ListBillingPaymentMethods(ctx, workspaceID)
		if err != nil {
			return err
		}

		period.End = b.Clock.Now()

		statement, err := b.statement(ctx, q, account, period)
		if err != nil {
			return err
		}

		out = &gatedMonth{statement: statement, carded: len(cards) > 0, asked: account.CardRequiredAt != nil}

		return nil
	})

	return out, err
}

/*
noticeFree tells the workspace's owners and admins that it used half,
most or all of its free conversations, each once, and only the largest
when it went past several at once.
*/
func (b *Billing) noticeFree(ctx context.Context, workspaceID ids.UUID, statement Statement) error {
	used, free := statement.FreeUsed, statement.Free
	if free <= 0 {
		return nil
	}

	var percent int32

	for _, share := range freeNotices() {
		if used*100 >= int64(share)*free {
			percent = share

			break
		}
	}

	if percent == 0 {
		return nil
	}

	notice := models.RecordBillingFreeNoticeParams{Percent: percent, Now: b.Clock.Now(), WorkspaceID: workspaceID}

	var noted int64

	err := b.inWorkspace(ctx, workspaceID, func(ctx context.Context, q *models.Queries) error {
		if _, err := b.ensure(ctx, q, workspaceID); err != nil {
			return err
		}

		var err error
		noted, err = q.RecordBillingFreeNotice(ctx, notice)

		return err
	})
	if err != nil {
		return fmt.Errorf("record free notice: %w", err)
	}

	if noted == 0 {
		return nil
	}

	return b.sendFreeUsed(ctx, workspaceID, statement)
}

/*
pauseAI stops the workspace's AI agent until it adds a card, and
reports whether it was still running.
*/
func (b *Billing) pauseAI(ctx context.Context, workspaceID ids.UUID) (bool, error) {
	var paused int64

	err := b.inWorkspace(ctx, workspaceID, func(ctx context.Context, q *models.Queries) error {
		if _, err := b.ensure(ctx, q, workspaceID); err != nil {
			return err
		}

		var err error
		paused, err = q.PauseBillingAI(ctx, models.PauseBillingAIParams{
			Now: new(b.Clock.Now()), WorkspaceID: workspaceID,
		})

		return err
	})
	if err != nil {
		return false, fmt.Errorf("pause ai: %w", err)
	}

	return paused > 0, nil
}

/*
closeDashboard records that the workspace must add a card, and tells
the owners and admins the first time it does.
*/
func (b *Billing) closeDashboard(ctx context.Context, workspaceID ids.UUID) error {
	var closed int64

	err := b.inWorkspace(ctx, workspaceID, func(ctx context.Context, q *models.Queries) error {
		if _, err := b.ensure(ctx, q, workspaceID); err != nil {
			return err
		}

		var err error
		closed, err = q.RequireBillingCard(ctx, models.RequireBillingCardParams{
			Now: new(b.Clock.Now()), WorkspaceID: workspaceID,
		})

		return err
	})
	if err != nil {
		return fmt.Errorf("require card: %w", err)
	}

	if closed == 0 {
		return nil
	}

	return b.sendCardRequired(ctx, workspaceID)
}

/*
sendCardRequired tells the workspace's owners and admins that its
dashboard waits for a card.
*/
func (b *Billing) sendCardRequired(ctx context.Context, workspaceID ids.UUID) error {
	if b.Mail == nil {
		return nil
	}

	readers, workspace, err := b.admins(ctx, workspaceID)
	if err != nil {
		return err
	}

	var paused bool

	if err := b.inWorkspace(ctx, workspaceID, func(ctx context.Context, q *models.Queries) error {
		paused, err = q.BillingAIPaused(ctx, workspaceID)

		return err
	}); err != nil {
		return fmt.Errorf("read ai pause: %w", err)
	}

	for _, r := range readers {
		if err := r.pending.Queue(ctx, appmail.BillingCardRequiredMail{
			Name: r.name, Workspace: workspace.Name, AIPaused: paused, BillingURL: b.billingURL(workspace),
		}); err != nil {
			return fmt.Errorf("queue card required mail: %w", err)
		}
	}

	return nil
}

/*
sendFreeUsed tells the workspace's owners and admins how many of its
free conversations it used, and why a card is needed.
*/
func (b *Billing) sendFreeUsed(ctx context.Context, workspaceID ids.UUID, statement Statement) error {
	if b.Mail == nil {
		return nil
	}

	readers, workspace, err := b.admins(ctx, workspaceID)
	if err != nil {
		return err
	}

	book, err := LoadPriceBook(statement.PriceBook)
	if err != nil {
		return err
	}

	prices, err := book.In(statement.Bill.Currency)
	if err != nil {
		return err
	}

	for _, r := range readers {
		if err := r.pending.Queue(ctx, appmail.BillingFreeUsedMail{
			Name: r.name, Workspace: workspace.Name, Used: min(statement.FreeUsed, statement.Free),
			Free: statement.Free, Ends: statement.FreeEndsAt.Format("2 January 2006"),
			Fee:      money(statement.Bill.Currency, prices, float64(prices.MonthlyFee)),
			Included: prices.IncludedConversations, BillingURL: b.billingURL(workspace),
		}); err != nil {
			return fmt.Errorf("queue free conversations mail: %w", err)
		}
	}

	return nil
}

/*
GateCardsArgs closes the dashboard of each workspace that needs a card
and has none, and starts the plan of each that has one.
*/
type GateCardsArgs struct{}

/*
Kind names the job.
*/
func (GateCardsArgs) Kind() string { return "gate_billing_cards" }

/*
Options run one sweep at a time; the next one picks up what a failed one
missed.
*/
func (GateCardsArgs) Options() queue.Options {
	return queue.Options{MaxAttempts: 1, Unique: queue.UniqueOpts{ByPeriod: time.Minute}}
}

/*
GateCards is the job that sweeps for workspaces that need a card, or whose plan
starts.
*/
type GateCards struct {
	Billing *Billing
}

/*
Handle sweeps every workspace.
*/
func (w *GateCards) Handle(ctx context.Context, _ *queue.Job[GateCardsArgs]) error {
	_, err := w.Billing.GateCards(ctx)

	return err
}
