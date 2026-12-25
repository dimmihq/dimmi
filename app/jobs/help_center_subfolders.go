/*
|--------------------------------------------------------------------------
| Checking Help Center Folders
|--------------------------------------------------------------------------
|
| The folder of a team's site a help center answers in is checked from
| the queue, since that site may be slow: a scheduler runs every minute
| and queues the folders whose check is due, each with at most one check
| waiting.
|
*/

package jobs

import (
	"context"
	"fmt"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/queue"

	"github.com/dimmihq/dimmi/app/models"
)

/*
HelpCenterSubfolderChecker checks one help center folder.
*/
type HelpCenterSubfolderChecker interface {
	/*
		Handle checks the folder of the workspace.
	*/
	Handle(ctx context.Context, workspaceID, subfolderID ids.UUID) error
}

/*
CheckHelpCenterSubfolderArgs names the folder to check.
*/
type CheckHelpCenterSubfolderArgs struct {
	WorkspaceID ids.UUID `json:"workspace_id"`
	SubfolderID ids.UUID `json:"subfolder_id"`
}

/*
Kind names the job.
*/
func (CheckHelpCenterSubfolderArgs) Kind() string {
	return "check_help_center_subfolder"
}

/*
Options keep one waiting check per folder and try it a few times.
*/
func (CheckHelpCenterSubfolderArgs) Options() queue.Options {
	return queue.Options{
		MaxAttempts: domainCheckAttempts,
		Unique: queue.UniqueOpts{ByArgs: true, ByState: []queue.State{
			queue.StateAvailable, queue.StatePending, queue.StateRunning, queue.StateScheduled, queue.StateRetryable,
		}},
	}
}

/*
CheckHelpCenterSubfolder runs the check of a folder.
*/
type CheckHelpCenterSubfolder struct {
	Subfolders HelpCenterSubfolderChecker
}

/*
Handle checks the folder the job names.
*/
func (w *CheckHelpCenterSubfolder) Handle(ctx context.Context, job *queue.Job[CheckHelpCenterSubfolderArgs]) error {
	return w.Subfolders.Handle(ctx, job.Args.WorkspaceID, job.Args.SubfolderID)
}

/*
ScheduleHelpCenterSubfolderChecksArgs names the job; it takes no arguments.
*/
type ScheduleHelpCenterSubfolderChecksArgs struct{}

/*
Kind names the job.
*/
func (ScheduleHelpCenterSubfolderChecksArgs) Kind() string {
	return "schedule_help_center_subfolder_checks"
}

/*
Options run the scheduler once; the next minute's run takes over.
*/
func (ScheduleHelpCenterSubfolderChecksArgs) Options() queue.Options {
	return queue.Options{MaxAttempts: 1}
}

/*
ScheduleHelpCenterSubfolderChecks queues a check for every folder that is
due, across every workspace.
*/
type ScheduleHelpCenterSubfolderChecks struct {
	DB    *database.DB
	Queue *queue.Queue
	Clock clock.Clock
}

/*
Handle queues the due checks.
*/
func (w *ScheduleHelpCenterSubfolderChecks) Handle(ctx context.Context,
	_ *queue.Job[ScheduleHelpCenterSubfolderChecksArgs],
) error {
	due, err := models.New(w.DB).ListHelpCenterSubfoldersDue(ctx, models.ListHelpCenterSubfoldersDueParams{
		DueAt: w.Clock.Now(), RowLimit: domainCheckBatch,
	})
	if err != nil {
		return fmt.Errorf("list help center folders due: %w", err)
	}
	for _, d := range due {
		check := CheckHelpCenterSubfolderArgs{WorkspaceID: d.WorkspaceID, SubfolderID: d.ID}
		if err := w.Queue.Push(ctx, check); err != nil {
			return fmt.Errorf("queue help center folder check: %w", err)
		}
	}
	return nil
}
