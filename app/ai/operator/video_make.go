/*
|--------------------------------------------------------------------------
| Making A Video
|--------------------------------------------------------------------------
|
| The second half of a video, as a job: the steps are filmed, the script
| is written from what was filmed, each scene is spoken, and the recorder
| puts it together. It is a run of its own whose models and voice are
| billed at cost. When the product signed the test account out, or a step
| is no longer there, it signs in once more and tries again before it
| gives up with a reason a teammate can act on.
|
*/

package operator

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/fault"
	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/actions/products"
	"github.com/dimmihq/dimmi/app/actions/videos"
	"github.com/dimmihq/dimmi/app/auth/authz"
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/integrations/film"
	"github.com/dimmihq/dimmi/app/integrations/recorder"
	"github.com/dimmihq/dimmi/app/integrations/voice"
	"github.com/dimmihq/dimmi/app/models"
)

/*
filming is what the making of a video holds between its parts.
*/
type filming struct {
	job      string
	conn     models.ProductConnection
	recipe   videos.Recipe
	brief    videos.Brief
	settings videos.Settings
	wishes   []string
	take     film.Take
	presents bool
}

/*
MakeVideo makes a video that was rehearsed. A video that cannot be made
is marked with the reason, which is no error of the job; the job only
fails when it was stopped, so that it runs again.
*/
func (e *Engine) MakeVideo(ctx context.Context, workspaceID, videoID ids.UUID) error {
	e.prepare()
	v := e.Services.Videos
	row, err := v.Store.Find(ctx, workspaceID, videoID)
	if errors.Is(err, exceptions.ErrNotFound) {
		return nil
	}
	if err != nil || row.Status == videos.StatusReady || row.Status == videos.StatusFailed {
		return err
	}
	s, err := e.openMaking(ctx, row)
	if err == nil {
		err = e.make(ctx, s, row)
		e.closeMaking(context.WithoutCancel(ctx), s, err)
	}
	if ctx.Err() != nil {
		return fmt.Errorf("make a video: %w", ctx.Err())
	}
	if err == nil {
		return nil
	}
	unsaved(ctx, "video_failed", err)
	_, err = v.Store.Fail(ctx, row, plainVideo(err))
	return err
}

/*
RemakeVideo queues a new recording of a video's steps, with the product
and the settings as they are now.
*/
func (e *Engine) RemakeVideo(ctx context.Context, m authz.Membership, id ids.UUID) (models.ArticleVideo, error) {
	if !e.CanFilm(ctx, m.Workspace.ID) {
		return models.ArticleVideo{}, ErrNoVideos
	}
	if err := e.allowVideo(ctx, m.Workspace.ID); err != nil {
		return models.ArticleVideo{}, err
	}
	v := e.Services.Videos
	return v.Store.Again(ctx, m, id, v.Push)
}

/*
ErrNoVideos refuses a video on an install that cannot make any.
*/
var ErrNoVideos = fault.New(fault.Conflict, "videos_not_configured",
	"Videos need a recorder on this install, and a Fish Audio or OpenRouter key under Settings, AI providers.")

/*
openMaking opens the run a video is made in, as the workspace's owner.
*/
func (e *Engine) openMaking(ctx context.Context, row models.ArticleVideo) (*session, error) {
	s := &session{}
	err := e.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		var err error
		s.m, err = ownerMembership(ctx, models.New(tx), row.WorkspaceID)
		return err
	})
	if err != nil {
		return nil, err
	}
	if s, err = e.unasked(ctx, s.m); err != nil {
		return nil, err
	}
	s.model, s.making, s.question = lightModel(s), true, "Making a video: "+row.Title
	err = e.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		var err error
		s.run, err = e.startRun(ctx, models.New(tx), s)
		return err
	})
	return s, err
}

/*
closeMaking closes the run and counts what it cost.
*/
func (e *Engine) closeMaking(ctx context.Context, s *session, failed error) {
	if failed != nil {
		s.failure = failed
	}
	err := e.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		if err := e.finishRun(ctx, models.New(tx), s, statusOf(failed)); err != nil {
			return err
		}
		return addSpend(ctx, tx, e, s)
	})
	unsaved(ctx, "run_save_failed", err)
}

