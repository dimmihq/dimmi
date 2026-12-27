/*
|--------------------------------------------------------------------------
| Video Resources
|--------------------------------------------------------------------------
|
| How a workspace's videos sound and look, everything there is to choose
| from, and a video as the dashboard sees it.
|
*/

package resources

import (
	"time"

	"github.com/dimmihq/dimmi/app/actions/videos"
	"github.com/dimmihq/dimmi/app/integrations/film"
	"github.com/dimmihq/dimmi/app/integrations/presenter"
	"github.com/dimmihq/dimmi/app/integrations/voice"
	"github.com/dimmihq/dimmi/app/models"
)

/*
VideoPronunciation is a word and how it is said.
*/
type VideoPronunciation struct {
	Word string `json:"word"`
	Say  string `json:"say"`
}

/*
VideoSettings are the workspace's choices. Music is empty for none, a
track's key, or own for the uploaded file MusicName names. Presenter is
empty for nobody. CaptionBox is the color behind the words, or none for
no box.
*/
type VideoSettings struct {
	Object         string               `json:"object"`
	Voice          string               `json:"voice"`
	Language       string               `json:"language"`
	Backdrop       string               `json:"backdrop"`
	Captions       string               `json:"captions"`
	Accent         string               `json:"accent"`
	Music          string               `json:"music"`
	MusicName      string               `json:"music_name"`
	CaptionFont    string               `json:"caption_font"`
	CaptionSize    string               `json:"caption_size"`
	CaptionColor   string               `json:"caption_color"`
	CaptionBox     string               `json:"caption_box"`
	Pronunciations []VideoPronunciation `json:"pronunciations"`
	Presenter      string               `json:"presenter"`
	PresenterPlace string               `json:"presenter_place"`
	PresenterStyle string               `json:"presenter_style"`
}

/*
VideoChoice is one thing to choose. About says more where there is more
to say, such as what a voice sounds like.
*/
type VideoChoice struct {
	Key   string `json:"key"`
	Name  string `json:"name"`
	About string `json:"about,omitempty"`
	/* What a voice says in the language when somebody listens to it. */
	Sample string `json:"sample,omitempty"`
}

/*
VideoOptions is everything there is to choose from, the default first.
*/
type VideoOptions struct {
	Voices     []VideoChoice          `json:"voices"`
	Languages  []VideoChoice          `json:"languages"`
	Backdrops  []string               `json:"backdrops"`
	Captions   []string               `json:"captions"`
	Tracks     []VideoChoice          `json:"tracks"`
	Presenters []VideoPresenterChoice `json:"presenters"`
	Places     []VideoChoice          `json:"presenter_places"`
	Styles     []VideoChoice          `json:"presenter_styles"`

	CaptionFonts []VideoChoice `json:"caption_fonts"`
	CaptionSizes []string      `json:"caption_sizes"`
}

/*
NewVideoSettings shapes the settings for the dashboard.
*/
func NewVideoSettings(s videos.Settings) VideoSettings {
	out := VideoSettings{
		Object: "video_settings", Voice: s.Voice, Language: s.Language, Backdrop: s.Backdrop, Captions: s.Captions,
		Accent: s.Accent, Music: s.Music, MusicName: s.MusicName, Pronunciations: []VideoPronunciation{},
		Presenter: s.Presenter, PresenterPlace: s.PresenterPlace, PresenterStyle: s.PresenterStyle,
		CaptionFont: s.CaptionFont, CaptionSize: s.CaptionSize, CaptionColor: s.CaptionColor, CaptionBox: s.CaptionBox,
	}
	for _, p := range s.Pronunciations {
		out.Pronunciations = append(out.Pronunciations, VideoPronunciation{Word: p.Word, Say: p.Say})
	}
	return out
}

/*
NewVideoOptions lists what there is to choose from.
*/
func NewVideoOptions() VideoOptions {
	out := VideoOptions{
		Backdrops: film.Backdrops(), Captions: film.CaptionPlaces(), CaptionSizes: film.CaptionSizes(),
	}
	for _, f := range film.CaptionFonts() {
		out.CaptionFonts = append(out.CaptionFonts, VideoChoice{Key: f.Key, Name: f.Name})
	}
	for _, v := range voice.Voices() {
		out.Voices = append(out.Voices, VideoChoice{Key: v.Key, Name: v.Name, About: v.About})
	}
	for _, l := range voice.Languages() {
		choice := VideoChoice{Key: l.Code, Name: l.Name, About: l.English, Sample: l.Sample}
		out.Languages = append(out.Languages, choice)
	}
	for _, t := range videos.Tracks() {
		out.Tracks = append(out.Tracks, VideoChoice{Key: t.Key, Name: t.Name})
	}
	for _, p := range presenter.Presenters() {
		out.Presenters = append(out.Presenters, VideoPresenterChoice{Key: p.Key, Name: p.Name, Voice: p.Voice})
	}
	for _, p := range presenter.Places() {
		out.Places = append(out.Places, VideoChoice{Key: p.Key, Name: p.Name})
	}
	for _, s := range videos.PresenterStyles() {
		out.Styles = append(out.Styles, VideoChoice{Key: s.Key, Name: s.Name, About: s.About})
	}
	return out
}

/*
ArticleVideo is one video. Path is where its newest version is, empty
before there is one, and Failure why the last recording did not work.
*/
type ArticleVideo struct {
	ID        string    `json:"id"`
	Object    string    `json:"object"`
	Status    string    `json:"status"`
	Kind      string    `json:"kind"`
	Title     string    `json:"title"`
	Path      string    `json:"path"`
	Paths     []string  `json:"paths"`
	Seconds   float32   `json:"seconds"`
	Failure   *string   `json:"failure"`
	CanRemake bool      `json:"can_remake"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

/*
NewArticleVideo shapes a video for the dashboard.
*/
func NewArticleVideo(v models.ArticleVideo) ArticleVideo {
	paths := v.Paths
	if paths == nil {
		paths = []string{}
	}
	return ArticleVideo{
		ID: models.PublicID(models.PrefixArticleVideo, v.ID), Object: "article_video", Status: v.Status,
		Kind: v.Kind, Title: v.Title, Path: videos.PathOf(v), Paths: paths, Seconds: v.Seconds, Failure: v.Failure,
		CanRemake: videos.CanRemake(v), CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt,
	}
}

/*
NewArticleVideos shapes a list of videos.
*/
func NewArticleVideos(rows []models.ArticleVideo) []ArticleVideo {
	out := make([]ArticleVideo, len(rows))
	for i, v := range rows {
		out[i] = NewArticleVideo(v)
	}
	return out
}
