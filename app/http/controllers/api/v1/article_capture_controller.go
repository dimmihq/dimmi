/*
|--------------------------------------------------------------------------
| Article Capture Controller
|--------------------------------------------------------------------------
|
| The screenshots Operator took for help articles, for the editor: which
| of an article's pictures are screenshots, the clean picture under the
| marks, new marks, and the same picture taken again.
|
*/

package v1

import (
	"context"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/http/pagination"
	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/actions/products"
	"github.com/dimmihq/dimmi/app/ai/operator"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/http/requests"
	"github.com/dimmihq/dimmi/app/http/resources"
	"github.com/dimmihq/dimmi/app/models"
)

/*
ArticleCaptureController serves the screenshots.
*/
type ArticleCaptureController struct {
	Captures *products.Captures
	Operator *operator.Engine
	IDs      *ids.Registry
}

/*
ArticleCapturesOutput is a list of screenshots.
*/
type ArticleCapturesOutput struct {
	Body fhttp.Collection[resources.ArticleCapture]
}

/*
ArticleCaptureOutput is one screenshot.
*/
type ArticleCaptureOutput struct {
	Body fhttp.Resource[resources.ArticleCapture]
}

/*
ArticleCaptureImageOutput is a screenshot's clean picture.
*/
type ArticleCaptureImageOutput struct {
	ContentType  string `header:"Content-Type"`
	CacheControl string `header:"Cache-Control"`
	Body         []byte
}

/*
Index answers which of the pictures named are screenshots.
*/
func (c *ArticleCaptureController) Index(ctx context.Context, in *requests.ArticleCapturesRequest,
) (*ArticleCapturesOutput, error) {
	rows, err := c.Captures.ByPath(ctx, membership(ctx), in.Paths)
	if err != nil {
		return nil, err
	}
	return &ArticleCapturesOutput{Body: fhttp.NewCollection(pagination.Page[resources.ArticleCapture]{
		Items: resources.NewArticleCaptures(rows), Limit: 100,
	})}, nil
}

/*
Update draws a screenshot again with new marks and a new crop.
*/
func (c *ArticleCaptureController) Update(ctx context.Context, in *requests.UpdateArticleCaptureRequest,
) (*ArticleCaptureOutput, error) {
	id, err := c.id(in.Capture)
	if err != nil {
		return nil, err
	}
	edit := products.Edit{Membership: membership(ctx), ID: id, Marks: in.Body.Marks}
	if in.Body.Crop != nil {
		edit.Crop = *in.Body.Crop
	}
	row, err := c.Captures.Mark(ctx, edit)
	return captureOutput(row, err)
}

/*
Original returns the picture without its marks.
*/
func (c *ArticleCaptureController) Original(ctx context.Context, in *requests.ArticleCaptureRequest,
) (*ArticleCaptureImageOutput, error) {
	id, err := c.id(in.Capture)
	if err != nil {
		return nil, err
	}
	png, err := c.Captures.Original(ctx, membership(ctx), id)
	if err != nil {
		return nil, err
	}
	return &ArticleCaptureImageOutput{ContentType: "image/png", CacheControl: "private, no-store", Body: png}, nil
}

/*
Retake takes the same picture again.
*/
func (c *ArticleCaptureController) Retake(ctx context.Context, in *requests.ArticleCaptureRequest,
) (*ArticleCaptureOutput, error) {
	id, err := c.id(in.Capture)
	if err != nil {
		return nil, err
	}
	row, err := c.Operator.Retake(ctx, membership(ctx), id)
	return captureOutput(row, err)
}

/*
id decodes a screenshot's public id; an unknown one is not found.
*/
func (c *ArticleCaptureController) id(public string) (ids.UUID, error) {
	id, err := c.IDs.Decode(string(models.PrefixArticleCapture), public)
	if err != nil {
		return ids.UUID{}, exceptions.ErrNotFound
	}
	return id, nil
}

/*
captureOutput answers one screenshot.
*/
func captureOutput(row models.ArticleCapture, err error) (*ArticleCaptureOutput, error) {
	if err != nil {
		return nil, err
	}
	return &ArticleCaptureOutput{Body: fhttp.NewResource(resources.NewArticleCapture(row))}, nil
}
