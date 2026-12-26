/*
|--------------------------------------------------------------------------
| Operator Routes
|--------------------------------------------------------------------------
|
| Operator, the team's own agent, over the API: its settings, each
| teammate's threads and questions, briefs on a conversation, the
| changes it proposes and what it remembers. Tokens need
| conversations:read to talk with Operator and conversations:write to
| apply or revert its changes; changing its settings needs ai:write and reading its usage ai:read.
| Routines put Operator on a clock: ai:read reads them, ai:write changes and runs them. The
| actions then check the member's own permissions, and every change
| Operator makes runs through the action a teammate would use.
|
*/

package routes

import (
	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/routing"

	"github.com/dimmihq/dimmi/app"
	v1 "github.com/dimmihq/dimmi/app/http/controllers/api/v1"
)

/*
operatorRoutes declares Operator's routes.
*/
func operatorRoutes(r *routing.Router, a *app.App) {
	r.Middleware("csrf", "session", "auth", "workspace", "access.policy", "api.throttle")
	r.Internal()
	acts := a.Actions.OperatorAgent
	c := &v1.OperatorController{Settings: acts.Settings, Threads: acts.Threads, Reports: acts.Reports, IDs: a.IDs}
	routing.Get(r, "/operator/settings", "operator.settings.show", c.ShowSettings).Ability("conversations:read")
	routing.Patch(r, "/operator/settings", "operator.settings.update", c.UpdateSettings).Ability("ai:write")
	routing.Get(r, "/operator/threads", "operator.threads.index", c.Index).Ability("conversations:read").Query(
		routing.QueryParam{
			Name: "filter[scope]", Values: []string{"workspace"},
			Description: "Only threads about the whole workspace.",
		},
		routing.QueryParam{
			Name: "filter[conversation]", Description: "Only threads about this conversation (conv_...).",
		},
		routing.QueryParam{
			Name: "filter[routine]", Description: "The shared threads of this routine's runs (ort_...).",
		},
	)
	routing.Post(r, "/operator/threads", "operator.threads.store", c.Store).Ability("conversations:read").
		Status(fhttp.StatusOK)
	routing.Get(r, "/operator/threads/{thread}", "operator.threads.show", c.Show).Ability("conversations:read")
	routing.Delete(r, "/operator/threads/{thread}", "operator.threads.destroy", c.Destroy).
		Ability("conversations:read").Status(fhttp.StatusNoContent)
	routing.Post(r, "/operator/threads/{thread}/messages", "operator.threads.messages.store", c.Ask).
		Ability("conversations:read").Status(fhttp.StatusOK)
	routing.Post(r, "/operator/threads/{thread}/messages/{message}/reports", "operator.threads.messages.reports.store",
		c.Report).Ability("conversations:read").Status(fhttp.StatusNoContent)
	routing.Post(r, "/conversations/{conversation}/operator/brief", "conversations.operator.brief.store", c.Brief).
		Ability("conversations:read").Status(fhttp.StatusOK)
	usage := &v1.OperatorUsageController{Usage: acts.Usage}
	routing.Get(r, "/operator/usage", "operator.usage.show", usage.Show).Ability("ai:read")
	operatorChangesetRoutes(r, a)
	operatorSlackRoutes(r, a)
	operatorRoutineRoutes(r, a)
	operatorAgentRoutes(r, a)
}

/*
operatorAgentRoutes declares the routes an agent a teammate connected
does Operator's work through: suggestions for the team to review, a
routine's state, a run that found nothing, and the skills. Suggesting
needs conversations:read, as talking with Operator does; a routine's
state reads with ai:read and changes with ai:write.
*/
func operatorAgentRoutes(r *routing.Router, a *app.App) {
	c := &v1.OperatorAgentController{Agents: a.Actions.OperatorAgent.Agents, IDs: a.IDs}
	routing.Post(r, "/operator/suggestions/article-edits", "operator.suggestions.article-edits.store",
		c.SuggestArticleEdit).Ability("conversations:read").Status(fhttp.StatusCreated)
	routing.Post(r, "/operator/suggestions/new-articles", "operator.suggestions.new-articles.store",
		c.SuggestNewArticle).Ability("conversations:read").Status(fhttp.StatusCreated)
	routing.Post(r, "/operator/suggestions/procedure-edits", "operator.suggestions.procedure-edits.store",
		c.SuggestProcedureEdit).Ability("conversations:read").Status(fhttp.StatusCreated)
	routing.Post(r, "/operator/suggestions/changes", "operator.suggestions.changes.store", c.SuggestChanges).
		Ability("conversations:read").Status(fhttp.StatusCreated)
	routing.Get(r, "/operator/suggestions/recent", "operator.suggestions.recent.index", c.Recent).
		Ability("conversations:read")
	routing.Get(r, "/operator/routines/{routine}/state", "operator.routines.state.show", c.State).Ability("ai:read")
	routing.Patch(r, "/operator/routines/{routine}/state", "operator.routines.state.update", c.SaveState).
		Ability("ai:write")
	routing.Post(r, "/operator/routines/{routine}/nothing-to-change", "operator.routines.nothing-to-change.store",
		c.NothingToChange).Ability("ai:write").Status(fhttp.StatusOK)
	routing.Get(r, "/operator/knowledge/search", "operator.knowledge.search.index", c.SearchKnowledge).
		Ability("conversations:read")
	routing.Get(r, "/operator/skills", "operator.skills.index", c.Skills).Ability("ai:read")
	routing.Get(r, "/operator/skills/{skill}", "operator.skills.show", c.Skill).Ability("ai:read")
}

