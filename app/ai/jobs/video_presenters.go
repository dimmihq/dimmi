/*
|--------------------------------------------------------------------------
| Video Presenter Job
|--------------------------------------------------------------------------
|
| Drawing a person takes up to a minute, longer than a page waits for an
| answer, so it is a job and the page looks after it.
|
*/

package aijobs

import (
	"context"
	"time"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/queue"
	"github.com/dimmihq/dimmi/framework/tenancy"

	"github.com/dimmihq/dimmi/app/actions/videos"
	"github.com/dimmihq/dimmi/app/ai/operator"
)

/*
DrawVideoPresenterArgs names the presenter to draw.
*/
type DrawVideoPresenterArgs struct {
	WorkspaceID ids.UUID `json:"workspace_id"`
	PresenterID ids.UUID `json:"presenter_id" river:"unique"`
}

/*
Kind names the job.
*/
func (DrawVideoPresenterArgs) Kind() string { return "draw_video_presenter" }

/*
Options go ahead of making videos, since a teammate waits for the
pictures.
*/
func (DrawVideoPresenterArgs) Options() queue.Options {
	return queue.Options{MaxAttempts: 2, Priority: 2}
}

/*
DrawVideoPresenter draws one presenter.
*/
type DrawVideoPresenter struct {
	Operator *operator.Engine
}

/*
Timeout is a little more than the pictures may take.
*/
func (w *DrawVideoPresenter) Timeout() time.Duration { return 5 * time.Minute }

/*
Handle draws it.
*/
func (w *DrawVideoPresenter) Handle(ctx context.Context, job *queue.Job[DrawVideoPresenterArgs]) error {
	ctx = tenancy.With(ctx, job.Args.WorkspaceID.String())
	return w.Operator.DrawPresenter(ctx, job.Args.WorkspaceID, job.Args.PresenterID)
}

/*
PushVideoPresenter queues the drawing of a presenter in the transaction
that stored its description.
*/
func PushVideoPresenter(q *queue.Queue) videos.Push {
	return func(ctx context.Context, tx *database.Tx, workspaceID, presenterID ids.UUID) error {
		return q.PushTx(ctx, tx, DrawVideoPresenterArgs{WorkspaceID: workspaceID, PresenterID: presenterID})
	}
}
