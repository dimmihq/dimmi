/*
|--------------------------------------------------------------------------
| Article Captures
|--------------------------------------------------------------------------
|
| A screenshot is two pictures. The clean one stays on the disk under a
| name no page links to and reaches only teammates, since it still shows
| what a blur hides. The one an article holds is drawn from it with its
| marks, and drawn again under a new address each time a teammate moves
| one, so a reader's browser never keeps an old picture.
|
*/

package products

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/fault"
	"github.com/dimmihq/dimmi/framework/filesystem"
	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/actions/helpcenters"
	"github.com/dimmihq/dimmi/app/auth/authz"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/integrations/browser"
	"github.com/dimmihq/dimmi/app/models"
	"github.com/dimmihq/dimmi/app/support/markup"
)

/*
CaptureDir is the folder the clean pictures are kept in.
*/
const CaptureDir = "article-captures"

/*
The states of a capture.
*/
const (
	StatusPending = "pending"
	StatusReady   = "ready"
	StatusFailed  = "failed"
)

/*
Captures keeps the screenshots taken of customers' products.
*/
type Captures struct {
	DB     *database.DB
	Clock  clock.Clock
	Images *helpcenters.Images
}

/*
Opening is a capture about to be taken: for whom, of which product, and
what it must show.
*/
type Opening struct {
	Membership   authz.Membership
	ConnectionID ids.UUID
	RunID        *ids.UUID
	Description  string
}

/*
Open stores a capture that is about to be taken.
*/
func (c *Captures) Open(ctx context.Context, in Opening) (models.ArticleCapture, error) {
	var out models.ArticleCapture

	err := c.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		var err error

		out, err = models.New(tx).CreateArticleCapture(ctx, models.CreateArticleCaptureParams{
			WorkspaceID: in.Membership.Workspace.ID, ConnectionID: &in.ConnectionID, AiRunID: in.RunID,
			CreatedByMemberID: &in.Membership.Member.ID, Description: in.Description, Now: c.Clock.Now(),
		})

		return err
	})
	if err != nil {
		return out, fmt.Errorf("open capture: %w", err)
	}

	return out, nil
}

/*
Taken is a picture just taken: what the browser returned, the page it
shows, its marks and how it was reached.
*/
type Taken struct {
	Picture browser.Picture
	Title   string
	Address string
	Marks   []markup.Mark
	Crop    markup.Crop
	Recipe  Recipe
}

/*
Finish keeps a picture that was taken, the first time or again. Marks a
teammate placed by hand stay where they are when the new picture has
the size of the old one. When it has another size, a blur among them
would cover the wrong thing, so that picture is refused.
*/
func (c *Captures) Finish(ctx context.Context, row models.ArticleCapture, in Taken) (models.ArticleCapture, error) {
	if kept, err := RecipeOf(row); err == nil && kept.Edited {
		var marks []markup.Mark
		_ = json.Unmarshal(row.Marks, &marks)

		if sameSize(row, in.Picture) {
			in.Marks, in.Crop, in.Recipe.Edited = marks, markup.Crop{}, true
			_ = json.Unmarshal(row.Crop, &in.Crop)
		} else if slices.ContainsFunc(marks, func(m markup.Mark) bool { return m.Kind == markup.KindBlur }) {
			return row, ErrBlurLost
		}
	}

	original, err := c.keepOriginal(ctx, row, in.Picture.PNG)
	if err != nil {
		return row, err
	}

	path, placed, err := c.draw(ctx, row.WorkspaceID, markup.Drawing{
		PNG: in.Picture.PNG, Scale: in.Picture.Scale, Marks: in.Marks, Crop: in.Crop,
	})
	if err != nil {
		return row, err
	}

	marks, recipe, elements := encode(listOrEmpty(placed)), encode(in.Recipe), encode(listOrEmpty(in.Picture.Elements))

	return c.write(ctx, func(ctx context.Context, q *models.Queries) (models.ArticleCapture, error) {
		return q.FinishArticleCapture(ctx, models.FinishArticleCaptureParams{
			WorkspaceID: row.WorkspaceID, ID: row.ID, PageTitle: in.Title, PageAddress: in.Address,
			OriginalPath: &original, Path: path, Width: float32(in.Picture.Width), Height: float32(in.Picture.Height),
			Scale: float32(in.Picture.Scale), Marks: marks, Crop: encode(in.Crop), Recipe: recipe,
			Elements: elements, Now: c.Clock.Now(),
		})
	})
}

