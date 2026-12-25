/*
|--------------------------------------------------------------------------
| Article Videos
|--------------------------------------------------------------------------
|
| A video of a customer's product goes through several hands before it is
| there: rehearsed, recorded, written, spoken and rendered. What is known
| about it is kept after each, so a page can say where it is and a video
| can be made again from its steps. Each finished video is three files
| under one fresh name: the video, its first moment and its captions, so
| the article needs to hold one address only.
|
*/

package videos

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/fault"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/tenancy"

	"github.com/dimmihq/dimmi/app/actions/helpcenters"
	"github.com/dimmihq/dimmi/app/actions/products"
	"github.com/dimmihq/dimmi/app/auth/authz"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/integrations/film"
	"github.com/dimmihq/dimmi/app/models"
)

/*
Dir is the folder finished videos are kept in and served from.
*/
const Dir = "help-videos"

/*
Where the making of a video is.
*/
const (
	StatusRehearsing = "rehearsing"
	StatusWaiting    = "waiting"
	StatusRecording  = "recording"
	StatusWriting    = "writing"
	StatusSpeaking   = "speaking"
	StatusRendering  = "rendering"
	StatusReady      = "ready"
	StatusFailed     = "failed"
)

/*
ErrNoRecipe refuses to make a video whose steps were never found, and
ErrBusy one that is being made.
*/
var (
	ErrNoRecipe = fault.New(fault.Conflict, "video_not_rehearsed",
		"This video has no steps to record. Ask Operator for a new one.")
	ErrBusy = fault.New(fault.Conflict, "video_in_progress", "This video is being made already.")
)

/*
Videos keeps the videos made of customers' products.
*/
type Videos struct {
	DB     *database.DB
	Clock  clock.Clock
	Images *helpcenters.Images
}

/*
Recipe is how a video is recorded: where it starts, the steps the viewer
sees, and those that put the product back afterwards, off camera. Full
is every step the rehearsal took, when some were left out as needless: it
is filmed when the shorter way turns out not to work.
Outcome is what the rehearsal saw at the end, and Changes is set when
the steps save something in the product.
*/
type Recipe struct {
	Start   string          `json:"start"`
	Steps   []products.Step `json:"steps"`
	Full    []products.Step `json:"full,omitempty"`
	Undo    []products.Step `json:"undo,omitempty"`
	Outcome string          `json:"outcome"`
	Changes bool            `json:"changes,omitempty"`
}

/*
Push queues the making of a video inside a transaction.
*/
type Push func(ctx context.Context, tx *database.Tx, workspaceID, videoID ids.UUID) error

/*
Opening is a video about to be made: for whom, of which kind and which
product, nil for one that shows none, what it is called and what it must
show.
*/
type Opening struct {
	Membership   authz.Membership
	ConnectionID *ids.UUID
	RunID        *ids.UUID
	Kind         string
	Title        string
	Request      string
	Brief        Brief
}

/*
Open stores a video that is about to be rehearsed.
*/
func (v *Videos) Open(ctx context.Context, in Opening) (models.ArticleVideo, error) {
	return v.write(ctx, in.Membership.Workspace.ID, func(ctx context.Context, q *models.Queries) (
		models.ArticleVideo, error,
	) {
		return q.CreateArticleVideo(ctx, models.CreateArticleVideoParams{
			WorkspaceID: in.Membership.Workspace.ID, ConnectionID: in.ConnectionID, AiRunID: in.RunID,
			CreatedByMemberID: &in.Membership.Member.ID, Kind: in.Kind, Title: in.Title, Request: in.Request,
			Brief: encode(in.Brief), Now: v.Clock.Now(),
		})
	})
}

