/*
|--------------------------------------------------------------------------
| How Videos Are Wanted
|--------------------------------------------------------------------------
|
| A teammate says how they like their launch videos once, in the middle
| of talking about one, and expects the next to come out like that. So
| what they say is kept for the workspace by the kind of video, and every
| video of that kind is made with it, whoever asks.
|
*/

package operator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/dimmihq/dimmi/app/actions/videos"
	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/integrations/film"
	"github.com/dimmihq/dimmi/app/integrations/presenter"
	"github.com/dimmihq/dimmi/app/integrations/voice"
	"github.com/dimmihq/dimmi/app/support/prompts"
)

/*
The tools that keep how videos are wanted, and the prompts that say how
a kind is told.
*/
const (
	toolReadWishes = "read_video_preferences"
	toolSaveWishes = "save_video_preference"
	taskVideoForms = "operator/videos/"
	taskTour       = "operator/rehearse_tour"
)

/*
kindsInWords lists the kinds of video for a tool's description.
*/
func kindsInWords() string {
	out := make([]string, 0, len(videos.Kinds()))
	for _, k := range videos.Kinds() {
		out = append(out, k.Key+": "+k.For)
	}

	return strings.Join(out, ". ") + "."
}

/*
jsonList are words as a JSON list, for a tool's schema.
*/
func jsonList(words ...string) string {
	raw, _ := json.Marshal(words)

	return string(raw)
}

/*
kindKeys are the names of the kinds.
*/
func kindKeys() []string {
	out := make([]string, 0, len(videos.Kinds()))
	for _, k := range videos.Kinds() {
		out = append(out, k.Key)
	}

	return out
}

/*
lookSchema is the schema of what a video has different from the
workspace's settings, with everything there is to choose from.
*/
func lookSchema() string {
	var voices, languages, tracks, people, places, fonts []string
	for _, v := range voice.Voices() {
		voices = append(voices, v.Key)
	}
	for _, l := range voice.Languages() {
		languages = append(languages, l.Code)
	}
	for _, t := range videos.Tracks() {
		tracks = append(tracks, t.Key)
	}
	for _, p := range presenter.Presenters() {
		people = append(people, p.Name)
	}
	for _, p := range presenter.Places() {
		places = append(places, p.Key)
	}
	for _, f := range film.CaptionFonts() {
		fonts = append(fonts, f.Key)
	}
	field := func(name string, choices ...string) string {
		return fmt.Sprintf(`%q:{"type":"string","enum":%s}`, name, jsonList(choices...))
	}

	return `{"type":"object","description":"Only what differs from the workspace's video settings, and only when ` +
		`the teammate asked for it.","properties":{` + strings.Join([]string{
		field("voice", voices...), field("language", languages...), field("backdrop", film.Backdrops()...),
		field("captions", film.CaptionPlaces()...), field("music", append(tracks, videos.NoMusic, videos.OwnMusic)...),
		`"accent":{"type":"string","description":"The color of the video, such as #2563eb: ` +
			`highlights, clicks, the brand background and the light on the wall behind the presenter."}`,
		`"presenter":{"type":"string","description":"Who presents the video on camera: ` +
			strings.Join(people, ", ") + `, the name of a presenter the workspace made, or none for nobody. When the ` +
			`teammate wants a presenter and names nobody, pick one."}`,
		field("presenter_place", places...),
		`"presenter_style":{"type":"string","enum":` + jsonList(videos.PresenterStyleKeys()...) + `,"description":"` +
			`How the presenter appears. desk: at a desk with a laptop, filmed from two sides, beside the ` +
			`product for a while and gone when there is more to see. panel: standing, full screen, with what they ` +
			`list in a colored panel at their side, in turns with the product, which fills the screen. ` +
			`beside: in a card next to the product all the time. front: cut out, standing in front ` +
			`of the product all the time. corner: small in a corner ` +
			`all the time. opening: only as the video opens and closes, which costs least. When they ask for ` +
			`somebody who is always visible and ` +
			`say no more, beside."}`,
		field("caption_font", fonts...), field("caption_size", film.CaptionSizes()...),
		`"caption_color":{"type":"string","description":"The color of the caption words, such as #ffffff."}`,
		`"caption_box":{"type":"string","description":"The color of the box behind the caption words, or none."}`,
	}, ",") + `}}`
}

