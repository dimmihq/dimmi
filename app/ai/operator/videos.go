/*
|--------------------------------------------------------------------------
| Videos
|--------------------------------------------------------------------------
|
| A video is asked for like a screenshot, and made in two halves. A helper
| rehearses the task in a browser while the run goes on: that finds the
| steps, and it needs the run's own model and permissions. The rest is a
| job of its own, since it takes minutes and outlives the run: a machine
| films the steps, a model writes the narration from what was filmed, a
| voice speaks it, and the same machine puts it all together.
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
	"time"

	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/actions/products"
	"github.com/dimmihq/dimmi/app/actions/videos"
	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/integrations/film"
	"github.com/dimmihq/dimmi/app/integrations/recorder"
	"github.com/dimmihq/dimmi/app/integrations/voice"
	"github.com/dimmihq/dimmi/app/models"
)

/*
The names of the video tools, how many videos a run may ask for, how
long one is waited for and how often it is looked at.
*/
const (
	toolMakeVideo  = "make_video"
	toolReadVideos = "read_videos"
	maxVideos      = 3
	videoWait      = 12 * time.Minute
	videoPoll      = 3 * time.Second
	videoReference = "video:"
	maxTitle       = 90
	maxShows       = 800
	maxFacts       = 6000
	maxVideoWishes = 1000
)

/*
Videos is what making videos needs: where they are kept, the workspace's
settings for them, the machine that records, the voice, and what queues
the making of one inside a transaction. The rest puts a person on camera.
*/
type Videos struct {
	Store    *videos.Videos
	Settings *videos.Preferences
	Recorder Recorder
	Voice    Speaker
	Push     PushVideo

	Presenters *videos.Presenters
	Painter    Painter
	Animator   Animator
	Keys       PresenterKeys

	/* Refuses a workspace one more video, nil where nobody counts them. */
	Allowed func(ctx context.Context, workspaceID ids.UUID) error
}

/*
PushVideo queues the making of a rehearsed video.
*/
type PushVideo = videos.Push

/*
Recorder films a product and makes videos, as recorder.Client does.
*/
type Recorder interface {
	/*
		Configured reports whether there is a machine to ask.
	*/
	Configured() bool

	/*
		Film records steps under an id.
	*/
	Film(ctx context.Context, id string, in film.Shoot) (film.Take, error)

	/*
		Make turns a recording into its video and hands it to keep.
	*/
	Make(ctx context.Context, id string, in recorder.Script, keep func(recorder.Made) error) error

	/*
		Delete has the machine forget a recording.
	*/
	Delete(ctx context.Context, id string) error
}

/*
Speaker speaks narration, as voice.Client does.
*/
type Speaker interface {
	/*
		Configured reports whether a workspace has a voice to ask.
	*/
	Configured(ctx context.Context, workspaceID ids.UUID) bool

	/*
		Speak speaks one line.
	*/
	Speak(ctx context.Context, in voice.Speech) (voice.Spoken, error)
}

/*
hasRecorder reports whether this install can record. The tools need no
more: a workspace without a voice is told which key turns one on.
*/
func (e *Engine) hasRecorder() bool {
	v := e.Services.Videos

	return v != nil && v.Recorder != nil && v.Recorder.Configured()
}

/*
CanFilm reports whether videos can be made for a workspace.
*/
func (e *Engine) CanFilm(ctx context.Context, workspaceID ids.UUID) bool {
	v := e.Services.Videos

	return e.hasRecorder() && v.Voice != nil && v.Voice.Configured(ctx, workspaceID)
}

/*
canRehearse reports whether a video can show the product: a helper finds
the way through it in a browser first.
*/
func (e *Engine) canRehearse() bool {
	p := e.Services.Products

	return p != nil && p.Browser != nil && p.Browser.Configured()
}

/*
reel is one video a run asked for. Done closes once it was rehearsed or
given up on; row is read only after. A video of slides has no helper.
*/
type reel struct {
	id     string
	title  string
	row    models.ArticleVideo
	helper *helper
}