/*
Rehearsed stores the steps a rehearsal found and queues the making of the
video with them, both or neither. A video of slides has no steps.
*/
func (v *Videos) Rehearsed(
	ctx context.Context, row models.ArticleVideo, r Recipe, push Push,
) (models.ArticleVideo, error) {
	var out models.ArticleVideo

	scoped := tenancy.With(ctx, row.WorkspaceID.String())

	err := v.DB.Transaction(scoped, func(ctx context.Context, tx *database.Tx) error {
		var err error

		out, err = models.New(tx).RehearsedArticleVideo(ctx, models.RehearsedArticleVideoParams{
			WorkspaceID: row.WorkspaceID, ID: row.ID, Recipe: encode(r), Now: v.Clock.Now(),
		})
		if err != nil {
			return err
		}

		return push(ctx, tx, row.WorkspaceID, row.ID)
	})
	if err != nil {
		return out, fmt.Errorf("queue a video: %w", err)
	}

	return out, nil
}

/*
OnSlides has a video whose product could not be shown told on slides
instead. It reports false for one that makes no sense without.
*/
func (v *Videos) OnSlides(ctx context.Context, row models.ArticleVideo, why string, push Push) (bool, error) {
	brief := BriefOf(row)
	if kind, ok := FindKind(row.Kind); !ok || kind.NeedsProduct || brief.Facts == "" {
		return false, nil
	}

	brief.Slides, brief.Missing = true, why

	scoped := tenancy.With(ctx, row.WorkspaceID.String())

	err := v.DB.Transaction(scoped, func(ctx context.Context, tx *database.Tx) error {
		_, err := models.New(tx).BriefArticleVideo(ctx, models.BriefArticleVideoParams{
			WorkspaceID: row.WorkspaceID, ID: row.ID, Brief: encode(brief), Now: v.Clock.Now(),
		})
		if err != nil {
			return err
		}

		return push(ctx, tx, row.WorkspaceID, row.ID)
	})
	if err != nil {
		return false, fmt.Errorf("queue a video of slides: %w", err)
	}

	return true, nil
}

/*
Again queues a new recording of a video's steps. The one it has stays
until the new one is there.
*/
func (v *Videos) Again(
	ctx context.Context, m authz.Membership, id ids.UUID, push Push,
) (models.ArticleVideo, error) {
	if !m.Can("articles:write") {
		return models.ArticleVideo{}, exceptions.ErrForbidden
	}

	row, err := v.Show(ctx, m, id)
	if err != nil {
		return row, err
	}

	if row.Status != StatusReady && row.Status != StatusFailed {
		return row, ErrBusy
	}

	r, err := RecipeOf(row)
	if err != nil && !BriefOf(row).Slides {
		return row, err
	}

	return v.Rehearsed(ctx, row, r, push)
}

/*
RecipeOf reads how a video is recorded.
*/
func RecipeOf(row models.ArticleVideo) (Recipe, error) {
	var out Recipe
	if err := json.Unmarshal(row.Recipe, &out); err != nil {
		return out, fmt.Errorf("read a video's recipe: %w", err)
	}

	if out.Start == "" {
		return out, ErrNoRecipe
	}

	return out, nil
}

/*
Move says where the making of a video is.
*/
func (v *Videos) Move(ctx context.Context, row models.ArticleVideo, status string) (models.ArticleVideo, error) {
	return v.write(ctx, row.WorkspaceID, func(ctx context.Context, q *models.Queries) (models.ArticleVideo, error) {
		return q.MoveArticleVideo(ctx, models.MoveArticleVideoParams{
			WorkspaceID: row.WorkspaceID, ID: row.ID, Status: status, Now: v.Clock.Now(),
		})
	})
}

/*
Fail says why a video could not be made, in words for a teammate.
*/
func (v *Videos) Fail(ctx context.Context, row models.ArticleVideo, why string) (models.ArticleVideo, error) {
	return v.write(ctx, row.WorkspaceID, func(ctx context.Context, q *models.Queries) (models.ArticleVideo, error) {
		return q.FailArticleVideo(ctx, models.FailArticleVideoParams{
			WorkspaceID: row.WorkspaceID, ID: row.ID, Failure: &why, Now: v.Clock.Now(),
		})
	})
}

/*
Made is a finished video: its files, how it was planned and how it looks.
*/
type Made struct {
	Video    []byte
	Poster   []byte
	Captions []film.Caption
	Seconds  float64
	Plan     film.Plan
	Settings Settings
}