/*
wishTools are the tools that read and keep how videos are wanted.
*/
func (e *Engine) wishTools() []tool {
	return []tool{
		{
			spec: contracts.ToolSpec{
				Name: toolReadWishes,
				Description: "Read how this workspace wants its videos, by kind, as teammates said before. " +
					"make_video follows these by itself, so read them only to tell the teammate or to change them.",
				Schema: schema(`{"type":"object","properties":{}}`),
			}, handle: e.readWishes, mainOnly: true,
		},
		{
			spec: contracts.ToolSpec{
				Name: toolSaveWishes,
				Description: "Keep how the workspace wants a kind of video, for every next one. Call it on your own " +
					"when a teammate says how they like such videos, or gives feedback on one that would hold for " +
					"the next too, and tell them you will keep to it. Not for a wish about one video only: that goes " +
					"in make_video's wishes. It takes the place of what was kept for that kind, so send all of it.",
				Schema: schema(withKinds(`{"type":"object","required":["kind","wishes"],"properties":{
"kind":{"type":"string","enum":KINDS,"description":"The kind of `+
					`video they spoke of. every only when they said all videos, or named no kind."},
"wishes":{"type":"string","maxLength":2000,"description":"Everything the workspace wants for this kind, as short `+
					`plain instructions, one a line: length, how it opens and ends, what to show or leave out, tone, `+
					`words to use. The presenter and how they appear, background, voice, language, captions, `+
					`music and color go in `+
					`look and nowhere else: only from there do they work. Empty forgets it."},
"look":LOOK}}`, append(kindKeys(), videos.KindEvery))),
			}, handle: e.saveWishes, mainOnly: true,
		},
	}
}

/*
readWishes says how videos are wanted.
*/
func (e *Engine) readWishes(ctx context.Context, s *session, _ json.RawMessage) (result, error) {
	saved, err := e.Services.Videos.Settings.Presets(ctx, s.m)
	if err != nil {
		return result{}, err
	}
	s.wishesRead = true
	out := result{
		text: "Nothing is kept yet. Videos follow the usual form of their kind and the video settings.",
		step: Step{Tool: toolReadWishes, Summary: "Read how videos are wanted"},
	}
	if len(saved) == 0 {
		return out, nil
	}
	lines := make([]string, 0, len(saved))
	for _, p := range saved {
		lines = append(lines, presetInWords(p))
	}
	out.text = strings.Join(lines, "\n\n")

	return out, nil
}

/*
presetInWords is what is kept for one kind of video.
*/
func presetInWords(p videos.Preset) string {
	look, _ := json.Marshal(p.Look)

	return fmt.Sprintf("kind: %s\nwishes:\n%s\nlook: %s", p.Kind, p.Wishes, look)
}

