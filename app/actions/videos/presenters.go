/*
|--------------------------------------------------------------------------
| Presenters
|--------------------------------------------------------------------------
|
| Who presents a workspace's videos: one of the people that come with
| dimmi, or one of its own. A teammate describes somebody, a job draws
| several versions, and the one that is chosen is kept with a name. The
| pictures are private files; only the settings page shows them.
|
*/

package videos

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/fault"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/tenancy"

	"github.com/dimmihq/dimmi/app/actions/helpcenters"
	"github.com/dimmihq/dimmi/app/actions/products"
	"github.com/dimmihq/dimmi/app/auth/authz"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/integrations/presenter"
	"github.com/dimmihq/dimmi/app/models"
)

/*
Where a presenter is.
*/
const (
	PresenterDrawing  = "drawing"
	PresenterChoosing = "choosing"
	PresenterReady    = "ready"
	PresenterFailed   = "failed"
)

/*
The bounds of a presenter, how many a workspace keeps, and the folder the
pictures are kept in. No page serves it.
*/
const (
	PresenterVersions = 4
	maxPresenters     = 20
	leastDescription  = 10
	maxDescription    = 600
	maxPresenterName  = 40
	presenterDir      = "video-presenters"
)

/*
The reasons a presenter is refused.
*/
var (
	ErrPresenterBusy = fault.New(fault.Conflict, "presenter_in_progress",
		"A presenter is being drawn already. Wait until it is done.")
	ErrPresentersFull = fault.New(fault.Conflict, "too_many_presenters",
		"You can keep 20 presenters. Delete one you no longer need first.")
	ErrPresenterUndrawn = fault.New(fault.Conflict, "presenter_not_drawn",
		"This presenter has no pictures to choose from.")
)

/*
drawingMost is how long a drawing can last. An older one was stopped and is
in nobody's way.
*/
const drawingMost = 15 * time.Minute

/*
Presenters keeps a workspace's own presenters. Push queues the drawing of
one.
*/
type Presenters struct {
	DB     *database.DB
	Clock  clock.Clock
	IDs    *ids.Registry
	Images *helpcenters.Images
	Push   Push
}

/*
List returns the workspace's own presenters, oldest first.
*/
func (p *Presenters) List(ctx context.Context, m authz.Membership) ([]models.VideoPresenter, error) {
	if err := products.RequireRead(m); err != nil {
		return nil, err
	}

	return p.all(ctx, m.Workspace.ID)
}

/*
all are a workspace's own presenters, for a caller that checked who asks.
*/
func (p *Presenters) all(ctx context.Context, workspaceID ids.UUID) ([]models.VideoPresenter, error) {
	var out []models.VideoPresenter

	err := p.DB.Transaction(tenancy.With(ctx, workspaceID.String()), func(ctx context.Context, tx *database.Tx) error {
		var err error

		out, err = models.New(tx).ListVideoPresenters(ctx, workspaceID)

		return err
	})
	if err != nil {
		return nil, fmt.Errorf("list presenters: %w", err)
	}

	return out, nil
}

/*
Describe has a described person drawn. One is drawn at a time, since each
costs the workspace money and a teammate picks between them anyway.
*/
func (p *Presenters) Describe(ctx context.Context, m authz.Membership, description string) (
	models.VideoPresenter, error,
) {
	var out models.VideoPresenter

	if err := products.RequireManage(m); err != nil {
		return out, err
	}

	description = strings.TrimSpace(description)
	if n := utf8.RuneCountInString(description); n < leastDescription || n > maxDescription {
		return out, invalid("description", "Describe the person in 10 to 600 letters.")
	}

	have, err := p.List(ctx, m)
	if err != nil {
		return out, err
	}

	if len(have) >= maxPresenters {
		return out, ErrPresentersFull
	}

	for _, each := range have {
		if each.Status == PresenterDrawing && p.Clock.Now().Sub(each.UpdatedAt) < drawingMost {
			return out, ErrPresenterBusy
		}
	}

	err = p.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		var err error

		out, err = models.New(tx).CreateVideoPresenter(ctx, models.CreateVideoPresenterParams{
			WorkspaceID: m.Workspace.ID, CreatedByMemberID: &m.Member.ID, Description: description, Now: p.Clock.Now(),
		})
		if err != nil {
			return err
		}

		return p.Push(ctx, tx, m.Workspace.ID, out.ID)
	})
	if err != nil {
		return out, fmt.Errorf("describe a presenter: %w", err)
	}

	return out, nil
}