/*
videoTools are the tools that have videos made of a customer's product.
*/
func (e *Engine) videoTools() []tool {
	if !e.hasRecorder() {
		return nil
	}

	return append([]tool{
		{
			spec: contracts.ToolSpec{
				Name: toolMakeVideo,
				Description: "Have a short narrated video made for a help article: a real recording of the " +
					"customer's own product with a voice, zooms, highlights and captions, slides, or both, in the " +
					"workspace's own style. For a recording, a helper signs in with the workspace's test account and " +
					"works in the background. It returns the Markdown to put in the article. Call read_videos " +
					"before you write.",
				Schema: schema(makeVideoSchema()),
			}, handle: e.askVideo, mainOnly: true, alone: true, group: RoutineGroupKnowledge,
		},
		{
			spec: contracts.ToolSpec{
				Name: toolReadVideos,
				Description: "Wait for the videos you asked for, a few minutes each, and read what each shows: every " +
					"step with the exact labels on screen, and what the narrator says. Write the article's steps " +
					"from this. Says which could not be made and why.",
				Schema: schema(`{"type":"object","properties":{}}`),
			}, handle: e.readVideos, mainOnly: true, alone: true, group: RoutineGroupKnowledge,
		},
	}, e.wishTools()...)
}

/*
startRehearsal runs the helper beside the run that asked for it.
*/
func (e *Engine) startRehearsal(ctx context.Context, s *session, b *browsing) *helper {
	runCtx, cancel := context.WithTimeout(ctx, helperTimeout)
	h := &helper{cancel: cancel, done: make(chan struct{})}
	from := *s
	go func() {
		defer cancel()
		defer close(h.done)
		h.cost = e.rehearse(runCtx, &from, b)
	}()

	return h
}

/*
withoutVideo is what the writer does about a video that was not made.
*/
const withoutVideo = "Leave it out, and say nothing in the article about a video or why there is none: its readers " +
	"never knew of one. Tell the teammate why in your reply, with what they can do about it."

/*
readVideos waits for every video asked for so far and says what each
shows.
*/
func (e *Engine) readVideos(ctx context.Context, s *session, _ json.RawMessage) (result, error) {
	if len(s.reels) == 0 {
		return result{}, fmt.Errorf("%w: you have not asked for a video yet; call make_video first", errBadArguments)
	}
	var b strings.Builder
	made := 0
	for _, r := range s.reels {
		if err := e.awaitVideo(ctx, s, r); err != nil {
			return result{}, err
		}
		fmt.Fprintf(&b, "::embed[%s]{src=\"%s%s\"}\n", r.title, videoReference, r.id)
		if r.row.Status != videos.StatusReady {
			fmt.Fprintf(&b, "NOT made: %s\n%s\n\n", videoFailure(r.row), withoutVideo)

			continue
		}
		made++
		b.WriteString(toldVideo(r.row, e.CheckPresenters(ctx, s.m.Workspace.ID), e.Services.Videos.ownClips()) + "\n\n")
	}
	e.countReels(s)
	/* What a page of the product says is not the teammate's word, so nothing it led to applies on its own. */
	s.tainted = true
	summary := fmt.Sprintf("Made %d of %d videos", made, len(s.reels))
	if len(s.reels) == 1 && made == 1 {
		summary = "Made the video"
	}

	return result{text: strings.TrimSpace(b.String()), step: Step{Tool: toolReadVideos, Summary: summary}}, nil
}

/*
videoFailure says why a video is not there.
*/
func videoFailure(row models.ArticleVideo) string {
	if row.Status == videos.StatusFailed {
		return deref(row.Failure)
	}

	return "it is still being made; it can be added to the article later"
}