/*
ErrBlurLost refuses a new picture that would show what a teammate hid.
*/
var ErrBlurLost = fault.New(fault.Conflict, "capture_blur_lost",
	"The screen has another size now, so the blur you placed would no longer cover the "+
		"same part. The old picture stays.")

/*
sameSize reports whether a new picture is as large as the one a capture
has.
*/
func sameSize(row models.ArticleCapture, p browser.Picture) bool {
	return row.Width == float32(p.Width) && row.Height == float32(p.Height)
}

/*
Fail says why a picture could not be taken.
*/
func (c *Captures) Fail(ctx context.Context, row models.ArticleCapture, why string) (models.ArticleCapture, error) {
	return c.write(ctx, func(ctx context.Context, q *models.Queries) (models.ArticleCapture, error) {
		return q.FailArticleCapture(ctx, models.FailArticleCaptureParams{
			WorkspaceID: row.WorkspaceID, ID: row.ID, Failure: &why, Now: c.Clock.Now(),
		})
	})
}

/*
write runs one write of a capture in a transaction of its own.
*/
func (c *Captures) write(ctx context.Context, do func(context.Context, *models.Queries) (models.ArticleCapture, error),
) (models.ArticleCapture, error) {
	var out models.ArticleCapture

	err := c.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		var err error

		out, err = do(ctx, models.New(tx))

		return err
	})
	if err != nil {
		return out, fmt.Errorf("store capture: %w", err)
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

/*
listOrEmpty never stores a null list.
*/
func listOrEmpty[T any](list []T) []T {
	if list == nil {
		return []T{}
	}

	return list
}

/*
keepOriginal stores the clean picture. It is noted with the pictures of
the workspace's articles, so purging the workspace deletes it too.
*/
func (c *Captures) keepOriginal(ctx context.Context, row models.ArticleCapture, png []byte) (string, error) {
	path := CaptureDir + "/" + ids.New().String() + ".png"

	return path, c.Images.KeepPrivate(ctx, row.WorkspaceID, path, png)
}

/*
draw draws the marks on a clean picture and keeps the result where
articles load their pictures from. It returns the marks with the places
they were drawn at.
*/
func (c *Captures) draw(ctx context.Context, workspaceID ids.UUID, d markup.Drawing,
) (path string, placed []markup.Mark, err error) {
	drawn, err := markup.Draw(d)
	if errors.Is(err, markup.ErrInvalid) {
		return "", nil, invalid("marks", "One of the marks is outside the picture, has no size or says nothing.")
	}

	if errors.Is(err, markup.ErrText) {
		return "", nil, invalid("marks", "A text label can hold Latin, Greek and Cyrillic letters, numbers and "+
			"punctuation, but no emoji.")
	}

	if err != nil {
		return "", nil, err
	}

	path, err = c.Images.KeepDrawn(ctx, workspaceID, drawn.PNG)

	return path, drawn.Marks, err
}

/*
Show returns one capture.
*/
func (c *Captures) Show(ctx context.Context, m authz.Membership, id ids.UUID) (models.ArticleCapture, error) {
	if err := RequireRead(m); err != nil {
		return models.ArticleCapture{}, err
	}

	var out models.ArticleCapture

	err := c.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		var err error

		out, err = models.New(tx).FindArticleCapture(ctx, models.FindArticleCaptureParams{
			WorkspaceID: m.Workspace.ID, ID: id,
		})

		return err
	})
	if errors.Is(err, database.ErrNotFound) {
		return out, exceptions.ErrNotFound
	}

	if err != nil {
		return out, fmt.Errorf("find capture: %w", err)
	}

	return out, nil
}