/*
Find returns one presenter of a workspace, for a caller that checked who
asks, such as a job.
*/
func (p *Presenters) Find(ctx context.Context, workspaceID, id ids.UUID) (models.VideoPresenter, error) {
	return p.write(ctx, workspaceID, func(ctx context.Context, q *models.Queries) (onePresenter, error) {
		return q.FindVideoPresenter(ctx, models.FindVideoPresenterParams{WorkspaceID: workspaceID, ID: id})
	})
}

/*
Drawn keeps the pictures to choose from.
*/
func (p *Presenters) Drawn(ctx context.Context, row models.VideoPresenter, pictures [][]byte) error {
	paths := make([]string, 0, len(pictures))

	for _, picture := range pictures {
		path := presenterDir + "/" + ids.New().String()
		file := helpcenters.File{Path: path, ContentType: "image/jpeg", Contents: picture}

		if err := p.Images.KeepFile(ctx, row.WorkspaceID, file); err != nil {
			return err
		}

		paths = append(paths, path)
	}

	_, err := p.write(ctx, row.WorkspaceID, func(ctx context.Context, q *models.Queries) (onePresenter, error) {
		return q.DrawnVideoPresenter(ctx, models.DrawnVideoPresenterParams{
			WorkspaceID: row.WorkspaceID, ID: row.ID, Options: paths, Now: p.Clock.Now(),
		})
	})

	return err
}

/*
Fail says why a presenter could not be drawn.
*/
func (p *Presenters) Fail(ctx context.Context, row models.VideoPresenter, why string) error {
	_, err := p.write(ctx, row.WorkspaceID, func(ctx context.Context, q *models.Queries) (onePresenter, error) {
		return q.FailVideoPresenter(ctx, models.FailVideoPresenterParams{
			WorkspaceID: row.WorkspaceID, ID: row.ID, Failure: &why, Now: p.Clock.Now(),
		})
	})

	return err
}

/*
Choice is the picture a teammate takes, counted from zero, and the name
the presenter gets.
*/
type Choice struct {
	Picture int
	Name    string
}

/*
Choose keeps one of the pictures. A presenter that was chosen before may
get another picture or another name.
*/
func (p *Presenters) Choose(ctx context.Context, m authz.Membership, id ids.UUID, in Choice) (
	models.VideoPresenter, error,
) {
	if err := products.RequireManage(m); err != nil {
		return models.VideoPresenter{}, err
	}

	row, err := p.Find(ctx, m.Workspace.ID, id)
	if err != nil {
		return row, err
	}

	if row.Status != PresenterChoosing && row.Status != PresenterReady {
		return row, ErrPresenterUndrawn
	}

	if in.Picture < 0 || in.Picture >= len(row.Options) {
		return row, invalid("picture", "Choose one of the pictures.")
	}

	name := strings.TrimSpace(in.Name)
	if name == "" || utf8.RuneCountInString(name) > maxPresenterName {
		return row, invalid("name", "Enter a name of 40 letters at most.")
	}

	return p.write(ctx, row.WorkspaceID, func(ctx context.Context, q *models.Queries) (onePresenter, error) {
		return q.ChooseVideoPresenter(ctx, models.ChooseVideoPresenterParams{
			WorkspaceID: row.WorkspaceID, ID: row.ID, Name: name, Picture: row.Options[in.Picture], Now: p.Clock.Now(),
		})
	})
}

/*
Delete forgets a presenter. Videos it was in stay as they are, and new
ones have nobody on camera when it was the one in the settings.
*/
func (p *Presenters) Delete(ctx context.Context, m authz.Membership, id ids.UUID) error {
	if err := products.RequireManage(m); err != nil {
		return err
	}

	err := p.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		q := models.New(tx)

		gone, err := q.DeleteVideoPresenter(ctx, models.DeleteVideoPresenterParams{WorkspaceID: m.Workspace.ID, ID: id})
		if err != nil {
			return err
		}

		if gone == 0 {
			return exceptions.ErrNotFound
		}

		return q.DismissVideoPresenter(ctx, models.DismissVideoPresenterParams{
			WorkspaceID: m.Workspace.ID, Presenter: models.PublicID(models.PrefixVideoPresenter, id),
			Now: p.Clock.Now(),
		})
	})
	if err != nil {
		return fmt.Errorf("delete a presenter: %w", err)
	}

	return nil
}