/*
Finish keeps a finished video.
*/
func (v *Videos) Finish(ctx context.Context, row models.ArticleVideo, in Made) (models.ArticleVideo, error) {
	name := Dir + "/" + ids.New().String()

	for _, f := range []helpcenters.File{
		{Path: name + ".mp4", ContentType: "video/mp4", Contents: in.Video},
		{Path: name + ".jpg", ContentType: "image/jpeg", Contents: in.Poster},
		{Path: name + ".vtt", ContentType: "text/vtt; charset=utf-8", Contents: []byte(film.WebVTT(in.Captions))},
	} {
		if err := v.Images.KeepFile(ctx, row.WorkspaceID, f); err != nil {
			return row, err
		}
	}

	return v.write(ctx, row.WorkspaceID, func(ctx context.Context, q *models.Queries) (models.ArticleVideo, error) {
		return q.FinishArticleVideo(ctx, models.FinishArticleVideoParams{
			WorkspaceID: row.WorkspaceID, ID: row.ID, Path: "/" + name + ".mp4", Seconds: float32(in.Seconds),
			Plan: encode(in.Plan), Style: encode(in.Settings), Captions: encode(in.Captions), Now: v.Clock.Now(),
		})
	})
}

/*
Show returns one video.
*/
func (v *Videos) Show(ctx context.Context, m authz.Membership, id ids.UUID) (models.ArticleVideo, error) {
	if err := products.RequireRead(m); err != nil {
		return models.ArticleVideo{}, err
	}

	return v.Find(ctx, m.Workspace.ID, id)
}

/*
Find returns one video of a workspace, for a caller that checked who
asks, such as a job.
*/
func (v *Videos) Find(ctx context.Context, workspaceID, id ids.UUID) (models.ArticleVideo, error) {
	out, err := v.write(ctx, workspaceID, func(ctx context.Context, q *models.Queries) (models.ArticleVideo, error) {
		return q.FindArticleVideo(ctx, models.FindArticleVideoParams{WorkspaceID: workspaceID, ID: id})
	})
	if errors.Is(err, database.ErrNotFound) {
		return out, exceptions.ErrNotFound
	}

	return out, err
}

/*
ByPath returns the videos behind addresses an article shows.
*/
func (v *Videos) ByPath(ctx context.Context, m authz.Membership, paths []string) ([]models.ArticleVideo, error) {
	if err := products.RequireRead(m); err != nil {
		return nil, err
	}

	var out []models.ArticleVideo

	err := v.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		var err error

		out, err = models.New(tx).ListArticleVideosByPath(ctx, models.ListArticleVideosByPathParams{
			WorkspaceID: m.Workspace.ID, Paths: paths,
		})

		return err
	})
	if err != nil {
		return nil, fmt.Errorf("find videos by address: %w", err)
	}

	return out, nil
}

/*
PathOf is the address a video's newest version is served at, empty
before there is one.
*/
func PathOf(row models.ArticleVideo) string {
	if len(row.Paths) == 0 {
		return ""
	}

	return row.Paths[len(row.Paths)-1]
}

/*
PosterOf is the address of a video's first moment.
*/
func PosterOf(path string) string { return strings.TrimSuffix(path, ".mp4") + ".jpg" }

/*
write runs one statement on a video in a transaction of its own.
*/
func (v *Videos) write(
	ctx context.Context, workspaceID ids.UUID, do func(context.Context, *models.Queries) (models.ArticleVideo, error),
) (models.ArticleVideo, error) {
	var out models.ArticleVideo

	err := v.DB.Transaction(tenancy.With(ctx, workspaceID.String()), func(ctx context.Context, tx *database.Tx) error {
		var err error

		out, err = do(ctx, models.New(tx))

		return err
	})
	if err != nil {
		return out, fmt.Errorf("store video: %w", err)
	}

	return out, nil
}

/*
encode writes a value the application built itself as JSON.
*/
func encode(v any) json.RawMessage {
	raw, _ := json.Marshal(v)

	return raw
}
