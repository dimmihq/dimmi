/*
|--------------------------------------------------------------------------
| Product Routes
|--------------------------------------------------------------------------
|
| The connections to the workspace's own product, and the screenshots
| Operator took of it: the dashboard's pages for them. They are not part
| of the public API, so a customer's code never depends on them.
|
*/

package routes

import (
	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/http/middleware"
	"github.com/dimmihq/dimmi/framework/routing"

	"github.com/dimmihq/dimmi/app"
	"github.com/dimmihq/dimmi/app/actions/videos"
	v1 "github.com/dimmihq/dimmi/app/http/controllers/api/v1"
)

/*
productRoutes declares the product connection and screenshot routes.
*/
func productRoutes(r *routing.Router, a *app.App) {
	acts := a.Actions
	if acts.Products == nil || acts.OperatorAgent == nil {
		return
	}
	c := &v1.ProductConnectionController{
		Connections: acts.Products.Connections, Operator: acts.OperatorAgent.Engine,
		Browser: acts.Products.Browser, IDs: a.IDs,
	}
	one := "/product-connections/{connection}"
	routing.Get(r, "/product-connections", "product-connections.index", c.Index).Internal().Ability("ai:read")
	routing.Post(r, "/product-connections", "product-connections.store", c.Store).Internal().Ability("ai:actions").
		Status(fhttp.StatusCreated)
	routing.Patch(r, one, "product-connections.update", c.Update).Internal().Ability("ai:actions")
	routing.Delete(r, one, "product-connections.destroy", c.Destroy).Internal().Ability("ai:actions").
		Status(fhttp.StatusNoContent)
	routing.Post(r, one+"/tests", "product-connections.tests.store", c.Test).Internal().Ability("ai:actions").
		Status(fhttp.StatusCreated)

	s := &v1.ArticleCaptureController{
		Captures: acts.Products.Captures, Operator: acts.OperatorAgent.Engine, IDs: a.IDs,
	}
	capture := "/article-captures/{capture}"
	routing.Get(r, "/article-captures", "article-captures.index", s.Index).Internal().Ability("articles:read")
	routing.Patch(r, capture, "article-captures.update", s.Update).Internal().Ability("articles:write")
	routing.Get(r, capture+"/original", "article-captures.original.show", s.Original).Internal().
		Ability("articles:write")
	routing.Post(r, capture+"/retakes", "article-captures.retakes.store", s.Retake).Internal().
		Ability("articles:write").Status(fhttp.StatusCreated)
	videoRoutes(r, a)
}

/*
videoRoutes declares the video settings, the people who present videos
and the videos in articles.
*/
func videoRoutes(r *routing.Router, a *app.App) {
	acts := a.Actions
	s := &v1.VideoSettingsController{Preferences: acts.Videos.Preferences, Operator: acts.OperatorAgent.Engine}
	routing.Get(r, "/video-settings", "video-settings.show", s.Show).Internal().Ability("ai:read")
	routing.Patch(r, "/video-settings", "video-settings.update", s.Update).Internal().Ability("ai:actions")
	routing.Post(r, "/video-settings/music", "video-settings.music.store", s.StoreMusic).Internal().
		Ability("ai:actions").Status(fhttp.StatusCreated).
		Use(middleware.BodyLimit(videos.MaxMusicBytes + imageUploadOverhead))
	routing.Get(r, "/video-settings/music/{track}", "video-settings.music.show", s.Music).Internal().Ability("ai:read")
	routing.Get(r, "/video-settings/voices/{voice}", "video-settings.voices.show", s.Voice).Internal().
		Ability("ai:read")

	p := &v1.VideoPresenterController{
		Presenters: acts.Videos.Presenters, Operator: acts.OperatorAgent.Engine, IDs: a.IDs,
	}
	routing.Get(r, "/video-presenters", "video-presenters.index", p.Index).Internal().Ability("ai:read")
	routing.Post(r, "/video-presenters", "video-presenters.store", p.Store).Internal().Ability("ai:actions").
		Status(fhttp.StatusCreated)
	routing.Patch(r, "/video-presenters/{presenter}", "video-presenters.update", p.Update).Internal().
		Ability("ai:actions")
	routing.Delete(r, "/video-presenters/{presenter}", "video-presenters.destroy", p.Destroy).Internal().
		Ability("ai:actions").Status(fhttp.StatusNoContent)
	routing.Get(r, "/video-presenters/{presenter}/pictures/{picture}", "video-presenters.pictures.show", p.Picture).
		Internal().Ability("ai:read")

	w := &v1.VideoPreferencesController{Preferences: acts.Videos.Preferences}
	routing.Get(r, "/video-preferences", "video-preferences.index", w.Index).Internal().Ability("ai:read")
	routing.Patch(r, "/video-preferences/{kind}", "video-preferences.update", w.Update).Internal().
		Ability("articles:write")
	routing.Delete(r, "/video-preferences/{kind}", "video-preferences.destroy", w.Destroy).Internal().
		Ability("articles:write").Status(fhttp.StatusNoContent)

	v := &v1.ArticleVideoController{Videos: acts.Videos.Videos, Operator: acts.OperatorAgent.Engine, IDs: a.IDs}
	routing.Get(r, "/article-videos", "article-videos.index", v.Index).Internal().Ability("articles:read")
	routing.Get(r, "/article-videos/{video}", "article-videos.show", v.Show).Internal().Ability("articles:read")
	routing.Post(r, "/article-videos/{video}/recordings", "article-videos.recordings.store", v.Remake).Internal().
		Ability("articles:write").Status(fhttp.StatusAccepted)
}