/*
make takes a video through all its parts.
*/
func (e *Engine) make(ctx context.Context, s *session, row models.ArticleVideo) error {
	v := e.Services.Videos
	on, err := e.setUp(ctx, s, row)
	if err != nil {
		return err
	}
	defer func() {
		after, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		defer cancel()
		unsaved(after, "recording_delete_failed", v.Recorder.Delete(after, on.job))
	}()
	row, plan, err := e.filmed(ctx, s, row, &on)
	if err != nil {
		return err
	}
	if row, err = v.Store.Move(ctx, row, videos.StatusSpeaking); err != nil {
		return err
	}
	script, err := e.speak(ctx, s, plan, on)
	if err != nil {
		return err
	}
	if row, err = v.Store.Move(ctx, row, videos.StatusRendering); err != nil {
		return err
	}
	/* Only the plan is kept while the video is made: the sound and the footage are large. */
	plan = script.Plan
	err = v.Recorder.Make(ctx, on.job, script, func(made recorder.Made) error {
		_, err := v.Store.Finish(ctx, row, videos.Made{
			Video: made.Video, Poster: made.Poster, Captions: made.Captions, Seconds: made.Seconds, Plan: plan,
			Settings: on.settings,
		})
		return err
	})
	if err != nil {
		return err
	}
	/* The video is there by now, so it counts even when the job is being stopped. */
	e.countVideo(context.WithoutCancel(ctx), s)
	return nil
}

/*
filmed records a video and has its script written; one of slides has the
script only. When the recording ends without the result, it is taken once
more with the steps the rehearsal left out.
*/
func (e *Engine) filmed(ctx context.Context, s *session, row models.ArticleVideo, on *filming) (
	models.ArticleVideo, film.Plan, error,
) {
	v := e.Services.Videos
	if on.brief.Slides {
		row, err := v.Store.Move(ctx, row, videos.StatusWriting)
		if err != nil {
			return row, film.Plan{}, err
		}
		plan, err := e.script(ctx, s, row, *on)

		return row, plan, err
	}
	for {
		var (
			plan film.Plan
			err  error
		)
		if row, err = v.Store.Move(ctx, row, videos.StatusRecording); err != nil {
			return row, plan, err
		}
		if err := e.film(ctx, s, on); err != nil {
			return row, plan, err
		}
		if row, err = v.Store.Move(ctx, row, videos.StatusWriting); err != nil {
			return row, plan, err
		}
		plan, err = e.script(ctx, s, row, *on)
		if !errors.Is(err, errNoResult) || len(on.recipe.Full) == 0 {
			return row, plan, err
		}
		on.recipe.Steps, on.recipe.Full = on.recipe.Full, nil
	}
}

/*
setUp reads what a video is made with.
*/
func (e *Engine) setUp(ctx context.Context, s *session, row models.ArticleVideo) (filming, error) {
	on := filming{job: ids.New().String(), brief: videos.BriefOf(row)}
	var err error
	if on.settings, on.wishes, err = e.Services.Videos.Settings.For(ctx, row); err != nil {
		return on, err
	}
	if on.settings.Presenter != "" {
		err := e.CheckPresenters(ctx, row.WorkspaceID)
		on.presents = err == nil
		/* Turned off is what the workspace wants, so nobody is missing from the video. */
		if errors.Is(err, videos.ErrPresentersOff) {
			on.settings.Presenter = ""
		}
	}
	if on.brief.Slides {
		return on, nil
	}
	if on.recipe, err = videos.RecipeOf(row); err != nil {
		return on, err
	}
	if row.ConnectionID == nil {
		return on, ErrNoConnection
	}
	on.conn, err = e.Services.Products.Connections.Show(ctx, s.m, *row.ConnectionID)
	if errors.Is(err, exceptions.ErrNotFound) {
		return on, ErrNoConnection
	}
	if err != nil {
		return on, err
	}
	if on.recipe.Changes && !on.conn.AllowChanges {
		return on, errMayNotChange
	}
	return on, nil
}

/*
film records the steps. When one of them is lost it signs in again and
walks the longer way, if the rehearsal left something out.
*/
func (e *Engine) film(ctx context.Context, s *session, on *filming) error {
	err := e.shoot(ctx, on)
	if !errors.Is(err, recorder.ErrLost) || ctx.Err() != nil {
		return err
	}
	if err := e.signInAgain(ctx, s, on); err != nil {
		return err
	}
	if len(on.recipe.Full) > 0 {
		on.recipe.Steps, on.recipe.Full = on.recipe.Full, nil
	}
	return e.shoot(ctx, on)
}