/*
Option is one of the pictures of a workspace's own presenter, counted
from zero.
*/
func (p *Presenters) Option(ctx context.Context, m authz.Membership, id ids.UUID, n int) ([]byte, error) {
	if err := products.RequireRead(m); err != nil {
		return nil, err
	}

	row, err := p.Find(ctx, m.Workspace.ID, id)
	if err != nil {
		return nil, err
	}

	if n < 0 || n >= len(row.Options) {
		return nil, exceptions.ErrNotFound
	}

	return p.read(ctx, row.Options[n])
}

/*
Picture is the picture of whoever the settings name, one that comes with
dimmi or one of the workspace's own.
*/
func (p *Presenters) Picture(ctx context.Context, workspaceID ids.UUID, who string) ([]byte, error) {
	raw, err := presenter.Picture(who)
	if !errors.Is(err, presenter.ErrUnknown) {
		return raw, err
	}

	row, err := p.own(ctx, workspaceID, who)
	if err != nil {
		return nil, err
	}

	return p.read(ctx, *row.Picture)
}

/*
own finds a presenter of the workspace's own by its public id, one that
was chosen.
*/
func (p *Presenters) own(ctx context.Context, workspaceID ids.UUID, public string) (models.VideoPresenter, error) {
	id, err := p.IDs.Decode(string(models.PrefixVideoPresenter), public)
	if err != nil {
		return models.VideoPresenter{}, exceptions.ErrNotFound
	}

	row, err := p.Find(ctx, workspaceID, id)
	if err == nil && (row.Status != PresenterReady || row.Picture == nil) {
		return row, exceptions.ErrNotFound
	}

	return row, err
}

/*
named finds who a teammate means: a ready-made presenter or one of the
workspace's own, by name or by what the settings hold.
*/
func (p *Presenters) named(ctx context.Context, workspaceID ids.UUID, who string) (string, error) {
	if strings.EqualFold(who, NoPresenter) {
		return "", nil
	}

	for _, ready := range presenter.Presenters() {
		if strings.EqualFold(who, ready.Name) {
			return ready.Key, nil
		}
	}

	own, err := p.all(ctx, workspaceID)
	if err != nil {
		return "", err
	}

	for _, each := range own {
		id := models.PublicID(models.PrefixVideoPresenter, each.ID)
		if each.Status == PresenterReady && (who == id || strings.EqualFold(who, each.Name)) {
			return id, nil
		}
	}

	return "", invalid("presenter", "There is no presenter called "+who+".")
}

/*
check refuses a presenter there is not. Nobody is a choice too.
*/
func (p *Presenters) check(ctx context.Context, workspaceID ids.UUID, who string) error {
	if who == "" {
		return nil
	}

	if _, err := presenter.Picture(who); err == nil {
		return nil
	}

	_, err := p.own(ctx, workspaceID, who)
	if errors.Is(err, exceptions.ErrNotFound) {
		return invalid("presenter", "Choose a presenter from the list.")
	}

	return err
}

/*
Versions counts the videos made for a workspace so far, which is how a
presenter comes by new clothes.
*/
func (p *Presenters) Versions(ctx context.Context, workspaceID ids.UUID) (int, error) {
	var n int64

	err := p.DB.Transaction(tenancy.With(ctx, workspaceID.String()), func(ctx context.Context, tx *database.Tx) error {
		var err error

		n, err = models.New(tx).CountVideoVersions(ctx, workspaceID)

		return err
	})
	if err != nil {
		return 0, fmt.Errorf("count videos: %w", err)
	}

	return int(n), nil
}

/*
read reads a kept picture.
*/
func (p *Presenters) read(ctx context.Context, path string) ([]byte, error) {
	disk, err := p.Images.Disks.Default()
	if err != nil {
		return nil, fmt.Errorf("presenter disk: %w", err)
	}

	raw, err := disk.Get(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("read a presenter: %w", err)
	}

	return raw, nil
}

/*
onePresenter is the row a statement answers.
*/
type onePresenter = models.VideoPresenter

/*
write runs one statement on a presenter in a transaction of its own.
*/
func (p *Presenters) write(
	ctx context.Context, workspaceID ids.UUID, do func(context.Context, *models.Queries) (onePresenter, error),
) (models.VideoPresenter, error) {
	var out models.VideoPresenter

	err := p.DB.Transaction(tenancy.With(ctx, workspaceID.String()), func(ctx context.Context, tx *database.Tx) error {
		var err error

		out, err = do(ctx, models.New(tx))

		return err
	})
	if errors.Is(err, database.ErrNotFound) {
		return out, exceptions.ErrNotFound
	}

	if err != nil {
		return out, fmt.Errorf("store presenter: %w", err)
	}

	return out, nil
}
