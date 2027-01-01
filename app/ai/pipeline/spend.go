/*
|--------------------------------------------------------------------------
| Spend
|--------------------------------------------------------------------------
|
| Every run's cost and tokens land on the month's tally in the same
| transaction as the run row, so the spend cap the gate reads is never
| behind the runs that spent it. Crossing 50, 80 and 100 percent of a
| cap is marked once each; reaching 100 percent caps the month.
|
| The cap is meant as a billing limit: what the workspace spends on
| dimmi in a month at dimmi's prices, the way a hosting provider's spend
| limit works. Until billing exists it is checked against what the AI
| provider charged for the runs, which is only a stand-in. When billing
| is built, measure the cap against the month's dimmi charges instead.
| AI provider cost stays internal and is never shown to a workspace.
|
| Rehearsing the agent is tallied apart: what simulations and their
| judging cost, and how many simulations ran. That tally has no limit
| and is no part of the cap, so testing an agent never stops it
| answering customers.
|
*/

package pipeline

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/models"
)

/*
spendDelta is what one write adds to the month: cost, tokens, and the
run, answered, unknown, handoff and silent counts.
*/
type spendDelta struct {
	cost, input, cached, output int64
	counts                      [5]int32
}

/*
recordSpend adds the run, its outcome and its sums to the month's
tally.
*/
func (r *Runner) recordSpend(ctx context.Context, tx *database.Tx, st *run, d *decision) error {
	rec := st.rec
	return r.addSpend(ctx, tx, st, spendDelta{
		cost: rec.costMicros, input: rec.tokens.input, cached: rec.tokens.cached, output: rec.tokens.output,
		counts: outcomeCounts(d.outcome),
	})
}

/*
addSpend writes one delta and checks the thresholds.
*/
func (r *Runner) addSpend(ctx context.Context, tx *database.Tx, st *run, delta spendDelta) error {
	e := st.env
	counts := delta.counts
	now := r.Clock.Now()
	if kind := st.args.Kind; kind == simulationKind || kind == judgeKind {
		return AddSimulationSpend(ctx, tx, SimulationSpend{WorkspaceID: e.Workspace.ID, At: now, Cost: delta.cost})
	}
	period, err := models.New(tx).AddSpend(ctx, models.AddSpendParams{
		WorkspaceID: e.Workspace.ID, PeriodStart: database.Date(monthStart(now)),
		CostMicros: delta.cost, InputTokens: delta.input, CachedInputTokens: delta.cached,
		OutputTokens: delta.output, RunsCount: counts[0], AnsweredCount: counts[1],
		UnknownCount: counts[2], HandoffCount: counts[3], SilentCount: counts[4], Now: now,
	})
	if err != nil {
		return fmt.Errorf("add spend: %w", err)
	}
	return checkThresholds(ctx, tx, spendLimit{now: now, capMicros: e.Agent.MonthlySpendCapMicros}, period)
}

/*
SimulationSpend is what rehearsing the agent adds to the month's tally
of simulations at a moment: what a run of it cost, and how many saved
simulations finished.
*/
type SimulationSpend struct {
	WorkspaceID ids.UUID
	At          time.Time
	Cost        int64
	Runs        int32
}

/*
AddSimulationSpend adds to the month's tally of simulations, in the
caller's transaction. It checks no cap: simulations are tracked, not
limited.
*/
func AddSimulationSpend(ctx context.Context, tx *database.Tx, s SimulationSpend) error {
	err := models.New(tx).AddSimulationSpend(ctx, models.AddSimulationSpendParams{
		WorkspaceID: s.WorkspaceID, PeriodStart: database.Date(monthStart(s.At)),
		CostMicros: s.Cost, RunsCount: s.Runs, Now: s.At,
	})
	if err != nil {
		return fmt.Errorf("add simulation spend: %w", err)
	}
	return nil
}

/*
TaskSpend is what a run a teammate asked for adds to the month at a
moment: its cost and tokens. It counts as no customer run, so the
agent's answer rates stay about customers.
*/
type TaskSpend struct {
	At                          time.Time
	Cost, Input, Cached, Output int64
}

