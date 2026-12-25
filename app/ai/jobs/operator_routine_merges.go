/*
|--------------------------------------------------------------------------
| Watching A Routine's Repositories
|--------------------------------------------------------------------------
|
| Saving a routine that runs on a merge has its repositories tell dimmi
| of their pull requests. Each is a call to GitHub, so a job of its own
| makes them once the routine is saved.
|
*/

package aijobs

import (
	"context"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/queue"
	"github.com/dimmihq/dimmi/framework/tenancy"

	"github.com/dimmihq/dimmi/app/ai/operator"
)

/*
WatchRoutineMergesArgs names the GitHub installation and the
repositories to watch.
*/
type WatchRoutineMergesArgs struct {
	WorkspaceID    ids.UUID `json:"workspace_id"`
	InstallationID ids.UUID `json:"installation_id"`
	Repositories   []string `json:"repositories"`
}

/*
Kind names the job.
*/
func (WatchRoutineMergesArgs) Kind() string { return "watch_routine_merges" }

/*
Options try again while GitHub is down.
*/
func (WatchRoutineMergesArgs) Options() queue.Options {
	return queue.Options{MaxAttempts: 5}
}

/*
MergeWatcher has repositories tell dimmi of their merges.
*/
type MergeWatcher interface {
	/*
		WatchMerges adds the webhook to each repository that lacks it.
	*/
	WatchMerges(ctx context.Context, workspaceID, installationID ids.UUID, repositories []string) error
}

/*
WatchRoutineMerges watches one routine's repositories.
*/
type WatchRoutineMerges struct {
	Watcher MergeWatcher
}

/*
Handle watches them.
*/
func (w *WatchRoutineMerges) Handle(ctx context.Context, job *queue.Job[WatchRoutineMergesArgs]) error {
	ctx = tenancy.With(ctx, job.Args.WorkspaceID.String())
	return w.Watcher.WatchMerges(ctx, job.Args.WorkspaceID, job.Args.InstallationID, job.Args.Repositories)
}

/*
PushRoutineWatch queues the job in the transaction that saved the
routine.
*/
func PushRoutineWatch(q *queue.Queue) operator.WatchMerges {
	return func(ctx context.Context, tx *database.Tx, workspaceID ids.UUID, scope operator.GitHubScope) error {
		return q.PushTx(ctx, tx, WatchRoutineMergesArgs{
			WorkspaceID: workspaceID, InstallationID: scope.InstallationID, Repositories: scope.Repositories,
		})
	}
}
