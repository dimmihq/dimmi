/*
|--------------------------------------------------------------------------
| Operator Routine Resources
|--------------------------------------------------------------------------
|
| How routines read over the API: what a routine runs and when, what it
| may read and change, where it reports, how its last run went; each run with its outcome and thread; and
| the templates a routine starts from.
|
*/

package resources

import (
	"encoding/json"
	"time"

	"github.com/dimmihq/dimmi/app/actions/operatorchat"
	"github.com/dimmihq/dimmi/app/ai/operator"
	"github.com/dimmihq/dimmi/app/models"
)

/*
OperatorRoutineGitHubScope is the GitHub connection and repositories a
routine reads, whether it also runs when code merges into them, and the
ones whose merges GitHub would not let dimmi hear of.
*/
type OperatorRoutineGitHubScope struct {
	InstallationID        string   `json:"installation_id"`
	Repositories          []string `json:"repositories"`
	BaseBranch            *string  `json:"base_branch"`
	IgnoreLabels          []string `json:"ignore_labels"`
	RunOnMerge            bool     `json:"run_on_merge"`
	UnwatchedRepositories []string `json:"unwatched_repositories"`
}

/*
OperatorRoutineScope is what a routine is pointed at beyond its inboxes.
*/
type OperatorRoutineScope struct {
	HelpCenterIDs []string                    `json:"help_center_ids"`
	GitHub        *OperatorRoutineGitHubScope `json:"github"`
}

/*
OperatorRoutineDelivery is where a routine reports: teammates told in
the app, Slack destinations, and teammates emailed.
*/
type OperatorRoutineDelivery struct {
	InAppMemberIDs      []string `json:"in_app_member_ids"`
	SlackDestinationIDs []string `json:"slack_destination_ids"`
	EmailMemberIDs      []string `json:"email_member_ids"`
}

/*
OperatorRoutineCounts is how many of a routine's suggestions wait, were
applied, declined, undone or failed.
*/
type OperatorRoutineCounts struct {
	Pending  int64 `json:"pending"`
	Applied  int64 `json:"applied"`
	Declined int64 `json:"declined"`
	Reverted int64 `json:"reverted"`
	Failed   int64 `json:"failed"`
}

/*
countsOf shapes a routine's suggestion counts.
*/
func countsOf(m map[string]int64) OperatorRoutineCounts {
	return OperatorRoutineCounts{
		Pending: m["pending"], Applied: m["applied"], Declined: m["declined"], Reverted: m["reverted"],
		Failed: m["failed"],
	}
}

/*
OperatorRoutine is one routine. NextRuns are its next three runs;
Suggestions counts its suggestions by status. WebhookURL is the secret
address that runs it, null while that is off and for callers who may not
run it.
*/
type OperatorRoutine struct {
	ID                     string                  `json:"id"`
	Object                 string                  `json:"object"`
	Name                   string                  `json:"name"`
	Description            string                  `json:"description"`
	TemplateKey            *string                 `json:"template_key"`
	Prompt                 string                  `json:"prompt"`
	Cadence                string                  `json:"cadence"`
	CronExpression         *string                 `json:"cron_expression"`
	RunAt                  *time.Time              `json:"run_at"`
	Timezone               string                  `json:"timezone"`
	NextRunAt              *time.Time              `json:"next_run_at"`
	NextRuns               []time.Time             `json:"next_runs"`
	CreatedBy              *string                 `json:"created_by"`
	OwnerID                *string                 `json:"owner_id"`
	InboxIDs               []string                `json:"inbox_ids"`
	Scope                  OperatorRoutineScope    `json:"scope"`
	Suggestions            OperatorRoutineCounts   `json:"suggestions"`
	NotifyPolicy           string                  `json:"notify_policy"`
	Delivery               OperatorRoutineDelivery `json:"delivery"`
	RunOnWebhook           bool                    `json:"run_on_webhook"`
	WebhookURL             *string                 `json:"webhook_url"`
	State                  json.RawMessage         `json:"state"`
	Status                 string                  `json:"status"`
	PauseReason            *string                 `json:"pause_reason"`
	ConsecutiveFailures    int32                   `json:"consecutive_failures"`
	MaxConsecutiveFailures int32                   `json:"max_consecutive_failures"`
	LastRunAt              *time.Time              `json:"last_run_at"`
	LastSuccessAt          *time.Time              `json:"last_success_at"`
	LastOutcome            *string                 `json:"last_outcome"`
	CreatedAt              time.Time               `json:"created_at"`
	UpdatedAt              time.Time               `json:"updated_at"`
}