/*
awaitVideo waits until a video is made or given up on, or for as long as
a run waits for one, and shows the teammate where it is.
*/
func (e *Engine) awaitVideo(ctx context.Context, s *session, r *reel) error {
	if r.helper != nil {
		select {
		case <-r.helper.done:
		case <-ctx.Done():
			return fmt.Errorf("wait for a video: %w", ctx.Err())
		}
	}
	shown := ""
	for until := e.Clock.Now().Add(videoWait); ; {
		row, err := e.Services.Videos.Store.Find(ctx, s.m.Workspace.ID, r.row.ID)
		if err != nil {
			return err
		}
		r.row = row
		if row.Status == videos.StatusReady || row.Status == videos.StatusFailed || !e.Clock.Now().Before(until) {
			return nil
		}
		if at := videoProgress(row.Status); at != "" && at != shown {
			shown = at
			e.publishStep(ctx, s, Step{Tool: toolReadVideos, Summary: at, OK: true})
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for a video: %w", ctx.Err())
		case <-e.Clock.After(videoPoll):
		}
	}
}

/*
videoProgress is where a video is, as the teammate reads it.
*/
func videoProgress(status string) string {
	switch status {
	case videos.StatusRecording:
		return "Recording the product"
	case videos.StatusWriting:
		return "Writing the narration"
	case videos.StatusSpeaking:
		return "Recording the voice"
	case videos.StatusRendering:
		return "Putting the video together"
	}

	return ""
}

/*
ownClips reports whether the workspace's own provider makes the clips of a
presenter.
*/
func (v *Videos) ownClips() bool { return v.Keys != nil && v.Keys.NeedOwn() }

/*
toldVideo is what the writer reads of a video: its steps, how it ended
and what is said in it. Unpresented is why the workspace has no presenters,
nil when it has them, and ownClips says that their own provider makes the
clips.
*/
func toldVideo(row models.ArticleVideo, unpresented error, ownClips bool) string {
	var (
		out  strings.Builder
		plan film.Plan
	)
	_ = json.Unmarshal(row.Plan, &plan)
	fmt.Fprintf(&out, "Length: %.0f seconds\n", row.Seconds)
	if recipe, err := videos.RecipeOf(row); err == nil {
		fmt.Fprintf(&out, "Starts on: %s\nSteps in it: %s\n", recipe.Start, stepsInWords(recipe.Steps))
	}
	if why := videos.BriefOf(row).Missing; why != "" {
		out.WriteString("Told on slides, because the product could not be shown: " + untrusted(why) +
			"\nTell the teammate so, with what they can do about it. The article does not mention it.\n")
	}
	switch missed := missedPresenter(row, plan); {
	case missed && canTurnOn(unpresented):
		out.WriteString("The presenter of the video settings is not in it. " + refusal(unpresented) +
			" Tell the teammate so.\n")
	case missed && ownClips:
		where := "not in it at all"
		if slices.ContainsFunc(plan.Scenes, showsPresenter) {
			where = "in only a part of it"
		}
		out.WriteString("The presenter is " + where + ": the workspace's own OpenRouter or Meta key made no " +
			"clip, so the voice speaks over slides there. A key can be valid while its account cannot pay. Your " +
			"answer has to tell the teammate to check billing and credit with that provider, then ask for the " +
			"video again.\n")
	case missed:
		out.WriteString("The presenter is not in it, or not in all of it: they could not be put on camera, so the " +
			"voice speaks over slides there. Tell the teammate so. They can ask for the video again later.\n")
	}
	out.WriteString("The narrator says: " + untrusted(strings.Join(plan.Narration(), " ")))

	return out.String()
}

/*
missedPresenter reports whether a video lacks the presenter it was meant
to have, in one scene or in all.
*/
func missedPresenter(row models.ArticleVideo, plan film.Plan) bool {
	var style videos.Settings
	_ = json.Unmarshal(row.Style, &style)
	if style.Presenter != "" && !slices.ContainsFunc(plan.Scenes, isOnCamera) {
		return true
	}

	return slices.ContainsFunc(plan.Scenes, func(s film.Scene) bool {
		return s.OnCamera && !showsPresenter(s)
	})
}

/*
stepsInWords says steps with the words a reader sees on the screen.
*/
func stepsInWords(steps []products.Step) string {
	out := make([]string, 0, len(steps))
	for _, st := range steps {
		out = append(out, stepInWords(st))
	}

	return strings.Join(out, ", then ")
}

