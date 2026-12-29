/*
|--------------------------------------------------------------------------
| Routines That Run On A Webhook
|--------------------------------------------------------------------------
|
| A routine may have an address of its own, off until an admin turns it
| on, that another system calls to run it. The token in the address is
| the proof: it is found by its hash, so an unknown one, one turned off
| and one of a deleted routine all look alike.
|
| Each call is kept first, then answered, and gets a run of its own. A
| call while the routine is running waits its turn. What the caller sent
| is read by the run as an outsider's words: it is data about what
| happened, never an instruction.
|
*/

package operator

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/encryption"
	"github.com/dimmihq/dimmi/framework/fault"
	"github.com/dimmihq/dimmi/framework/hashing"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/log"
	"github.com/dimmihq/dimmi/framework/tenancy"

	"github.com/dimmihq/dimmi/app/auth"
	"github.com/dimmihq/dimmi/app/models"
	"github.com/dimmihq/dimmi/app/support/prompts"
)

/*
The bounds of running on a webhook: how many calls an hour a routine
takes, how long a call waits again while the routine is running, how
much of what was sent the run reads, how long a delivery key may be, and
how long a call a run took is kept, so one sent again is known.
*/
const (
	callsPerHour    = 30
	callBusyWait    = time.Minute
	callLength      = 16000
	deliveryKeySize = 255
	callsKept       = 7 * 24 * time.Hour
)

/*
ErrCallUnknown answers a call to an address that leads nowhere;
ErrCallPaused one to a routine that is not active; ErrCallsLimited one
past what a routine takes in an hour.
*/
var (
	ErrCallUnknown  = fault.New(fault.NotFound, "routine_webhook_unknown", "There is no such webhook.")
	ErrCallPaused   = fault.New(fault.Conflict, "routine_inactive", "This routine is paused.")
	ErrCallsLimited = fault.New(fault.RateLimited, "routine_webhook_limited",
		"This routine was called too often. Try again later.")
)

/*
RoutineCall is one call to a routine's webhook: the token of the address
called, the key its sender repeats when it tries again, empty when it
sends none, and what it sent.
*/
type RoutineCall struct {
	Token string
	Key   string
	Body  []byte
}

/*
RoutineCalled keeps a call to a routine's webhook and queues its run, at
once when the routine is free. Once the call is kept it is not lost: the
sweep queues what could not be queued here.
*/
func (e *Engine) RoutineCalled(ctx context.Context, c RoutineCall, push PushRun) error {
	e.prepare()
	found, err := models.New(e.DB).FindOperatorRoutineByWebhook(ctx, auth.Digest(c.Token))
	if errors.Is(err, database.ErrNotFound) {
		return ErrCallUnknown
	}
	if err != nil {
		return fmt.Errorf("find routine by webhook: %w", err)
	}
	ctx = tenancy.With(ctx, found.WorkspaceID.String())
	ref := runRef{workspace: found.WorkspaceID, run: found.ID}
	err = e.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		return e.keepCall(ctx, models.New(tx), ref, c)
	})
	if err != nil {
		return err
	}
	err = e.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		return e.queueDue(ctx, tx, ref, push)
	})
	if err != nil {
		log.From(ctx).WarnContext(ctx, "routine call left to the sweep", log.Err(err))
	}
	return nil
}

/*
keepCall stores a call and makes its routine due. The routine is held
meanwhile, so the hourly limit counts every call, and its token is
checked again, since it may have been turned off a moment ago.
*/
func (e *Engine) keepCall(ctx context.Context, q *models.Queries, ref runRef, c RoutineCall) error {
	r, err := q.HoldOperatorRoutine(ctx, models.HoldOperatorRoutineParams{WorkspaceID: ref.workspace, ID: ref.run})
	if errors.Is(err, database.ErrNotFound) {
		return ErrCallUnknown
	}
	if err != nil {
		return fmt.Errorf("hold routine: %w", err)
	}
	if !hashing.Equal(r.WebhookTokenHash, auth.Digest(c.Token)) {
		return ErrCallUnknown
	}
	if r.Status != "active" {
		return ErrCallPaused
	}
	now := e.Clock.Now()
	kept, err := q.CreateOperatorRoutineCall(ctx, models.CreateOperatorRoutineCallParams{
		WorkspaceID: r.WorkspaceID, RoutineID: r.ID, DeliveryKey: nilable(truncate(storable(c.Key), deliveryKeySize)),
		Payload: callBody(c.Body), Now: now,
	})
	if err != nil {
		return fmt.Errorf("keep routine call: %w", err)
	}
	if kept == 0 {
		return nil
	}
	count, err := q.CountOperatorRoutineCalls(ctx, models.CountOperatorRoutineCallsParams{
		WorkspaceID: r.WorkspaceID, RoutineID: r.ID, Since: now.Add(-time.Hour),
	})
	if err != nil {
		return fmt.Errorf("count routine calls: %w", err)
	}
	if count > callsPerHour {
		return ErrCallsLimited
	}
	return setCallRun(ctx, q, r, &now)
}

