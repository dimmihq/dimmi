/*
|--------------------------------------------------------------------------
| Routine Records
|--------------------------------------------------------------------------
|
| How a routine is written: whole on create and update, and what each
| change did in the audit log.
|
*/

package operatorchat

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/dimmihq/dimmi/framework/database"

	"github.com/dimmihq/dimmi/app/actions/audit"
	"github.com/dimmihq/dimmi/app/auth/authz"
	"github.com/dimmihq/dimmi/app/models"
	"github.com/dimmihq/dimmi/app/support/assistants"
)

/*
routineEvent is what happened to a routine and what it changed.
*/
type routineEvent struct {
	name    string
	changes map[string]any
}

/*
record writes an audit entry about a routine.
*/
func (a *Routines) record(ctx context.Context, m authz.Membership, r models.OperatorRoutine, e routineEvent) error {
	event, changes := e.name, e.changes
	if a.Audit == nil {
		return nil
	}
	_, err := a.Audit.Handle(ctx, audit.Entry{
		WorkspaceID: m.Workspace.ID, Event: event, ActorID: m.Member.ID,
		Subject: audit.Subject{Type: "operator_routine", ID: r.ID, Label: r.Name}, Changes: changes,
	})
	return err
}

/*
changed lists the settings an update changed.
*/
func changed(before, after models.OperatorRoutine) map[string]any {
	out := map[string]any{}
	pairs := map[string][2]any{
		"name": {before.Name, after.Name}, "prompt": {before.Prompt, after.Prompt},
		"cadence": {before.Cadence, after.Cadence}, "status": {before.Status, after.Status},
		"cron_expression": {deref(before.CronExpr), deref(after.CronExpr)},
		"timezone":        {before.Timezone, after.Timezone},
		"permissions":     {strings.Join(before.Permissions, ","), strings.Join(after.Permissions, ",")},
		"tool_groups":     {strings.Join(before.ToolGroups, ","), strings.Join(after.ToolGroups, ",")},
		"notify_policy":   {before.NotifyPolicy, after.NotifyPolicy},
		"scope":           {string(before.Scope), string(after.Scope)},
		"run_on_webhook":  {before.WebhookTokenHash != nil, after.WebhookTokenHash != nil},
	}
	for key, p := range pairs {
		if p[0] != p[1] {
			out[key] = map[string]any{"from": p[0], "to": p[1]}
		}
	}
	return out
}

/*
createParams are the insert of a new routine.
*/
func createParams(r models.OperatorRoutine, now time.Time) models.CreateOperatorRoutineParams {
	return models.CreateOperatorRoutineParams{
		WorkspaceID: r.WorkspaceID, Name: r.Name, Description: r.Description, TemplateKey: r.TemplateKey,
		Prompt: r.Prompt, Cadence: r.Cadence, CronExpr: r.CronExpr, RunAt: r.RunAt, Timezone: r.Timezone,
		NextRunAt: r.NextRunAt, CreatedByMemberID: r.CreatedByMemberID, OwnerMemberID: r.OwnerMemberID,
		Permissions: r.Permissions, ToolGroups: r.ToolGroups, InboxIds: r.InboxIds, WritePolicies: r.WritePolicies,
		Scope: r.Scope, Model: r.Model, Effort: r.Effort, MaxModelCalls: r.MaxModelCalls,
		MaxToolCalls: r.MaxToolCalls, MonthlyBudgetMicros: r.MonthlyBudgetMicros, NotifyPolicy: r.NotifyPolicy,
		Delivery: r.Delivery, Status: r.Status, FromAssistant: r.FromAssistant, Now: now,
	}
}

/*
updateParams are the update of a routine.
*/
func updateParams(r models.OperatorRoutine, now time.Time) models.UpdateOperatorRoutineParams {
	return models.UpdateOperatorRoutineParams{
		WorkspaceID: r.WorkspaceID, ID: r.ID, Name: r.Name, Description: r.Description, Prompt: r.Prompt,
		Cadence: r.Cadence, CronExpr: r.CronExpr, RunAt: r.RunAt, Timezone: r.Timezone, NextRunAt: r.NextRunAt,
		OwnerMemberID: r.OwnerMemberID, Permissions: r.Permissions, ToolGroups: r.ToolGroups, InboxIds: r.InboxIds,
		WritePolicies: r.WritePolicies, Scope: r.Scope, Model: r.Model, Effort: r.Effort,
		MaxModelCalls: r.MaxModelCalls, MaxToolCalls: r.MaxToolCalls, MonthlyBudgetMicros: r.MonthlyBudgetMicros,
		NotifyPolicy: r.NotifyPolicy, Delivery: r.Delivery, Status: r.Status, PauseReason: r.PauseReason,
		ConsecutiveFailures: r.ConsecutiveFailures, State: r.State, FromAssistant: r.FromAssistant, Now: now,
	}
}

/*
edit is a routine before and after an input was laid over it.
*/
type edit struct {
	before, after models.OperatorRoutine
	in            RoutineInput
}

/*
save writes a changed routine with its webhook and the merges it hears
of, and records the change.
*/
func (a *Routines) save(ctx context.Context, tx *database.Tx, e edit) (models.OperatorRoutine, error) {
	q := models.New(tx)
	row, err := q.UpdateOperatorRoutine(ctx, updateParams(e.after, a.Clock.Now()))
	if err != nil {
		return row, fmt.Errorf("update routine: %w", err)
	}
	if row, err = a.setWebhook(ctx, q, row, e.in); err != nil {
		return row, err
	}
	event := "operator.routine_updated"
	switch {
	case e.before.Status != "paused" && row.Status == "paused":
		event = "operator.routine_paused"
	case e.before.Status != "active" && row.Status == "active":
		event = "operator.routine_resumed"
		if err := dropCalls(ctx, q, row); err != nil {
			return row, err
		}
	}
	if err := a.watch(ctx, tx, row, e.in); err != nil {
		return row, err
	}
	return row, a.record(ctx, e.in.Membership, row, routineEvent{name: event, changes: changed(e.before, row)})
}

/*
setOutside reports whether a routine counts as set up by an assistant
over MCP after a change, which keeps its runs from making videos. An
assistant that changes what it does or when makes it so, and a teammate
who saves its instructions in dimmi takes that back. Anything else, such
as pausing it, leaves it as it was.
*/
func setOutside(ctx context.Context, before, after models.OperatorRoutine, in RoutineInput) bool {
	if !assistants.Asked(ctx) {
		return before.FromAssistant && in.Prompt == nil
	}
	runAt := func(r models.OperatorRoutine) time.Time {
		if r.RunAt == nil {
			return time.Time{}
		}
		return *r.RunAt
	}
	cron := func(r models.OperatorRoutine) string {
		if r.CronExpr == nil {
			return ""
		}
		return *r.CronExpr
	}
	webhookOn := in.RunOnWebhook != nil && *in.RunOnWebhook && before.WebhookTokenHash == nil
	return before.FromAssistant || webhookOn || before.Prompt != after.Prompt || before.Cadence != after.Cadence ||
		cron(before) != cron(after) || !runAt(before).Equal(runAt(after)) ||
		!slices.Equal(before.ToolGroups, after.ToolGroups) || !slices.Equal(before.Permissions, after.Permissions)
}