/*
AddTaskSpend adds a teammate's run to the month's tally and checks the
agent's spend cap, in the caller's transaction.
*/
func AddTaskSpend(ctx context.Context, tx *database.Tx, agent models.AiAgent, s TaskSpend) error {
	period, err := models.New(tx).AddSpend(ctx, models.AddSpendParams{
		WorkspaceID: agent.WorkspaceID, PeriodStart: database.Date(monthStart(s.At)),
		CostMicros: s.Cost, InputTokens: s.Input, CachedInputTokens: s.Cached, OutputTokens: s.Output, Now: s.At,
	})
	if err != nil {
		return fmt.Errorf("add spend: %w", err)
	}
	return checkThresholds(ctx, tx, spendLimit{now: s.At, capMicros: agent.MonthlySpendCapMicros}, period)
}

/*
spendLimit is the cap a tally is checked against, and when.
*/
type spendLimit struct {
	now       time.Time
	capMicros *int64
}

/*
SpendCapped reports whether the agent's month already reached its cap.
It compares the cap with AI provider cost for now; billing replaces
that with what the workspace was charged on dimmi.
*/
func SpendCapped(ctx context.Context, q *models.Queries, now time.Time, agent models.AiAgent) (bool, error) {
	capMicros := agent.MonthlySpendCapMicros
	if capMicros == nil || *capMicros <= 0 {
		return false, nil
	}
	period, err := q.GetSpendPeriod(ctx, models.GetSpendPeriodParams{
		WorkspaceID: agent.WorkspaceID, PeriodStart: database.Date(monthStart(now)),
	})
	if errors.Is(err, database.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("read spend period: %w", err)
	}
	return period.CappedAt != nil || period.CostMicros >= *capMicros, nil
}

/*
AgentPaused reports whether the agent may not spend on customers now:
its month reached the spend cap, or the workspace used up its free
conversations and has no card.
*/
func AgentPaused(ctx context.Context, q *models.Queries, now time.Time, agent models.AiAgent) (bool, error) {
	paused, err := q.BillingAIPaused(ctx, agent.WorkspaceID)
	if err != nil {
		return false, fmt.Errorf("read billing pause: %w", err)
	}
	if paused {
		return true, nil
	}
	return SpendCapped(ctx, q, now, agent)
}

/*
outcomeCounts are the run, answered, unknown, handoff and silent
counts one run adds.
*/
func outcomeCounts(outcome string) [5]int32 {
	c := [5]int32{1}
	switch outcome {
	case outcomeAnswered:
		c[1] = 1
	case outcomeUnknown:
		c[2] = 1
	case outcomeHandoff, outcomeError:
		c[3] = 1
	case outcomeSilent:
		c[4] = 1
	}
	return c
}

/*
checkThresholds marks the 50 and 80 percent notices and caps the
period at a hundred, each once. No cap, or a cap of zero, means no
limit.
*/
func checkThresholds(ctx context.Context, tx *database.Tx, limit spendLimit, period models.AiSpendPeriod) error {
	capMicros, now := limit.capMicros, limit.now
	if capMicros == nil || *capMicros <= 0 {
		return nil
	}
	pct := period.CostMicros * 100 / *capMicros

	q := models.New(tx)
	workspaceID := period.WorkspaceID
	for _, threshold := range []int32{50, 80, 100} {
		if pct < int64(threshold) {
			continue
		}
		if err := q.MarkSpendThreshold(ctx, models.MarkSpendThresholdParams{
			WorkspaceID: workspaceID, PeriodStart: period.PeriodStart, Threshold: threshold,
		}); err != nil {
			return fmt.Errorf("mark spend threshold: %w", err)
		}
	}
	if pct < 100 || period.CappedAt != nil {
		return nil
	}
	if err := q.SetSpendCap(ctx, models.SetSpendCapParams{
		WorkspaceID: workspaceID, PeriodStart: period.PeriodStart, CappedAt: &now, Now: now,
	}); err != nil {
		return fmt.Errorf("cap spend period: %w", err)
	}
	return nil
}
