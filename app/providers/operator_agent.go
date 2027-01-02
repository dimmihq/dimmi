/*
|--------------------------------------------------------------------------
| Operator Agent
|--------------------------------------------------------------------------
|
| Operator's wiring, after the agent: it answers with the agent's model
| and spends from the agent's budget, reads and changes the workspace
| through the inbox, help center and procedure actions, and, when a
| workspace asks for it, looks at every conversation a customer starts a
| little after it arrives, and runs the routines admins put it on.
|
*/

package providers

import (
	"context"
	"errors"
	"time"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/events"
	"github.com/dimmihq/dimmi/framework/queue"
	"github.com/dimmihq/dimmi/framework/tenancy"

	"github.com/dimmihq/dimmi/app"
	"github.com/dimmihq/dimmi/app/actions/helpcenters"
	"github.com/dimmihq/dimmi/app/actions/notifications"
	"github.com/dimmihq/dimmi/app/actions/operatorchat"
	"github.com/dimmihq/dimmi/app/actions/operatorroutines"
	aijobs "github.com/dimmihq/dimmi/app/ai/jobs"
	"github.com/dimmihq/dimmi/app/ai/operator"
	appevents "github.com/dimmihq/dimmi/app/events"
	"github.com/dimmihq/dimmi/app/integrations/trackers"
	appmail "github.com/dimmihq/dimmi/app/mail"
	"github.com/dimmihq/dimmi/app/models"
)

/*
triageDelay is how long after a conversation arrives Operator triages
it, so the customer's first messages are there to read.
*/
const triageDelay = 30 * time.Second

/*
bootOperatorAgent wires Operator's engine, actions, listener and job.
*/
func bootOperatorAgent(a *app.App) error {
	if err := bootProducts(a); err != nil {
		return err
	}
	engine := newOperatorEngine(a)
	a.Actions.OperatorAgent = &app.OperatorAgentActions{
		Engine:   engine,
		Settings: &operatorchat.Settings{DB: a.DB, Clock: a.Clock},
		Threads:  &operatorchat.Threads{DB: a.DB, Clock: a.Clock, Operator: engine, Limiter: a.Limiter},
		Reports: &operatorchat.Reports{
			DB: a.DB, Clock: a.Clock, Mail: a.Mail, Limiter: a.Limiter, Edition: a.Config.App.Edition,
			To: a.Config.AI.ReportsTo,
		},
		Changesets: &operatorchat.Changesets{DB: a.DB, Operator: engine},
		Memories:   &operatorchat.Memories{DB: a.DB},
		Usage:      &operatorchat.Usage{DB: a.DB, Clock: a.Clock},
		Agents:     &operatorchat.Agents{Operator: engine},
		Routines: &operatorchat.Routines{
			DB: a.DB, Clock: a.Clock, Audit: a.Actions.RecordAuditLog, Push: aijobs.PushRoutineRun(a.Queue),
			Watch: engine.Watch, Keys: a.Keys, AppURL: a.Application.Config.App.URL,
		},
	}
	appmail.RegisterOperatorReports(a.Mail)
	events.Listen(a.Events, events.AfterCommit, func(ctx context.Context, e appevents.ConversationCreated) error {
		return enqueueTriage(ctx, a, e)
	})
	return errors.Join(
		bootRoutineMerges(a, engine),
		queue.Register(a.Queue, &aijobs.TriageWithOperator{Operator: engine}),
		queue.Register(a.Queue, &aijobs.QueueOperatorRoutines{Operator: engine, Queue: a.Queue}),
		queue.Register(a.Queue, &aijobs.RunOperatorRoutine{Operator: engine}),
		queue.Register(a.Queue, &aijobs.ExpireOperatorSuggestions{Operator: engine}),
		queue.Register(a.Queue, &aijobs.MakeArticleVideo{Operator: engine}),
		queue.Register(a.Queue, &aijobs.DrawVideoPresenter{Operator: engine}),
	)
}