/*
operatorSlackRoutes declares the routes of the Slack channel where
Operator answers anyone on the team, when Slack is set up. Reading it
needs conversations:read; picking or clearing it ai:write.
*/
func operatorSlackRoutes(r *routing.Router, a *app.App) {
	channels := a.Actions.OperatorAgent.SlackChannels
	if channels == nil {
		return
	}

	c := &v1.OperatorSlackChannelController{Channels: channels, IDs: a.IDs}
	routing.Get(r, "/operator/slack-channel", "operator.slack-channel.show", c.Show).Ability("conversations:read")
	routing.Patch(r, "/operator/slack-channel", "operator.slack-channel.update", c.Update).Ability("ai:write")
	routing.Delete(r, "/operator/slack-channel", "operator.slack-channel.destroy", c.Destroy).Ability("ai:write").
		Status(fhttp.StatusNoContent)
}

/*
operatorChangesetRoutes declares the changeset and memory routes.
*/
func operatorChangesetRoutes(r *routing.Router, a *app.App) {
	acts := a.Actions.OperatorAgent
	c := &v1.OperatorChangesetController{Changesets: acts.Changesets, Memories: acts.Memories, IDs: a.IDs}
	routing.Get(r, "/operator/changesets", "operator.changesets.index", c.Index).Ability("conversations:read").Query(
		routing.QueryParam{
			Name: "filter[conversation]", Description: "Only changes about this conversation (conv_...).",
		},
		routing.QueryParam{
			Name: "filter[routine]", Description: "Only changes this routine suggested (ort_...).",
		},
		routing.QueryParam{
			Name: "filter[status]", Description: "Only changes in this state.",
			Values: []string{"pending", "applied", "declined", "reverted", "failed"},
		},
	)
	routing.Post(r, "/operator/changesets/{changeset}/applications", "operator.changesets.applications.store",
		c.Apply).Ability("conversations:write").Status(fhttp.StatusOK)
	routing.Post(r, "/operator/changesets/{changeset}/declines", "operator.changesets.declines.store",
		c.Decline).Ability("conversations:read").Status(fhttp.StatusOK)
	routing.Post(r, "/operator/changesets/{changeset}/reversions", "operator.changesets.reversions.store",
		c.Revert).Ability("conversations:write").Status(fhttp.StatusOK)
	routing.Get(r, "/operator/memories", "operator.memories.index", c.ListMemories).Ability("conversations:read")
	routing.Delete(r, "/operator/memories/{memory}", "operator.memories.destroy", c.Forget).
		Ability("conversations:read").Status(fhttp.StatusNoContent)
}

/*
operatorRoutineRoutes declares the routine routes. Reading routines and
their runs needs ai:read; creating, changing, running and deleting them
needs ai:write, and the action checks ai_agent:manage.
*/
func operatorRoutineRoutes(r *routing.Router, a *app.App) {
	c := &v1.OperatorRoutineController{Routines: a.Actions.OperatorAgent.Routines, IDs: a.IDs}
	routing.Get(r, "/operator/routine-templates", "operator.routine-templates.index", c.Templates).Ability("ai:read")
	routing.Get(r, "/operator/routines", "operator.routines.index", c.Index).Ability("ai:read").Query(
		routing.QueryParam{
			Name: "filter[status]", Description: "Only routines in this state.",
			Values: []string{"active", "paused", "completed"},
		},
	)
	routing.Post(r, "/operator/routines", "operator.routines.store", c.Store).Ability("ai:write").
		Status(fhttp.StatusCreated)
	routing.Get(r, "/operator/routines/{routine}", "operator.routines.show", c.Show).Ability("ai:read")
	routing.Patch(r, "/operator/routines/{routine}", "operator.routines.update", c.Update).Ability("ai:write")
	routing.Delete(r, "/operator/routines/{routine}", "operator.routines.destroy", c.Destroy).Ability("ai:write").
		Status(fhttp.StatusNoContent)
	routing.Post(r, "/operator/routines/{routine}/runs", "operator.routines.runs.store", c.StoreRun).
		Ability("ai:write").Status(fhttp.StatusAccepted)
	routing.Get(r, "/operator/routines/{routine}/runs", "operator.routines.runs.index", c.Runs).Ability("ai:read")
	routing.Get(r, "/operator/routines/{routine}/runs/{run}", "operator.routines.runs.show", c.ShowRun).
		Ability("ai:read")
}