/*
NewOperatorRoutine shapes a routine with its next runs.
*/
func NewOperatorRoutine(v operatorchat.RoutineView) OperatorRoutine {
	r := v.Routine
	out := OperatorRoutine{
		ID: models.PublicID(models.PrefixOperatorRoutine, r.ID), Object: "operator_routine", Name: r.Name,
		Description: r.Description, TemplateKey: r.TemplateKey, Prompt: r.Prompt, Cadence: r.Cadence,
		CronExpression: r.CronExpr, RunAt: r.RunAt, Timezone: r.Timezone, NextRunAt: r.NextRunAt,
		NextRuns:  orTimes(v.NextRuns),
		CreatedBy: optionalID(models.PrefixMember, r.CreatedByMemberID),
		OwnerID:   optionalID(models.PrefixMember, r.OwnerMemberID),
		InboxIDs:  publicIDs(models.PrefixInbox, r.InboxIds), Scope: routineScope(r.Scope, v.Unwatched),
		Suggestions: countsOf(v.Suggestions), NotifyPolicy: r.NotifyPolicy,
		Delivery: routineDelivery(r.Delivery), RunOnWebhook: r.WebhookTokenHash != nil,
		WebhookURL: optionalText(v.WebhookURL),
		State:      r.State, Status: r.Status, PauseReason: r.PauseReason, ConsecutiveFailures: r.ConsecutiveFailures,
		MaxConsecutiveFailures: r.MaxConsecutiveFailures, LastRunAt: r.LastRunAt, LastSuccessAt: r.LastSuccessAt,
		LastOutcome: r.LastOutcome, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
	}
	if len(out.State) == 0 {
		out.State = json.RawMessage("{}")
	}
	return out
}

/*
NewOperatorRoutineViews shapes routines as a list shows them.
*/
func NewOperatorRoutineViews(rows []operatorchat.RoutineView) []OperatorRoutine {
	out := make([]OperatorRoutine, len(rows))
	for i, v := range rows {
		out[i] = NewOperatorRoutine(v)
	}
	return out
}

/*
routineScope shapes a routine's scope.
*/
func routineScope(raw json.RawMessage, unwatched []string) OperatorRoutineScope {
	s := operator.ScopeOf(raw)
	out := OperatorRoutineScope{HelpCenterIDs: publicIDs(models.PrefixHelpCenter, s.HelpCenterIDs)}
	if s.GitHub != nil {
		out.GitHub = &OperatorRoutineGitHubScope{
			InstallationID: models.PublicID(models.PrefixIntegrationInstallation, s.GitHub.InstallationID),
			Repositories:   orStrings(s.GitHub.Repositories), BaseBranch: optionalText(s.GitHub.BaseBranch),
			IgnoreLabels: orStrings(s.GitHub.IgnoreLabels), RunOnMerge: s.GitHub.RunOnMerge,
			UnwatchedRepositories: orStrings(unwatched),
		}
	}
	return out
}

/*
routineDelivery shapes where a routine reports, as stored.
*/
func routineDelivery(raw json.RawMessage) OperatorRoutineDelivery {
	d := operator.DeliveryOf(raw)
	return OperatorRoutineDelivery{
		InAppMemberIDs:      publicIDs(models.PrefixMember, d.InAppMemberIDs),
		EmailMemberIDs:      publicIDs(models.PrefixMember, d.EmailMemberIDs),
		SlackDestinationIDs: publicIDs(models.PrefixDestination, d.SlackDestinationIDs),
	}
}

/*
orStrings is a list, empty when there is none.
*/
func orStrings(list []string) []string {
	if list == nil {
		return []string{}
	}
	return list
}

/*
orTimes is a list of moments, empty when there is none.
*/
func orTimes(list []time.Time) []time.Time {
	if list == nil {
		return []time.Time{}
	}
	return list
}
