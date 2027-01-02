/*
|--------------------------------------------------------------------------
| Video Settings Controller
|--------------------------------------------------------------------------
|
| How the workspace's narrated videos sound and look, with everything to
| choose from, and the voices and music to listen to before choosing.
|
*/

package v1

import (
	"context"
	"errors"
	"fmt"

	"github.com/dimmihq/dimmi/app/actions/products"
	"github.com/dimmihq/dimmi/app/actions/videos"
	"github.com/dimmihq/dimmi/app/ai/operator"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/http/requests"
	"github.com/dimmihq/dimmi/app/http/resources"
	"github.com/dimmihq/dimmi/app/integrations/voice"
)

/*
VideoSettingsController serves the video settings.
*/
type VideoSettingsController struct {
	Preferences *videos.Preferences
	Operator    *operator.Engine
}

/*
VideoSettingsOutput is the settings with what there is to choose from.
Available says whether this install can make videos at all, and Presents
whether it can put somebody on camera. Enabled says whether presenters are
turned on, KeyReady whether a key for their clips is there, and FeeUSD what
each video with one costs besides its models.
*/
type VideoSettingsOutput struct {
	Body struct {
		Data      resources.VideoSettings `json:"data"`
		Options   resources.VideoOptions  `json:"options"`
		Available bool                    `json:"videos_available"`
		Presents  bool                    `json:"presenters_available"`
		Enabled   bool                    `json:"presenters_enabled"`
		KeyReady  bool                    `json:"presenters_key_ready"`
		FeeUSD    float64                 `json:"presenter_video_fee_usd"`
	}
}

/*
VideoSoundOutput is something to listen to.
*/
type VideoSoundOutput struct {
	ContentType  string `header:"Content-Type"`
	CacheControl string `header:"Cache-Control"`
	Body         []byte
}

/*
Show answers the settings.
*/
func (c *VideoSettingsController) Show(ctx context.Context, _ *requests.VideoSettingsRequest,
) (*VideoSettingsOutput, error) {
	set, err := c.Preferences.Show(ctx, membership(ctx))
	return c.output(ctx, set, err)
}

/*
Update changes the settings.
*/
func (c *VideoSettingsController) Update(ctx context.Context, in *requests.UpdateVideoSettingsRequest,
) (*VideoSettingsOutput, error) {
	b := in.Body
	change := videos.Change{
		Voice: b.Voice, Language: b.Language, Backdrop: b.Backdrop, Captions: b.Captions, Accent: b.Accent,
		Music: b.Music, Presenter: b.Presenter, PresenterPlace: b.PresenterPlace,
		PresenterStyle: b.PresenterStyle,
		CaptionFont:    b.CaptionFont, CaptionSize: b.CaptionSize, CaptionColor: b.CaptionColor,
		CaptionBox: b.CaptionBox, Presenters: b.Presenters,
	}
	if b.Pronunciations != nil {
		words := make([]voice.Pronunciation, 0, len(*b.Pronunciations))
		for _, p := range *b.Pronunciations {
			words = append(words, voice.Pronunciation{Word: p.Word, Say: p.Say})
		}
		change.Pronunciations = &words
	}
	set, err := c.Preferences.Update(ctx, membership(ctx), change)
	return c.output(ctx, set, err)
}

/*
StoreMusic keeps the workspace's own music and plays it from now on.
*/
func (c *VideoSettingsController) StoreMusic(ctx context.Context, in *requests.StoreVideoMusicRequest,
) (*VideoSettingsOutput, error) {
	defer func() { _ = in.RawBody.RemoveAll() }()
	uploads := in.RawBody.File["music"]
	if len(uploads) == 0 {
		return nil, videos.ErrNoMusic
	}
	file, err := uploads[0].Open()
	if err != nil {
		return nil, fmt.Errorf("open uploaded music: %w", err)
	}
	defer func() { _ = file.Close() }()
	set, err := c.Preferences.Upload(ctx, membership(ctx), uploads[0].Filename, file)
	return c.output(ctx, set, err)
}

/*
Music plays a track, or the workspace's own music.
*/
func (c *VideoSettingsController) Music(ctx context.Context, in *requests.VideoTrackRequest,
) (*VideoSoundOutput, error) {
	s, err := c.Preferences.Show(ctx, membership(ctx))
	if err != nil {
		return nil, err
	}
	s.Music = in.Track
	raw, err := c.Preferences.Music(ctx, s)
	if err != nil || raw == nil {
		return nil, errors.Join(exceptions.ErrNotFound, err)
	}
	return &VideoSoundOutput{
		ContentType: videos.SoundKind(raw), CacheControl: "private, max-age=300", Body: raw,
	}, nil
}

/*
Voice plays a voice speaking a language.
*/
func (c *VideoSettingsController) Voice(ctx context.Context, in *requests.VideoVoiceRequest,
) (*VideoSoundOutput, error) {
	if err := products.RequireRead(membership(ctx)); err != nil {
		return nil, err
	}
	raw, err := voice.Sample(in.Voice, in.Language)
	if err != nil {
		return nil, exceptions.ErrNotFound
	}
	return &VideoSoundOutput{ContentType: "audio/mpeg", CacheControl: "private, max-age=86400", Body: raw}, nil
}

/*
output answers the settings.
*/
func (c *VideoSettingsController) output(
	ctx context.Context, s videos.Settings, err error,
) (*VideoSettingsOutput, error) {
	if err != nil {
		return nil, err
	}
	out := &VideoSettingsOutput{}
	out.Body.Data, out.Body.Options = resources.NewVideoSettings(s), resources.NewVideoOptions()
	out.Body.Available = c.Operator.CanFilm(ctx, membership(ctx).Workspace.ID)
	out.Body.Presents = c.Operator.CanPresent(ctx, membership(ctx).Workspace.ID)
	people := c.Operator.Services.Videos
	out.Body.Enabled = s.Presents(people.Keys.NeedOwn()) == nil
	out.Body.KeyReady = c.Preferences.Keys.Ready(ctx, membership(ctx).Workspace.ID) == nil
	out.Body.FeeUSD = float64(people.PresenterFee) / 1e6
	return out, nil
}
