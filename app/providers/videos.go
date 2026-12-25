/*
|--------------------------------------------------------------------------
| Videos
|--------------------------------------------------------------------------
|
| Narrated videos of customers' products: where they are kept, the
| workspace's settings for them, the machine that records and the voice.
|
*/

package providers

import (
	"cmp"
	"errors"
	"net/url"

	"github.com/dimmihq/dimmi/app"
	"github.com/dimmihq/dimmi/app/actions/videos"
	aijobs "github.com/dimmihq/dimmi/app/ai/jobs"
	"github.com/dimmihq/dimmi/app/ai/operator"
	"github.com/dimmihq/dimmi/app/integrations/presenter"
	"github.com/dimmihq/dimmi/app/integrations/recorder"
	"github.com/dimmihq/dimmi/app/integrations/voice"
)

/*
errRecorderURL refuses a recorder address that is no address.
*/
var errRecorderURL = errors.New("ai.videos.recorder_url is not an address such as http://localhost:8090")

/*
bootVideos builds what videos are made with. The recorder usually runs on
the install's own network, so it gets a client of its own.
*/
func bootVideos(a *app.App) error {
	cfg := a.Config.AI.Videos
	machine := &recorder.Client{HTTP: a.HTTP, Clock: a.Clock, URL: cfg.RecorderURL, Token: cfg.RecorderToken}
	if cfg.RecorderURL != "" {
		u, err := url.Parse(cfg.RecorderURL)
		if err != nil || u.Host == "" {
			return errRecorderURL
		}
		if machine.HTTP, err = reaching(a, u.Host); err != nil {
			return err
		}
	}
	images := a.Actions.HelpImages
	people := &videos.Presenters{
		DB: a.DB, Clock: a.Clock, IDs: a.IDs, Images: images, Push: aijobs.PushVideoPresenter(a.Queue),
	}
	a.Actions.Videos = &app.VideoActions{
		Videos:      &videos.Videos{DB: a.DB, Clock: a.Clock, Images: images},
		Preferences: &videos.Preferences{DB: a.DB, Clock: a.Clock, Images: images, Presenters: people},
		Recorder:    machine,
		Voice: &voice.Client{
			HTTP: a.HTTP, Clock: a.Clock, FishKey: cfg.FishAPIKey, FishURL: cfg.FishBaseURL,
			OpenRouterKey: cfg.OpenRouterAPIKey, OpenRouterURL: cfg.OpenRouterBaseURL,
		},
		Presenters: people,
		Painter:    &presenter.Painter{HTTP: a.HTTP},
		Animator:   &presenter.Animator{HTTP: a.HTTP, Clock: a.Clock},
		Keys:       installedKeys(a),
	}
	return nil
}

/*
installedKeys are the keys of the install that presenters are made with:
the maker of a model before OpenRouter.
*/
func installedKeys(a *app.App) *videos.InstalledKeys {
	cfg, openAI := a.Config.AI.Videos, a.Config.AI.Managed.OpenAI
	router := presenter.Access{Service: presenter.OpenRouter, URL: cfg.OpenRouterBaseURL, Key: cfg.OpenRouterAPIKey}
	out := &videos.InstalledKeys{Picture: router, Clip: router}
	if openAI.APIKey != "" {
		out.Picture = presenter.Access{
			Service: presenter.OpenAI, URL: cmp.Or(openAI.BaseURL, presenter.OpenAIURL), Key: openAI.APIKey,
		}
	}
	return out
}

/*
operatorVideos is what Operator makes videos with.
*/
func operatorVideos(a *app.App) *operator.Videos {
	v := a.Actions.Videos
	return &operator.Videos{
		Store: v.Videos, Settings: v.Preferences, Recorder: v.Recorder, Voice: v.Voice,
		Push: aijobs.PushArticleVideo(a.Queue), Presenters: v.Presenters, Painter: v.Painter, Animator: v.Animator,
		Keys: v.Keys,
	}
}