/*
callBody is what was sent as the run reads it, cut when it is long.
*/
func callBody(body []byte) string {
	text := strings.TrimSpace(storable(string(body)))
	if short := truncate(text, callLength); short != text {
		return short + "\n… (cut short)"
	}
	return text
}

/*
storable is text the database takes: valid UTF-8 without null bytes.
*/
func storable(text string) string {
	return strings.ReplaceAll(strings.ToValidUTF8(text, "\uFFFD"), "\x00", "")
}

/*
queueCalled queues a run for the oldest call still waiting, unless the
routine has a run going or one just queued, which the call waits for.
*/
func (e *Engine) queueCalled(ctx context.Context, tx *database.Tx, r models.OperatorRoutine, now slot) error {
	q := models.New(tx)
	call, err := q.NextOperatorRoutineCall(ctx, models.NextOperatorRoutineCallParams{
		WorkspaceID: r.WorkspaceID, RoutineID: r.ID,
	})
	if errors.Is(err, database.ErrNotFound) {
		return setCallRun(ctx, q, r, nil)
	}
	if err != nil {
		return fmt.Errorf("find waiting routine call: %w", err)
	}
	/* More calls may wait behind this one, so the sweep looks again either way. */
	if err := setCallRun(ctx, q, r, new(now.at.Add(callBusyWait))); err != nil {
		return err
	}
	switch _, err := q.FindActiveOperatorRoutineRun(ctx, models.FindActiveOperatorRoutineRunParams{
		WorkspaceID: r.WorkspaceID, RoutineID: r.ID,
	}); {
	case err == nil:
		return nil
	case !errors.Is(err, database.ErrNotFound):
		return fmt.Errorf("find live routine run: %w", err)
	}
	run, err := q.CreateOperatorRoutineRun(ctx, models.CreateOperatorRoutineRunParams{
		WorkspaceID: r.WorkspaceID, RoutineID: r.ID, Trigger: TriggerScheduled, Status: "queued", OnWebhook: true,
		Now: now.at,
	})
	if err != nil {
		return fmt.Errorf("queue routine run: %w", err)
	}
	if err := q.TakeOperatorRoutineCall(ctx, models.TakeOperatorRoutineCallParams{
		WorkspaceID: r.WorkspaceID, ID: call.ID, RunID: run.ID,
	}); err != nil {
		return fmt.Errorf("take routine call: %w", err)
	}
	return now.push(ctx, tx, run.WorkspaceID, run.ID)
}

/*
setCallRun sets when the routine looks for its next call, or clears it.
*/
func setCallRun(ctx context.Context, q *models.Queries, r models.OperatorRoutine, at *time.Time) error {
	err := q.SetOperatorRoutineWebhookRun(ctx, models.SetOperatorRoutineWebhookRunParams{
		WorkspaceID: r.WorkspaceID, ID: r.ID, WebhookRunAt: at,
	})
	if err != nil {
		return fmt.Errorf("set routine webhook run: %w", err)
	}
	return nil
}

/*
withCall adds what the webhook sent to the question of the run it
started, as an outsider's words, and marks the session as having read
some.
*/
func (e *Engine) withCall(ctx context.Context, q *models.Queries, s *session, question string) (string, error) {
	run := s.routine.run
	if !run.OnWebhook {
		return question, nil
	}
	call, err := q.FindOperatorRoutineRunCall(ctx, models.FindOperatorRoutineRunCallParams{
		WorkspaceID: run.WorkspaceID, RunID: run.ID,
	})
	if err != nil {
		return "", fmt.Errorf("find routine run call: %w", err)
	}
	if call.Payload == "" {
		return question, nil
	}
	s.tainted = true
	s.evidence.saw(call.Payload)
	sent := prompts.Task(taskRoutineCall, prompts.Vars{"payload": untrusted(fenced(call.Payload))})
	return question + "\n\n" + sent, nil
}

/*
fenced writes text as a code block, so the thread shows it as it came
and never loads a picture or a link in it.
*/
func fenced(text string) string {
	fence := "```"
	for strings.Contains(text, fence) {
		fence += "`"
	}
	return "\n\n" + fence + "\n" + text + "\n" + fence + "\n\n"
}

/*
forgetCalls deletes the workspace's old calls that a run took.
*/
func forgetCalls(ctx context.Context, tx *database.Tx, workspace ids.UUID, now time.Time) error {
	_, err := models.New(tx).DeleteOldOperatorRoutineCalls(ctx, models.DeleteOldOperatorRoutineCallsParams{
		WorkspaceID: workspace, Before: now.Add(-callsKept),
	})
	if err != nil {
		return fmt.Errorf("forget routine calls: %w", err)
	}
	return nil
}

/*
WebhookSlot is where a routine's webhook token is sealed: its
workspace's keys, bound to the routine's row.
*/
func WebhookSlot(r models.OperatorRoutine) encryption.Slot {
	return encryption.Slot{
		Scope: encryption.Scope{Kind: "workspace", ID: r.WorkspaceID.String()},
		AAD:   []byte("operator_routines.webhook_token_encrypted:" + r.ID.String()),
	}
}