/*
stepInWords says one step.
*/
func stepInWords(st products.Step) string {
	switch st.Do {
	case "open":
		return "open " + st.Address
	case film.DoPress:
		return "press " + st.Key
	case film.DoScroll:
		return "scroll " + st.Key
	case film.DoType:
		return "type " + untrusted(fmt.Sprintf("%q", st.Text)) + " into " + seen(*st.Target, st.Label)
	case film.DoChoose:
		return "choose " + untrusted(fmt.Sprintf("%q", st.Text)) + " in " + seen(*st.Target, st.Label)
	case film.DoDrag:
		return "drag " + seen(*st.Target, st.Label) + " onto " + seen(*st.Onto, st.OntoLabel)
	default:
		return st.Do + " " + seen(*st.Target, st.Label)
	}
}

/*
countReels adds what finished helpers cost to a routine's run, each once.
*/
func (e *Engine) countReels(s *session) {
	for _, r := range s.reels {
		if r.helper == nil {
			continue
		}
		select {
		case <-r.helper.done:
			if !r.helper.counted && s.routine != nil {
				s.routine.addCost(r.helper.cost)
			}
			r.helper.counted = true
		default:
		}
	}
}

/*
closeReels ends the rehearsals still at work once the run is over. A
video that was rehearsed goes on without the run.
*/
func (e *Engine) closeReels(s *session) {
	if s.browse != nil || s.sub != nil {
		return
	}
	for _, r := range s.reels {
		if r.helper != nil {
			r.helper.cancel()
			<-r.helper.done
		}
	}
	e.countReels(s)
}

/*
videoPattern finds the videos an article names by their row.
*/
var videoPattern = regexp.MustCompile(videoReference + `([a-z]+[0-9a-z_]*)`)

/*
videoLine is an article's line of a video, however its end was written.
*/
var videoLine = regexp.MustCompile(`(?m)^[ \t]*::embed\[((?:\\.|[^\]\\\n])*)\][^\n]*?` + videoReference +
	`([a-z]+[0-9a-z_]*)[^\n]*$`)

/*
wholeVideoLines writes each line of a video as it has to be. A model
copies it by hand, and one quote it forgets would show readers the code
instead of the video.
*/
func wholeVideoLines(body string) string {
	return videoLine.ReplaceAllString(body, `::embed[$1]{src="`+videoReference+`$2"}`)
}

/*
placeVideos puts the address of each video an article names in place of
its name. An article that names one that is not there is refused.
*/
func (e *Engine) placeVideos(ctx context.Context, s *session, body string) (string, error) {
	body = wholeVideoLines(body)
	for _, m := range videoPattern.FindAllStringSubmatch(body, -1) {
		row, err := e.videoRow(ctx, s, m[1])
		if err != nil {
			return body, err
		}
		if videos.PathOf(row) == "" {
			return body, fmt.Errorf("%w: the video %s was not made: %s. Leave its line out and send this again",
				errBadArguments, m[1], videoFailure(row))
		}
		body = strings.ReplaceAll(body, m[0], videos.PathOf(row))
	}

	return body, nil
}

/*
videoRow is the video a name stands for, once it is made.
*/
func (e *Engine) videoRow(ctx context.Context, s *session, id string) (models.ArticleVideo, error) {
	for _, r := range s.reels {
		if r.id == id {
			err := e.awaitVideo(ctx, s, r)

			return r.row, err
		}
	}
	none := fmt.Errorf("%w: there is no video %s; copy the line make_video returned", errBadArguments, id)
	key, err := e.publicID(id, models.PrefixArticleVideo)
	if err != nil || e.Services.Videos == nil {
		return models.ArticleVideo{}, none
	}
	row, err := e.Services.Videos.Store.Show(ctx, s.m, key)
	if errors.Is(err, exceptions.ErrNotFound) {
		return row, none
	}

	return row, err
}
