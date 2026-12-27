/*
|--------------------------------------------------------------------------
| Phone Push Routes
|--------------------------------------------------------------------------
|
| The relay that reaches phones running the dimmi app. It is for the app
| and for dimmi servers, so it stays out of the API reference. A phone's
| address takes a few pushes a second; asking for addresses is limited by
| who asks.
|
*/

package routes

import (
	"time"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/http/middleware"

	"github.com/dimmihq/dimmi/app"
	"github.com/dimmihq/dimmi/app/http/controllers/web"
	"github.com/dimmihq/dimmi/app/integrations/phonepush"
)

const (
	phonesPerMinute = 30
	pushesPerMinute = 240
)

/*
PhonePush declares the relay's routes.
*/
func PhonePush(a *app.App) {
	c := &web.PhonePushController{Relay: a.PhonePush, BaseURL: a.Application.Config.App.URL, Errors: a.Errors}
	register := middleware.Throttle(a.Limiter, middleware.ThrottleOptions{
		Name: "phone-push-register", MaxAttempts: phonesPerMinute, Decay: time.Minute, FailOpen: true, Clock: a.Clock,
	})(fhttp.HandlerFunc(c.Register))
	send := middleware.Throttle(a.Limiter, middleware.ThrottleOptions{
		Name: "phone-push-send", MaxAttempts: pushesPerMinute, Decay: time.Minute, FailOpen: true, Clock: a.Clock,
		Key: func(r *fhttp.Request) string { return r.PathValue("address") },
	})(fhttp.HandlerFunc(c.Send))

	a.Router.Handle(fhttp.MethodPost, phonepush.Path+"phones", "phone-push.phones.store", register)
	a.Router.Handle(fhttp.MethodPost, phonepush.Path+"{address}", "phone-push.send", send)

	links := &web.AppLinksController{Config: a.Config.PhonePush}
	a.Router.Handle(fhttp.MethodGet, "/.well-known/apple-app-site-association", "app-links.apple",
		fhttp.HandlerFunc(links.Apple))
	a.Router.Handle(fhttp.MethodGet, "/.well-known/assetlinks.json", "app-links.google",
		fhttp.HandlerFunc(links.Google))
}