/*
bootRoutineMerges has the routines that run on a merge hear of each pull
request GitHub says was merged, and their repositories asked to say so.
*/
func bootRoutineMerges(a *app.App, engine *operator.Engine) error {
	issues := a.Actions.TicketIssues
	if issues == nil {
		return nil
	}
	issues.Merged = func(ctx context.Context, row models.IntegrationInstallation, e trackers.Event) error {
		return engine.PullMerged(ctx, operator.Merged{
			WorkspaceID: row.WorkspaceID, InstallationID: row.ID, Repository: e.Repository, Branch: e.Merge.Branch,
			IsDefault: e.Merge.IsDefault, Labels: e.Merge.Labels,
		})
	}
	return queue.Register(a.Queue, &aijobs.WatchRoutineMerges{Watcher: issues})
}

/*
newOperatorEngine builds the engine over the agent's model, prices and
the workspace actions its tools call.
*/
func newOperatorEngine(a *app.App) *operator.Engine {
	inbox := a.Actions.Inbox
	return &operator.Engine{
		DB: a.DB, IDs: a.IDs, Clock: a.Clock, LLM: a.LLM, Prices: a.AI.Prices, Publisher: a.Broadcast,
		Timeouts: a.Config.AI.Timeouts, StorePayloads: a.Config.AI.TracesStorePayloads, Catalog: newOperatorCatalog(a),
		AppURL: a.Application.Config.App.URL, Telemetry: a.Telemetry, Watch: aijobs.PushRoutineWatch(a.Queue),
		Addresses: helpcenters.Addresses{
			BaseDomain: a.Config.HelpCenters.BaseDomain, AppURL: a.Application.Config.App.URL,
		},
		Services: operator.Services{
			Knowledge: a.Knowledge, Show: inbox.ShowConversation, Search: inbox.Search, List: inbox.ListConversations,
			Context:  inbox.ShowContext,
			Messages: inbox.ListMessages, Runs: a.Actions.AI.ListRuns, Change: inbox.ApplyChanges,
			Note: inbox.AddNote, Delete: inbox.DeleteMessage, Contacts: inbox.UpdateContact,
			Articles: a.Actions.Articles, Procedures: a.Actions.Procedures, Audit: a.Actions.RecordAuditLog,
			Workflows: a.Actions.Workflows, Series: a.Actions.Series, WorkflowSims: a.Actions.WorkflowSims,
			Actions: a.AI.Actions, Memory: a.Vectors,
			GitHub:    &operator.GitHubAPI{HTTP: a.HTTP, Tokens: a.Actions.Integrations.Tokens},
			Decisions: a.Decisions, Products: operatorProducts(a), Videos: operatorVideos(a),
		},
	}
}

/*
enqueueTriage queues Operator's look at a conversation a customer
started, when the workspace asked for it.
*/
func enqueueTriage(ctx context.Context, a *app.App, e appevents.ConversationCreated) error {
	if e.InitiatedBy != "contact" || !a.Config.AI.Enabled {
		return nil
	}
	var wanted bool
	scoped := tenancy.With(ctx, e.WorkspaceID.String())
	err := a.DB.Transaction(scoped, func(ctx context.Context, tx *database.Tx) error {
		s, err := operator.LoadSettings(ctx, models.New(tx), e.WorkspaceID)
		wanted = s.Enabled && s.TriageOnArrival
		return err
	})
	if err != nil || !wanted {
		return err
	}
	return a.Queue.Push(context.WithoutCancel(ctx), aijobs.TriageWithOperatorArgs{
		WorkspaceID: e.WorkspaceID, ConversationID: e.ConversationID,
	}, queue.At(a.Clock.Now().Add(triageDelay)), queue.Unique(queue.UniqueOpts{ByArgs: true}))
}

/*
bootRoutineDelivery has a routine's people told how each run went: in
the app, by email, and in Slack when the install has the Slack app.
*/
func bootRoutineDelivery(a *app.App) error {
	delivery := &operatorroutines.Delivery{
		DB: a.DB, Clock: a.Clock, Queue: a.Queue, Mail: a.Mail,
		Links: notifications.Links{Base: a.Application.Config.App.URL},
	}
	if a.Actions.NotificationDestinations != nil {
		delivery.Slack = a.Actions.NotificationDestinations.Channel
	}
	appmail.RegisterOperatorRoutines(a.Mail)
	a.Actions.OperatorAgent.Engine.Finished = aijobs.PushRoutineDelivery(a.Queue)
	return queue.Register(a.Queue, &aijobs.DeliverOperatorRoutine{Delivery: delivery})
}
