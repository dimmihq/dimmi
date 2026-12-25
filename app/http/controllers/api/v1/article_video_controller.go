/*
|--------------------------------------------------------------------------
| Article Video Controller
|--------------------------------------------------------------------------
|
| The videos Operator made for help articles, for the editor: which of an
| article's videos they are, where the making of one is, and the same
| steps recorded again after the product or the settings changed.
|
*/

package v1

import (
	"context"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/http/pagination"
	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/actions/videos"
	"github.com/dimmihq/dimmi/app/ai/operator"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/http/requests"
	"github.com/dimmihq/dimmi/app/http/resources"
	"github.com/dimmihq/dimmi/app/models"
)

/*
ArticleVideoController serves the videos.
*/
type ArticleVideoController struct {
	Videos   *videos.Videos
	Operator *operator.Engine
	IDs      *ids.Registry
}

/*
ArticleVideosOutput is a list of videos.
*/
type ArticleVideosOutput struct {
	Body fhttp.Collection[resources.ArticleVideo]
}

/*
ArticleVideoOutput is one video.
*/
type ArticleVideoOutput struct {
	Body fhttp.Resource[resources.ArticleVideo]
}

/*
Index answers the videos behind the addresses named.
*/
func (c *ArticleVideoController) Index(ctx context.Context, in *requests.ArticleVideosRequest,
) (*ArticleVideosOutput, error) {
	rows, err := c.Videos.ByPath(ctx, membership(ctx), in.Paths)
	if err != nil {
		return nil, err
	}
	return &ArticleVideosOutput{Body: fhttp.NewCollection(pagination.Page[resources.ArticleVideo]{
		Items: resources.NewArticleVideos(rows), Limit: 100,
	})}, nil
}

/*
Show answers one video.
*/
func (c *ArticleVideoController) Show(ctx context.Context, in *requests.ArticleVideoRequest,
) (*ArticleVideoOutput, error) {
	id, err := c.id(in.Video)
	if err != nil {
		return nil, err
	}
	return videoOutput(c.Videos.Show(ctx, membership(ctx), id))
}

/*
Remake records a video's steps again. The article keeps the one it has
until the new one is put in its place.
*/
func (c *ArticleVideoController) Remake(ctx context.Context, in *requests.ArticleVideoRequest,
) (*ArticleVideoOutput, error) {
	id, err := c.id(in.Video)
	if err != nil {
		return nil, err
	}
	return videoOutput(c.Operator.RemakeVideo(ctx, membership(ctx), id))
}

/*
id decodes a video's public id; an unknown one is not found.
*/
func (c *ArticleVideoController) id(public string) (ids.UUID, error) {
	id, err := c.IDs.Decode(string(models.PrefixArticleVideo), public)
	if err != nil {
		return ids.UUID{}, exceptions.ErrNotFound
	}
	return id, nil
}

/*
videoOutput answers one video.
*/
func videoOutput(row models.ArticleVideo, err error) (*ArticleVideoOutput, error) {
	if err != nil {
		return nil, err
	}
	return &ArticleVideoOutput{Body: fhttp.NewResource(resources.NewArticleVideo(row))}, nil
}