/*
shoot has the recorder film the steps as they are now.
*/
func (e *Engine) shoot(ctx context.Context, on *filming) error {
	stored, err := products.OpenSession(ctx, e.Services.Products.Keys, on.conn)
	if err != nil {
		return err
	}
	on.job = ids.New().String()
	on.take, err = e.Services.Videos.Recorder.Film(ctx, on.job, film.Shoot{
		Start: on.recipe.Start, Steps: toFilm(on.recipe.Steps), Undo: toFilm(on.recipe.Undo),
		Hosts: products.Hosts(on.conn), Changes: on.conn.AllowChanges, SignedIn: stored,
	})
	if err == nil && on.take.Unrestored != "" {
		unsaved(ctx, "product_not_put_back", errors.New(on.take.Unrestored))
	}
	return err
}

/*
toFilm are kept steps as the recorder takes them.
*/
func toFilm(steps []products.Step) []film.Step {
	out := make([]film.Step, 0, len(steps))
	for _, st := range steps {
		out = append(out, film.Step{
			Do: st.Do, Address: st.Address, Key: st.Key, Text: st.Text, Target: st.Target, Onto: st.Onto,
		})
	}
	return out
}

/*
signInAgain makes sure the test account is signed in, the way testing a
connection does.
*/
func (e *Engine) signInAgain(ctx context.Context, s *session, on *filming) error {
	secrets, err := products.OpenSecrets(ctx, e.Services.Products.Keys, on.conn)
	if err != nil || (on.conn.Username == nil && secrets.Password == "") {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, helperTimeout)
	defer cancel()
	b := &browsing{conn: on.conn, onlySignIn: true}
	e.browse(ctx, s, b)
	if b.signing || b.unopened != "" {
		return errSignedOut
	}
	on.conn, err = e.Services.Products.Connections.Show(ctx, s.m, on.conn.ID)
	return err
}

/*
speak has every scene spoken and gathers what the recorder makes the
video from. What the voice cost is a step of the run.
*/
func (e *Engine) speak(ctx context.Context, s *session, plan film.Plan, on filming) (recorder.Script, error) {
	v, as := e.Services.Videos, on.settings
	out := recorder.Script{Plan: plan, Style: as.Style()}
	for _, scene := range plan.Scenes {
		started := e.Clock.Now()
		said, err := v.Voice.Speak(ctx, voice.Speech{
			WorkspaceID: s.m.Workspace.ID,
			Text:        scene.Narration, Voice: as.Voice, Language: as.Language, Pronunciations: as.Pronunciations,
		})
		e.record(ctx, s, step{
			kind: enums.AIRunStepKindToolCall, name: "voice", started: started, provider: voice.Provider,
			cost: said.CostMicros, request: scene.Narration, err: err,
		})
		if err != nil {
			return out, errors.Join(errVoice, err)
		}
		out.Lines, out.Voices = append(out.Lines, said.Line), append(out.Voices, said.Sound)
	}
	if !on.hosted() || !e.host(ctx, s, &out, on) {
		as.PresenterStyle = videos.PresenterOpens
		e.present(ctx, s, &out, as)
	}
	var err error
	out.Music, err = v.Settings.Music(ctx, as)
	return out, err
}

/*
The reasons a video cannot be made that a teammate can do something
about.
*/
var (
	errMayNotChange = errors.New("its steps save something in the product, and Operator may only look there. An " +
		"admin can turn on \"Allow changes in this account\" for the product under Settings, Screenshots")
	errSignedOut = errors.New("the test account could not sign in. Check it under Settings, Screenshots")
	errVoice     = errors.New("the voice could not be recorded. Try again in a little while")
)

/*
plainVideo says why a video could not be made, in words for a teammate.
*/
func plainVideo(err error) string {
	for _, known := range []error{errMayNotChange, errSignedOut, errVoice} {
		if errors.Is(err, known) {
			return known.Error()
		}
	}
	switch {
	case errors.Is(err, recorder.ErrLost):
		return "the product did not show what one of the steps needs when it was recorded. Ask for the video again"
	case errors.Is(err, errNoResult):
		return "the recording ended without showing the result. Ask for the video again"
	case errors.Is(err, errNoScript):
		return "no narration fit the recording. Ask for the video again"
	case errors.Is(err, ErrNoConnection), errors.Is(err, ErrNoModel), errors.Is(err, ErrCapped),
		errors.Is(err, ErrNoBrowser), errors.Is(err, videos.ErrNoRecipe):
		return strings.TrimSpace(refusal(err))
	default:
		return "something went wrong while it was recorded. Ask for it again in a little while"
	}
}