/*
saveWishes keeps how a kind of video is wanted. What was kept before is
shown first, so that it is not lost by accident.
*/
func (e *Engine) saveWishes(ctx context.Context, s *session, args json.RawMessage) (result, error) {
	var in videos.Preset
	if err := errors.Join(decode(args, &in.Look), decode(args, &in)); err != nil {
		return result{}, err
	}
	settings := e.Services.Videos.Settings
	if misplaced := lookInWords(in); misplaced != "" && !s.lookAsked {
		s.lookAsked = true

		return result{}, fmt.Errorf("%w: nothing was kept yet. wishes speaks of the %s, and that works only from "+
			"look. Send it again with that in look and out of wishes; when look has nothing like it, send it as it was",
			errBadArguments, misplaced)
	}
	if !s.wishesRead {
		saved, err := settings.Presets(ctx, s.m)
		if err != nil {
			return result{}, err
		}
		s.wishesRead = true
		i := slices.IndexFunc(saved, func(p videos.Preset) bool { return p.Kind == in.Kind })
		if i >= 0 {
			return result{}, fmt.Errorf("%w: nothing was kept yet, because this kind already has the following. Send "+
				"it again with what still holds and what is new, in one:\n%s", errBadArguments, presetInWords(saved[i]))
		}
	}
	if kept := s.wishesKept; in.Kind == videos.KindEvery && kept != "" && kept != in.Kind {
		s.wishesKept = in.Kind

		return result{}, fmt.Errorf("%w: you just kept something for %s videos, and this would hold for all kinds. "+
			"Leave it when the teammate only spoke of %s videos. Send it again when they said all videos",
			errBadArguments, kept, kept)
	}
	/* The model takes "all our walkthroughs" for all videos, so it reads the words once more. */
	if in.Kind == videos.KindEvery && s.wishesKept == "" && !s.everyAsked {
		s.everyAsked = true

		return result{}, fmt.Errorf("%w: nothing was kept yet. every holds for all kinds of video. Read "+
			"again what the teammate said: when they named a kind, such as our launch videos or all walkthroughs, "+
			"send it with that kind. When they meant all videos or named none, send it as it was", errBadArguments)
	}
	if _, err := settings.SavePreset(ctx, s.m, in); err != nil {
		return result{}, err
	}
	s.wishesKept = in.Kind

	return result{
		text: "Kept. Every next video of this kind follows it." + e.keptPresenter(ctx, s, in.Look.Presenter),
		step: Step{Tool: toolSaveWishes, Summary: "Noted how you like " + kindInWords(in.Kind)},
	}, nil
}

/*
keptPresenter says what is missing before a kept presenter is in any
video, empty when nothing is.
*/
func (e *Engine) keptPresenter(ctx context.Context, s *session, who string) string {
	if who == "" || who == videos.NoPresenter {
		return ""
	}

	err := e.CheckPresenters(ctx, s.m.Workspace.ID)
	if !canTurnOn(err) {
		return ""
	}

	return " The presenter is in them only from when presenters are on. " + refusal(err) + " Tell the teammate so."
}

/*
lookInWords names a part of the look that a preference only has in words,
when they are English. The tool's description asks for the same in any
language.
*/
func lookInWords(p videos.Preset) string {
	parts := []struct{ name, says, kept string }{
		{"background", `backgrounds?|backdrops?`, p.Look.Backdrop},
		{"voice", `voices?`, p.Look.Voice},
		{"captions", `captions?|subtitles?`, p.Look.Captions + p.Look.CaptionFont + p.Look.CaptionSize +
			p.Look.CaptionColor + p.Look.CaptionBox},
		{"music", `music`, p.Look.Music},
		{"accent color", `(accent|theme|brand) colou?rs?`, p.Look.Accent},
		{"presenter", `presenters?`, p.Look.Presenter},
		{
			"presenter who stays in the picture, which is presenter_style",
			`(always|stays?|staying|keeps?|remains?|throughout|whole time)[^.]{0,40}(visible|on[- ` +
				`]screen|on camera|in the ` +
				`(picture|frame|corner))|(visible|on[- ]screen|on camera)[^.]{0,30}(always|throughout|whole|entire)`,
			p.Look.PresenterStyle,
		},
	}
	for _, part := range parts {
		if part.kept == "" && regexp.MustCompile(`(?i)\b(`+part.says+`)\b`).MatchString(p.Wishes) {
			return part.name
		}
	}

	return ""
}

/*
kindInWords is a kind as a teammate reads it.
*/
func kindInWords(key string) string {
	if key == videos.KindEvery {
		return "your videos"
	}

	return key + " videos"
}

/*
formOf is how a kind of video is told.
*/
func formOf(kind string) string {
	if _, ok := videos.FindKind(kind); !ok {
		kind = videos.KindGuide
	}

	return prompts.Task(taskVideoForms+kind, nil)
}

/*
tourOf is what the rehearsal of a video that teaches no task is told.
*/
func tourOf(kind string) string {
	if kind == videos.KindGuide {
		return ""
	}

	return prompts.Task(taskTour, nil)
}
