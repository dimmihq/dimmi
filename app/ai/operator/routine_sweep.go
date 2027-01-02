/*
|--------------------------------------------------------------------------
| Routines Coming Due
|--------------------------------------------------------------------------
|
| Every minute the routines whose time came are queued, a bounded number
| a round. Each is locked, checked again and moved on to its next run in
| the same transaction that queues the run, so a routine runs once per
| slot however many nodes sweep. A routine still running from before
| skips the slot instead of piling runs up; a run that stopped moving,
| a worker lost mid-run, is closed as stalled first. Missed slots are not
| caught up: the routine runs once and moves to its next slot from now.
|
| A merged pull request may have made the routine due too. That time is
| kept apart from the schedule, which it never moves. A merge while the
| routine is running waits for the run to end instead of being skipped,
| since the run may already have listed the pull requests it reads.
|
| So may a call to the routine's webhook, kept until a run takes it. The
| schedule and a merge go first; calls follow one run at a time.
|
*/

package operator

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/dimmihq/dimmi/framework/cadence"
	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/tenancy"

	"github.com/dimmihq/dimmi/app/models"
)

/*
The sweep's bounds: routines queued a round, and how long a run may go
without moving before it counts as stalled.
*/
const (
	dueBatch     = 100
	stalledAfter = 20 * time.Minute
)

/*
PushRun queues the job that runs a routine's run, in the transaction
that created the run.
*/
type PushRun func(ctx context.Context, tx *database.Tx, workspaceID, runID ids.UUID) error

/*
ScheduleOf reads a routine's cadence.
*/
func ScheduleOf(r models.OperatorRoutine) (*cadence.Schedule, error) {
	return cadence.Parse(cadence.Spec{Kind: r.Cadence, Expr: deref(r.CronExpr), RunAt: r.RunAt, Timezone: r.Timezone})
}

/*
QueueDueRoutines queues the runs of the routines whose time came.
*/
func (e *Engine) QueueDueRoutines(ctx context.Context, push PushRun) error {
	e.prepare()
	due, err := models.New(e.DB).OperatorRoutinesDue(ctx, models.OperatorRoutinesDueParams{
		At: e.Clock.Now(), Batch: dueBatch,
	})
	if err != nil {
		return fmt.Errorf("list due routines: %w", err)
	}
	var errs []error
	for _, d := range due {
		scoped := tenancy.With(ctx, d.WorkspaceID.String())
		err := e.DB.Transaction(scoped, func(ctx context.Context, tx *database.Tx) error {
			return e.queueDue(ctx, tx, runRef{workspace: d.WorkspaceID, run: d.ID}, push)
		})
		if err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

/*
slot is the moment a due routine is looked at: whether its schedule
came, whether a run of it is still going, and how to queue its next.
*/
type slot struct {
	at              time.Time
	scheduled, busy bool
	push            PushRun
}

/*
queueDue queues one due routine's run and moves it on; the reference
names the routine, not a run.
*/
func (e *Engine) queueDue(ctx context.Context, tx *database.Tx, due runRef, push PushRun) error {
	q := models.New(tx)
	now := slot{at: e.Clock.Now(), push: push}
	r, err := q.LockOperatorRoutine(ctx, models.LockOperatorRoutineParams{WorkspaceID: due.workspace, ID: due.run})
	if errors.Is(err, database.ErrNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("lock routine: %w", err)
	}
	now.scheduled = came(r.NextRunAt, now.at)
	merged, called := came(r.MergeRunAt, now.at), came(r.WebhookRunAt, now.at)
	if r.Status != "active" || (!now.scheduled && !merged && !called) {
		return nil
	}
	if now.busy, err = e.closeStalled(ctx, q, r, now.at); err != nil {
		return err
	}
	if merged {
		if err := e.queueMerged(ctx, tx, r, now); err != nil {
			return err
		}
	}
	if now.scheduled {
		if err := e.queueScheduled(ctx, tx, r, now); err != nil {
			return err
		}
	}
	if !called {
		return nil
	}
	return e.queueCalled(ctx, tx, r, now)
}

/*
queueScheduled queues the run a routine's schedule asked for and moves
the routine on to its next slot.
*/
func (e *Engine) queueScheduled(ctx context.Context, tx *database.Tx, r models.OperatorRoutine, now slot) error {
	q := models.New(tx)
	life := lifecycleOf(r)
	sched, err := ScheduleOf(r)
	if err != nil {
		life.status, life.pause, life.next = "paused", new("invalid_schedule"), nil
		return e.saveLifecycle(ctx, q, r, life)
	}
	life.next = nextAfter(sched, now.at)
	if err := e.saveLifecycle(ctx, q, r, life); err != nil {
		return err
	}
	if e.Watch != nil && runsOnMerge(r) {
		if err := e.Watch(ctx, tx, r.WorkspaceID, *ScopeOf(r.Scope).GitHub); err != nil {
			return fmt.Errorf("watch routine merges: %w", err)
		}
	}
	params := models.CreateOperatorRoutineRunParams{
		WorkspaceID: r.WorkspaceID, RoutineID: r.ID, Trigger: TriggerScheduled, ScheduledFor: r.NextRunAt,
		Status: "queued", Now: now.at,
	}
	if now.busy {
		params.Status, params.SkipReason, params.Outcome = "skipped", new("overlap_active_run"), new(RunSkipped)
		params.CompletedAt = &now.at
	}
	return e.queueRun(ctx, tx, now.push, params)
}

/*
queueRun records a run and queues its job, unless the run is recorded as
skipped.
*/
func (e *Engine) queueRun(ctx context.Context, tx *database.Tx, push PushRun,
	params models.CreateOperatorRoutineRunParams,
) error {
	run, err := models.New(tx).CreateOperatorRoutineRun(ctx, params)
	if err != nil {
		return fmt.Errorf("queue routine run: %w", err)
	}
	if run.Status == "skipped" {
		return nil
	}
	return push(ctx, tx, run.WorkspaceID, run.ID)
}

/*
came reports whether a time was set and has come.
*/
func came(at *time.Time, now time.Time) bool {
	return at != nil && !at.After(now)
}

/*
nextAfter is the routine's next run after now, none when it has none.
*/
func nextAfter(s *cadence.Schedule, now time.Time) *time.Time {
	next := s.Next(now)
	if next.IsZero() {
		return nil
	}
	return &next
}

/*
NextRun is when a routine first runs from now, none when it has no run
left.
*/
func NextRun(r models.OperatorRoutine, now time.Time) (*time.Time, error) {
	s, err := ScheduleOf(r)
	if err != nil {
		return nil, err
	}
	return nextAfter(s, now), nil
}

/*
closeStalled closes the routine's live run when it stopped moving, and
reports whether one is still going.
*/
func (e *Engine) closeStalled(ctx context.Context, q *models.Queries, r models.OperatorRoutine, now time.Time,
) (bool, error) {
	run, err := q.FindActiveOperatorRoutineRun(ctx, models.FindActiveOperatorRoutineRunParams{
		WorkspaceID: r.WorkspaceID, RoutineID: r.ID,
	})
	if errors.Is(err, database.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("find live routine run: %w", err)
	}
	if now.Sub(run.UpdatedAt) < stalledAfter {
		return true, nil
	}
	run.Status, run.Outcome, run.ErrorCode, run.CompletedAt = "failed", new(RunFailed), new("stalled"), &now
	run.ErrorMessage = new("The run stopped making progress.")
	return false, e.saveRun(ctx, q, run)
}
