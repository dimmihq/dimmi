/*
|--------------------------------------------------------------------------
| Hosting
|--------------------------------------------------------------------------
|
| A presenter may stay in the picture for a whole video: they open it full
| screen, move aside to their laptop while the product is shown beside
| them, and close it full screen again. Every second of that is footage
| that is paid for, so it is only made for a teammate who asked for it,
| the script is kept short, and the footage is made last, once it is known
| to the second what the video is.
|
*/

package operator

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/dimmihq/dimmi/app/actions/videos"
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/integrations/film"
	"github.com/dimmihq/dimmi/app/integrations/presenter"
	"github.com/dimmihq/dimmi/app/integrations/recorder"
	"github.com/dimmihq/dimmi/app/integrations/voice"
)

/*
The most letters a video with a host says, about 45 seconds of speech,
the longest one that footage is made for, and how often a take is tried.
*/
const (
	maxHostedLetters = 700
	maxHostedSeconds = 90
	takeTries        = 2
)

/*
errTooLongToHost means a video would take more footage than anybody meant
to pay for.
*/
var errTooLongToHost = errors.New("operator: the video is too long to have its presenter in all of it")

/*
hosted reports whether the presenter stays in the picture.
*/
func (on filming) hosted() bool {
	return on.presents && on.settings.PresenterShown == videos.PresenterAlways
}

/*
checkHost refuses a look that keeps a presenter in the picture when it is
not known whom.
*/
func (e *Engine) checkHost(ctx context.Context, s *session, l videos.Look) error {
	if l.PresenterShown != videos.PresenterAlways || (l.Presenter != "" && l.Presenter != videos.NoPresenter) {
		return nil
	}
	settings, err := e.Services.Videos.Settings.Of(ctx, s.m.Workspace.ID)
	if err != nil {
		return err
	}
	if l.Presenter == "" && settings.Presenter != "" {
		return nil
	}

	return fmt.Errorf("%w: no video was started yet. presenter_shown is always and nobody presents. Name the "+
		"presenter in look too", errBadArguments)
}

/*
checkHosted refuses a script a host cannot carry: they open and close it
themselves, and it is short.
*/
func checkHosted(p film.Plan) error {
	var wrong []string
	if n := len(p.Scenes); n > 0 && (!p.Scenes[0].OnCamera || !p.Scenes[n-1].OnCamera) {
		wrong = append(wrong, "the first and the last scene are slides with on_camera set, since the presenter opens "+
			"and closes this video")
	}
	if n := len([]rune(strings.Join(p.Narration(), " "))); n > maxHostedLetters {
		wrong = append(wrong, fmt.Sprintf("all narrations together have %d letters at most, these have %d: say less, "+
			"in fewer looks", maxHostedLetters, n))
	}
	if len(wrong) == 0 {
		return nil
	}

	return fmt.Errorf("%w: %s", film.ErrPlan, strings.Join(wrong, "; "))
}

/*
host puts the presenter in all of a video that was spoken, and reports
whether it tried: a script that is too long, or has nobody on camera, is
left to be presented the usual way.
*/
func (e *Engine) host(ctx context.Context, s *session, script *recorder.Script, on filming) bool {
	plan := film.Plan{Scenes: slices.Clone(script.Plan.Scenes)}
	for i := range plan.Scenes {
		if plan.Scenes[i].OnCamera {
			plan.Scenes[i].Kind = film.SceneHost
		}
	}
	if !plan.Hosted() {
		return false
	}
	line := film.Cut(on.take, plan, script.Lines)
	if line.Length > maxHostedSeconds {
		unsaved(ctx, "presenter_too_long", errTooLongToHost)
		return false
	}
	who := e.onCamera(ctx, s, on.settings)
	if who == nil {
		return true
	}
	reels := line.Reels(plan, script.Lines, presenter.ReelMost)
	takes, ok := make([]presented, len(reels)), true
	var wg sync.WaitGroup
	var steps sync.Mutex
	for i, reel := range reels {
		wg.Go(func() {
			for range takeTries {
				takes[i] = who.take(ctx, reel, line.Said, script.Voices)
				steps.Lock()
				e.record(ctx, s, takes[i].step)
				steps.Unlock()
				if takes[i].step.err == nil || ctx.Err() != nil {
					return
				}
			}
		})
	}
	wg.Wait()
	footage := make([]recorder.Footage, 0, len(reels))
	for i, t := range takes {
		ok = ok && t.step.err == nil
		footage = append(footage, recorder.Footage{From: reels[i].From, Video: t.video})
	}
	if ok {
		script.Plan, script.Host = plan, footage
	}

	/* Without the footage the lines are narrated over their slides. More clips would only fail and cost again. */
	return true
}

/*
take makes the footage of one reel from the lines that are said in it.
*/
func (p *presenting) take(ctx context.Context, reel film.Reel, said []float64, voices [][]byte) presented {
	started, seconds := p.clock.Now(), reel.Until-reel.From
	var (
		at     []float64
		sounds [][]byte
	)
	for i, from := range said {
		if from >= reel.From && from < reel.Until {
			at, sounds = append(at, from-reel.From), append(sounds, voices[i])
		}
	}
	var made presenter.Clip
	sound, err := voice.Track(seconds, at, sounds)
	if err == nil {
		made, err = p.animator.Host(ctx, p.with, presenter.Hosting{
			Picture: p.picture, Seconds: seconds, Beats: reel.Beats, Sound: sound,
		})
	}

	return presented{video: made.Video, step: step{
		kind: enums.AIRunStepKindToolCall, name: "presenter_take", started: started,
		provider: paidTo(p.with, providerClip), cost: made.CostMicros,
		request: fmt.Sprintf("%.1f seconds from %.1f", seconds, reel.From), err: err,
	}}
}