/*
ByPath returns the captures behind pictures an article shows.
*/
func (c *Captures) ByPath(ctx context.Context, m authz.Membership, paths []string) ([]models.ArticleCapture, error) {
	if err := RequireRead(m); err != nil {
		return nil, err
	}

	var out []models.ArticleCapture

	err := c.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		var err error

		out, err = models.New(tx).ListArticleCapturesByPath(ctx, models.ListArticleCapturesByPathParams{
			WorkspaceID: m.Workspace.ID, Paths: paths,
		})

		return err
	})
	if err != nil {
		return nil, fmt.Errorf("find captures by picture: %w", err)
	}

	return out, nil
}

/*
ErrNoPicture refuses to edit a capture that has no picture yet.
*/
var ErrNoPicture = fault.New(fault.Conflict, "capture_not_ready", "This screenshot has no picture yet.")

/*
Original returns a capture's clean picture, for the marker editor.
*/
func (c *Captures) Original(ctx context.Context, m authz.Membership, id ids.UUID) ([]byte, error) {
	if !m.Can("articles:write") {
		return nil, exceptions.ErrForbidden
	}

	row, err := c.Show(ctx, m, id)
	if err != nil {
		return nil, err
	}

	return c.clean(ctx, row)
}

/*
clean reads a capture's clean picture from the disk.
*/
func (c *Captures) clean(ctx context.Context, row models.ArticleCapture) ([]byte, error) {
	if row.OriginalPath == nil {
		return nil, ErrNoPicture
	}

	disk, err := c.Images.Disks.Default()
	if err != nil {
		return nil, fmt.Errorf("image disk: %w", err)
	}

	png, err := disk.Get(ctx, *row.OriginalPath)
	if errors.Is(err, filesystem.ErrNotFound) {
		return nil, ErrNoPicture
	}

	if err != nil {
		return nil, fmt.Errorf("read capture: %w", err)
	}

	return png, nil
}

/*
Edit is a teammate's change to a capture's marks and crop.
*/
type Edit struct {
	Membership authz.Membership
	ID         ids.UUID
	Marks      []markup.Mark
	Crop       markup.Crop
}

/*
Mark draws a capture again with a teammate's marks and crop.
*/
func (c *Captures) Mark(ctx context.Context, in Edit) (models.ArticleCapture, error) {
	if !in.Membership.Can("articles:write") {
		return models.ArticleCapture{}, exceptions.ErrForbidden
	}

	row, err := c.Show(ctx, in.Membership, in.ID)
	if err != nil {
		return row, err
	}

	png, err := c.clean(ctx, row)
	if err != nil {
		return row, err
	}

	path, placed, err := c.draw(ctx, row.WorkspaceID, markup.Drawing{
		PNG: png, Scale: float64(row.Scale), Marks: in.Marks, Crop: in.Crop,
	})
	if err != nil {
		return row, err
	}

	marks, crop := encode(listOrEmpty(placed)), encode(in.Crop)

	return c.write(ctx, func(ctx context.Context, q *models.Queries) (models.ArticleCapture, error) {
		return q.MarkArticleCapture(ctx, models.MarkArticleCaptureParams{
			WorkspaceID: row.WorkspaceID, ID: row.ID, Marks: marks, Crop: crop, Path: path, Now: c.Clock.Now(),
		})
	})
}

/*
PathOf is the address a capture's newest picture is served at, empty
before it has one.
*/
func PathOf(row models.ArticleCapture) string {
	if len(row.Paths) == 0 {
		return ""
	}

	return row.Paths[len(row.Paths)-1]
}
