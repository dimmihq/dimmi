/*
|--------------------------------------------------------------------------
| Asking For A Video
|--------------------------------------------------------------------------
|
| A video starts as an order: its kind, what is recorded of the product,
| what may be told besides, and how the teammate wants this one. An order
| that shows no product is made of slides at once; any other is rehearsed
| in the product first.
|
*/

package operator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/dimmihq/dimmi/app/actions/videos"
	"github.com/dimmihq/dimmi/app/models"
	"github.com/dimmihq/dimmi/app/support/assistants"
)

/*
withKinds fills a schema in: KINDS with the kinds of video it takes, TOLD
with what each is for, and LOOK with the schema of a look. All of it is
dimmi's own text.
*/
func withKinds(text string, kinds []string) string {
	return strings.NewReplacer("KINDS", jsonList(kinds...), "TOLD", kindsInWords(), "LOOK", lookSchema()).Replace(text)
}

/*
makeVideoSchema is the schema of make_video.
*/
func makeVideoSchema() string {
	return withKinds(`{"type":"object","required":["kind","title"],"properties":{
"kind":{"type":"string","enum":KINDS,"description":"TOLD"},
"title":{"type":"string","maxLength":90,"description":"What the viewer learns, as the video's name, such as `+
		`'Move a task to another column'. Readers see it."},
"shows":{"type":"string","maxLength":800,"description":"What is recorded in the connected product, from start `+
		`to end. For a guide: the one task, where it starts, what is done and how the viewer sees that it worked. `+
		`For a walkthrough: the page and the parts of it to stop at. For the others: what to show of it at work. Say `+
		`how to do it when that matters, such as by dragging. Leave it out for a video of slides alone."},
"facts":{"type":"string","maxLength":6000,"description":"Everything the video may tell that is not on the recorded `+
		`screens, copied from the articles, the changelog or the teammate's words: what it is, why it matters, how `+
		`it works, who has it, limits. The writer of the video sees nothing else, and says nothing that is not here `+
		`or on the screens. Needed for every kind but a guide."},
"wishes":{"type":"string","maxLength":1000,"description":"How the teammate wants this one video, when they said so: `+
		`length, tone, what to leave out. Who presents, or that nobody does, and the voice, background, captions, `+
		`music and color go in look: only from there do they work. What the workspace `+
		`wants for every video of the kind is followed anyway."},
"look":LOOK,
"product":{"type":"string","description":"The name of the connected product, when there is more than one."},
"guidance":{"type":"string","maxLength":1000,"description":"Anything that helps find the way in the product, such as `+
		`which project to use as the example. Never a password."}}}`, kindKeys())
}

/*
videoOrder is a video as the model asks for one.
*/
type videoOrder struct {
	Product  string      `json:"product"`
	Kind     string      `json:"kind"`
	Title    string      `json:"title"`
	Shows    string      `json:"shows"`
	Facts    string      `json:"facts"`
	Wishes   string      `json:"wishes"`
	Look     videos.Look `json:"look"`
	Guidance string      `json:"guidance"`
}

/*
check refuses an order that says too little to make a video from.
*/
func (o *videoOrder) check() error {
	for _, text := range []*string{&o.Title, &o.Shows, &o.Facts, &o.Wishes, &o.Guidance} {
		*text = strings.TrimSpace(*text)
	}
	if o.Kind == "" {
		o.Kind = videos.KindGuide
	}
	kind, ok := videos.FindKind(o.Kind)
	switch {
	case !ok:
		return fmt.Errorf("%w: \"kind\" is one of %s", errBadArguments, strings.Join(kindKeys(), ", "))
	case o.Title == "":
		return fmt.Errorf("%w: \"title\" says what the video is called", errBadArguments)
	case kind.NeedsProduct && o.Shows == "":
		return fmt.Errorf("%w: a %s shows the product, so \"shows\" says what is recorded", errBadArguments, o.Kind)
	case o.Shows == "" && o.Facts == "":
		return fmt.Errorf("%w: \"facts\" holds what the video tells, copied from what you read", errBadArguments)
	}
	o.Title = strings.NewReplacer("[", "(", "]", ")", "\n", " ").Replace(truncate(o.Title, maxTitle))
	o.Shows, o.Facts = truncate(o.Shows, maxShows), truncate(o.Facts, maxFacts)
	o.Wishes, o.Guidance = truncate(o.Wishes, maxVideoWishes), truncate(o.Guidance, maxShotGuidance)

	return nil
}

/*
opening is the row a video starts as.
*/
func (o *videoOrder) opening(s *session) videos.Opening {
	return videos.Opening{
		Membership: s.m, RunID: &s.run.ID, Kind: o.Kind, Title: o.Title, Request: o.Shows,
		Brief: videos.Brief{Facts: o.Facts, Wishes: o.Wishes, Look: o.Look, Slides: o.Shows == ""},
	}
}

