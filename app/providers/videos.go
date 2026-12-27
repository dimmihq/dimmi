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
	"context"
	"errors"
	"net/url"
	"strings"

	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app"
	"github.com/dimmihq/dimmi/app/actions/videos"
	aijobs "github.com/dimmihq/dimmi/app/ai/jobs"
	"github.com/dimmihq/dimmi/app/ai/operator"
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/integrations/presenter"
	"github.com/dimmihq/dimmi/app/integrations/recorder"
	"github.com/dimmihq/dimmi/app/integrations/voice"
	"github.com/dimmihq/dimmi/app/managers"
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
		Voice:       &voice.Client{HTTP: a.HTTP, Clock: a.Clock, Access: voiceAccess(a)},
		Presenters:  people,
		Painter:     &presenter.Painter{HTTP: a.HTTP},
		Animator:    &presenter.Animator{HTTP: a.HTTP, Clock: a.Clock},
		Keys:        &videos.PresenterKeys{Keys: a.AIKeys},
	}
	if machine.Configured() {
		a.AIKeys.Offer(enums.AIFeatureVoice, enums.AIFeatureImages, enums.AIFeatureVideo)
	}
	return nil
}

/*
voiceAccess finds the key a workspace's narration is spoken with.
*/
func voiceAccess(a *app.App) func(context.Context, ids.UUID) (voice.Access, error) {
	return func(ctx context.Context, workspaceID ids.UUID) (voice.Access, error) {
		key, err := a.AIKeys.For(ctx, workspaceID, enums.AIFeatureVoice)
		if errors.Is(err, managers.ErrNoAIKey) {
			return voice.Access{}, voice.ErrNotConfigured
		}
		return voice.Access{
			URL: strings.TrimSuffix(key.BaseURL, "/"), Key: key.APIKey,
			OpenRouter: key.Provider == enums.AIProviderOpenRouter, Own: key.Own(),
		}, err
	}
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
