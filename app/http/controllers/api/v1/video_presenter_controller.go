/*
|--------------------------------------------------------------------------
| Video Presenter Controller
|--------------------------------------------------------------------------
|
| The people a workspace had drawn to present its videos: describing one,
| choosing between the pictures, and looking at them.
|
*/

package v1

import (
	"context"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/http/pagination"
	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/actions/products"
	"github.com/dimmihq/dimmi/app/actions/videos"
	"github.com/dimmihq/dimmi/app/ai/operator"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/http/requests"
	"github.com/dimmihq/dimmi/app/http/resources"
	"github.com/dimmihq/dimmi/app/integrations/presenter"
	"github.com/dimmihq/dimmi/app/models"
)

/*
VideoPresenterController serves the presenters.
*/
type VideoPresenterController struct {
	Presenters *videos.Presenters
	Operator   *operator.Engine
	IDs        *ids.Registry
}

/*
VideoPresentersOutput is a list of presenters.
*/
type VideoPresentersOutput struct {
	Body fhttp.Collection[resources.VideoPresenter]
}

/*
VideoPresenterOutput is one presenter.
*/
type VideoPresenterOutput struct {
	Body fhttp.Resource[resources.VideoPresenter]
}

/*
VideoPictureOutput is a picture.
*/
type VideoPictureOutput struct {
	ContentType  string `header:"Content-Type"`
	CacheControl string `header:"Cache-Control"`
	Body         []byte
}

/*
Index answers the workspace's own presenters.
*/
func (c *VideoPresenterController) Index(ctx context.Context, _ *requests.VideoPresentersRequest,
) (*VideoPresentersOutput, error) {
	rows, err := c.Presenters.List(ctx, membership(ctx))
	if err != nil {
		return nil, err
	}
	return &VideoPresentersOutput{Body: fhttp.NewCollection(pagination.Page[resources.VideoPresenter]{
		Items: resources.NewVideoPresenters(rows), Limit: 100,
	})}, nil
}

/*
Store has a described person drawn.
*/
func (c *VideoPresenterController) Store(ctx context.Context, in *requests.StoreVideoPresenterRequest,
) (*VideoPresenterOutput, error) {
	if err := c.Operator.CheckPresenters(ctx, membership(ctx).Workspace.ID); err != nil {
		return nil, err
	}
	return presenterOutput(c.Presenters.Describe(ctx, membership(ctx), in.Body.Description))
}

/*
Update keeps one of the pictures under a name.
*/
func (c *VideoPresenterController) Update(ctx context.Context, in *requests.UpdateVideoPresenterRequest,
) (*VideoPresenterOutput, error) {
	id, err := c.id(in.Presenter)
	if err != nil {
		return nil, err
	}
	choice := videos.Choice{Picture: in.Body.Picture, Name: in.Body.Name}
	return presenterOutput(c.Presenters.Choose(ctx, membership(ctx), id, choice))
}

/*
Destroy forgets a presenter.
*/
func (c *VideoPresenterController) Destroy(ctx context.Context, in *requests.VideoPresenterRequest,
) (*struct{}, error) {
	id, err := c.id(in.Presenter)
	if err != nil {
		return nil, err
	}
	return nil, c.Presenters.Delete(ctx, membership(ctx), id)
}

/*
Picture shows a picture of one of the workspace's own presenters, or the
one of a presenter that comes with dimmi.
*/
func (c *VideoPresenterController) Picture(ctx context.Context, in *requests.VideoPresenterPictureRequest,
) (*VideoPictureOutput, error) {
	if err := products.RequireRead(membership(ctx)); err != nil {
		return nil, err
	}
	raw, err := presenter.Picture(in.Presenter)
	if err != nil {
		id, err := c.id(in.Presenter)
		if err != nil {
			return nil, err
		}
		if raw, err = c.Presenters.Option(ctx, membership(ctx), id, in.Picture); err != nil {
			return nil, err
		}
	}
	return &VideoPictureOutput{ContentType: "image/jpeg", CacheControl: "private, max-age=86400", Body: raw}, nil
}

/*
id decodes a presenter's public id; an unknown one is not found.
*/
func (c *VideoPresenterController) id(public string) (ids.UUID, error) {
	id, err := c.IDs.Decode(string(models.PrefixVideoPresenter), public)
	if err != nil {
		return ids.UUID{}, exceptions.ErrNotFound
	}
	return id, nil
}

/*
presenterOutput answers one presenter.
*/
func presenterOutput(row models.VideoPresenter, err error) (*VideoPresenterOutput, error) {
	if err != nil {
		return nil, err
	}
	return &VideoPresenterOutput{Body: fhttp.NewResource(resources.NewVideoPresenter(row))}, nil
}
