/*
|--------------------------------------------------------------------------
| Kinds Of Video
|--------------------------------------------------------------------------
|
| Help centers use a handful of kinds of video, each with a form of its
| own: a guide walks through one task, a launch opens with what is new and
| ends with where to start. How each is told is written in the prompts
| under tasks/operator/videos. What a workspace wants different is its
| preset, which Operator keeps up to date from what teammates say.
|
*/

package videos

import (
	"encoding/json"
	"slices"

	"github.com/dimmihq/dimmi/app/integrations/film"
	"github.com/dimmihq/dimmi/app/models"
)

/*
The kinds of video, and the name of the preset that goes for all of them.
*/
const (
	KindGuide       = "guide"
	KindLaunch      = "launch"
	KindWalkthrough = "walkthrough"
	KindExplainer   = "explainer"
	KindComparison  = "comparison"
	KindOverview    = "overview"
	KindTeaser      = "teaser"
	KindEvery       = "every"
)

/*
Kind is a kind of video: what it is for, and whether it makes no sense
without the product on the screen.
*/
type Kind struct {
	Key          string
	Name         string
	For          string
	NeedsProduct bool
}

/*
Kinds are all of them, the usual one first.
*/
func Kinds() []Kind {
	return []Kind{
		{KindGuide, "Guide", "how to do one task, step by step", true},
		{KindLaunch, "Launch", "what is new, why it helps and how to start", false},
		{KindWalkthrough, "Walkthrough", "a tour of a page or a dashboard: what each part says and is for", true},
		{KindExplainer, "Explainer", "how something works or why it matters, on slides", false},
		{KindComparison, "Comparison", "two things people mix up, and when to use which", false},
		{KindOverview, "Overview", "what a whole feature or product can do, for somebody new to it", false},
		{KindTeaser, "Teaser", "one problem and its answer in twenty seconds, at the top of an article", false},
	}
}

/*
FindKind finds a kind by its key.
*/
func FindKind(key string) (Kind, bool) {
	i := slices.IndexFunc(Kinds(), func(k Kind) bool { return k.Key == key })
	if i < 0 {
		return Kind{}, false
	}

	return Kinds()[i], true
}

/*
Look is what a video or a kind of video has different from the settings.
Empty leaves the setting. Music and Presenter may be "none". Presenter is
a name as a teammate says it, or what the settings hold.
*/
type Look struct {
	Voice    string `json:"voice,omitempty"`
	Language string `json:"language,omitempty"`
	Backdrop string `json:"backdrop,omitempty"`
	Captions string `json:"captions,omitempty"`
	Accent   string `json:"accent,omitempty"`
	Music    string `json:"music,omitempty"`

	Presenter      string `json:"presenter,omitempty"`
	PresenterPlace string `json:"presenter_place,omitempty"`
	PresenterStyle string `json:"presenter_style,omitempty"`
	CaptionFont    string `json:"caption_font,omitempty"`
	CaptionSize    string `json:"caption_size,omitempty"`
	CaptionColor   string `json:"caption_color,omitempty"`
	CaptionBox     string `json:"caption_box,omitempty"`
}

/*
NoMusic is what a look says to have a video without music.
*/
const NoMusic = "none"

/*
NoPresenter is what a look says to have a video with nobody on camera.
*/
const NoPresenter = "none"

/*
PresenterOpens is the way to appear in which the presenter only opens and
closes a video. In the others they are a host, as film.Stagings lists.
*/
const PresenterOpens = "opening"

/*
PresenterStyle is a way for the presenter to appear in a video.
*/
type PresenterStyle struct {
	Key   string
	Name  string
	About string
}

/*
PresenterStyles are all of them, the default first.
*/
func PresenterStyles() []PresenterStyle {
	return []PresenterStyle{
		{
			film.StagingPanel, "With a side panel",
			"Full screen, with their key points in a panel in your color. Your product fills the screen in between.",
		},
		{
			film.StagingDesk, "At a desk",
			"Filmed from two sides in your color. Beside your product at times, then your product fills the screen.",
		},
		{film.StagingBeside, "Beside the product", "In a card next to your product from start to end."},
		{film.StagingFront, "In front of the product", "Cut out, with your product behind them."},
		{film.StagingCorner, "In the corner", "Small, over a product that fills the screen."},
		{PresenterOpens, "Start and end only", "Your product or slides have the rest of the video to themselves."},
	}
}

/*
PresenterStyleKeys are the names of the ways to appear.
*/
func PresenterStyleKeys() []string {
	out := make([]string, 0, len(PresenterStyles()))
	for _, s := range PresenterStyles() {
		out = append(out, s.Key)
	}

	return out
}

/*
On lays a look over settings, all but who presents, which only
Preferences can look up. A look that names something that is no
longer there, such as a music file, changes nothing and says so.
*/
func (l Look) On(s Settings) (Settings, error) {
	next := s

	for _, f := range []struct {
		to   *string
		from string
	}{
		{&next.Voice, l.Voice},
		{&next.Language, l.Language},
		{&next.Backdrop, l.Backdrop},
		{&next.Captions, l.Captions},
		{&next.Accent, l.Accent},
		{&next.Music, l.Music},
		{&next.PresenterPlace, l.PresenterPlace},
		{&next.PresenterStyle, l.PresenterStyle},
		{&next.CaptionFont, l.CaptionFont},
		{&next.CaptionSize, l.CaptionSize},
		{&next.CaptionColor, l.CaptionColor},
		{&next.CaptionBox, l.CaptionBox},
	} {
		if f.from != "" {
			*f.to = f.from
		}
	}

	if next.Music == NoMusic {
		next.Music = ""
	}

	if err := next.check(); err != nil {
		return s, err
	}

	return next, nil
}

/*
Brief is what a video is made from besides a recording: the facts it may
tell, how this one is wanted, and how it looks. Slides is set for a video
that shows no product, so there is nothing to record, and Missing says
why when it was meant to show one.
*/
type Brief struct {
	Facts  string `json:"facts,omitempty"`
	Wishes string `json:"wishes,omitempty"`
	Look   Look   `json:"look"`
	Slides bool   `json:"slides,omitempty"`

	Missing string `json:"missing,omitempty"`
}

/*
BriefOf reads a video's brief.
*/
func BriefOf(row models.ArticleVideo) Brief {
	var out Brief

	_ = json.Unmarshal(row.Brief, &out)

	return out
}

/*
CanRemake reports whether a video can be made again: from its slides, or
from its steps in a product that is still connected.
*/
func CanRemake(row models.ArticleVideo) bool {
	if BriefOf(row).Slides {
		return true
	}

	_, err := RecipeOf(row)

	return err == nil && row.ConnectionID != nil
}
