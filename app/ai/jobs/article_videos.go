/*
|--------------------------------------------------------------------------
| Article Video Job
|--------------------------------------------------------------------------
|
| Recording, narrating and putting a video together takes minutes and
| does not need the run that asked for it, so it is a job of its own.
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
MakeArticleVideoArgs names the video to make.
*/
type MakeArticleVideoArgs struct {
	WorkspaceID ids.UUID `json:"workspace_id"`
	VideoID     ids.UUID `json:"video_id" river:"unique"`
}

/*
VideoQueue is the queue videos wait in. A video takes minutes, mostly
waiting for other machines, so it never takes a place from the jobs that
answer customers.
*/
const VideoQueue = "videos"

/*
Kind names the job.
*/
func (MakeArticleVideoArgs) Kind() string { return "make_article_video" }

/*
Options try a video again when the worker making it was stopped. A video
is in the works once at a time, and can be made again later.
*/
func (MakeArticleVideoArgs) Options() queue.Options {
	return queue.Options{Queue: VideoQueue, MaxAttempts: 3, Unique: queue.UniqueOpts{
		ByArgs: true,
		ByState: []queue.State{
			queue.StateAvailable, queue.StatePending, queue.StateRunning, queue.StateScheduled, queue.StateRetryable,
		},
	}}
}

/*
MakeArticleVideo makes one video.
*/
type MakeArticleVideo struct {
	Operator *operator.Engine
}

/*
Timeout gives a video longer than the queue's default: it may wait for
the machine that records before its own turn comes.
*/
func (w *MakeArticleVideo) Timeout() time.Duration { return 40 * time.Minute }

/*
Handle makes it.
*/
func (w *MakeArticleVideo) Handle(ctx context.Context, job *queue.Job[MakeArticleVideoArgs]) error {
	ctx = tenancy.With(ctx, job.Args.WorkspaceID.String())
	return w.Operator.MakeVideo(ctx, job.Args.WorkspaceID, job.Args.VideoID)
}

/*
PushArticleVideo queues the making of a video in the transaction that
stored its steps.
*/
func PushArticleVideo(q *queue.Queue) videos.Push {
	return func(ctx context.Context, tx *database.Tx, workspaceID, videoID ids.UUID) error {
		return q.PushTx(ctx, tx, MakeArticleVideoArgs{WorkspaceID: workspaceID, VideoID: videoID})
	}
}