/*
askVideo opens a video and has it rehearsed, or made at once when it is
made of slides.
*/
func (e *Engine) askVideo(ctx context.Context, s *session, args json.RawMessage) (result, error) {
	if assistants.Asked(ctx) {
		return result{}, errAskedOutside
	}
	var in videoOrder
	/* A model puts what belongs in look beside it now and then. That counts too, and look wins. */
	if err := errors.Join(decode(args, &in.Look), decode(args, &in)); err != nil {
		return result{}, err
	}
	if err := in.check(); err != nil {
		return result{}, err
	}
	if misplaced := lookInWords(videos.Preset{Wishes: in.Wishes, Look: in.Look}); misplaced != "" && !s.lookAsked {
		s.lookAsked = true

		return result{}, fmt.Errorf("%w: no video was started yet. wishes speaks of the %s, and that works only from "+
			"look: a video without a presenter has \"none\" there. Send it again with that in look; when look has "+
			"nothing like it, send it as it was", errBadArguments, misplaced)
	}
	if len(s.reels) >= maxVideos {
		return result{}, fmt.Errorf("%w: this run already asked for %d videos; use the ones it has", errBadArguments,
			maxVideos)
	}
	if !e.CanFilm(ctx, s.m.Workspace.ID) {
		return result{}, errNoVoice
	}
	if err := e.Services.Videos.Settings.CheckLook(ctx, s.m, in.Look); err != nil {
		return result{}, err
	}
	if err := e.noPresenter(ctx, s, in.Look); err != nil {
		return result{}, err
	}
	if err := e.checkHost(ctx, s, in.Look); err != nil {
		return result{}, err
	}
	if err := e.allowVideo(ctx, s.m.Workspace.ID); err != nil {
		return result{}, fmt.Errorf("%w: no video was started. %s Write without one, and tell the teammate this",
			errBadArguments, refusal(err))
	}
	r, of, err := e.startVideo(ctx, s, in)
	if err != nil {
		return result{}, err
	}
	s.reels = append(s.reels, r)
	text := fmt.Sprintf("The video is being made in the background, %s. Put it in the article on a line of its own, "+
		"exactly like this:\n::embed[%s]{src=\"%s%s\"}\nDo other reading now if you have any, then call read_videos "+
		"before you write.", of, r.title, videoReference, r.id)

	return result{text: text, step: Step{Tool: toolMakeVideo, Summary: "Started a video, " + of}}, nil
}

/*
errNoVoice answers for a workspace no key gives a voice.
*/
var errNoVoice = fmt.Errorf("%w: there is no voice to speak the narration, so no video can be made. Write the article "+
	"without one, and tell the teammate that a Fish Audio or OpenRouter key under Settings, AI providers turns "+
	"videos on", errBadArguments)

/*
errAskedOutside answers for an ask that came from an assistant such as
Claude, whose store allows no connector that makes video with AI.
*/
var errAskedOutside = fmt.Errorf("%w: this was asked from an assistant outside dimmi, and videos are only made for "+
	"who asks in dimmi itself. Do not try again. Do the rest of the work, with screenshots when a product is "+
	"connected, and tell the teammate to open the article in dimmi and ask you there for the video", errBadArguments)

/*
errNothingToFilm answers for a workspace that connected no product.
*/
var errNothingToFilm = errors.New("no product is connected, so nothing can be recorded. When slides can tell this, " +
	"call make_video again without \"shows\" and with the \"facts\". Otherwise write without a video, and tell the " +
	"teammate that an admin can connect the product under Settings, Screenshots")

/*
startVideo starts a video and says what it is made from.
*/
func (e *Engine) startVideo(ctx context.Context, s *session, in videoOrder) (*reel, string, error) {
	v := e.Services.Videos
	opening := in.opening(s)
	if opening.Brief.Slides {
		row, err := v.Store.Open(ctx, opening)
		if err == nil {
			row, err = v.Store.Rehearsed(ctx, row, videos.Recipe{}, v.Push)
		}
		if err != nil {
			return nil, "", err
		}

		return newReel(row), "from slides", nil
	}
	if !e.canRehearse() {
		return nil, "", errNothingToFilm
	}
	conn, err := e.product(ctx, s, in.Product)
	if errors.Is(err, errNoProduct) {
		err = errNothingToFilm
	}
	if err != nil {
		return nil, "", err
	}
	opening.ConnectionID = &conn.ID
	row, err := v.Store.Open(ctx, opening)
	if err != nil {
		return nil, "", err
	}
	r := newReel(row)
	r.helper = e.startRehearsal(ctx, s, &browsing{conn: conn, guidance: in.Guidance, video: &rehearsal{row: row}})

	return r, "recorded in " + conn.Name, nil
}

/*
newReel is a video a run waits for.
*/
func newReel(row models.ArticleVideo) *reel {
	return &reel{id: models.PublicID(models.PrefixArticleVideo, row.ID), title: row.Title, row: row}
}
