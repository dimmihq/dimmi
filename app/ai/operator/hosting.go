/*
|--------------------------------------------------------------------------
| Hosting
|--------------------------------------------------------------------------
|
| A presenter who hosts a video opens and closes it and is somewhere in it
| while the product is shown: at a desk seen from two sides, beside it, in
| front of it or in its corner. Every second they are seen is footage that
| is paid for, so it is only ordered for those, the script says little on
| camera, and it is made last, once it is known to the second what the
| video is.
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
	"unicode/utf8"

	"github.com/dimmihq/dimmi/app/actions/videos"
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/integrations/film"
	"github.com/dimmihq/dimmi/app/integrations/presenter"
	"github.com/dimmihq/dimmi/app/integrations/recorder"
	"github.com/dimmihq/dimmi/app/integrations/voice"
)

/*
The most letters a video says whose host never leaves the picture, about
45 seconds of speech, and the most a host says on camera when they do, at a
desk and with a panel. The most that is said before a host with a panel comes
back, about 20 seconds. The most seconds of footage one video gets, and how
often a take is tried.
*/
const (
	maxHostedLetters = 700
	maxDeskLetters   = 420
	maxPanelLetters  = 560
	maxAwayLetters   = 340
	maxHostedSeconds = 90
	takeTries        = 2
)

/*
errTooLongToHost means a video would take more footage than anybody meant
to pay for.
*/
var errTooLongToHost = errors.New("operator: the presenter would be on screen for too long")

/*
hosted reports whether the presenter takes part in all of the video.
*/
func (on filming) hosted() bool {
	return on.presents && on.settings.PresenterStyle != videos.PresenterOpens
}

/*
checkHost refuses a look that says how a presenter appears when it is not
known who.
*/
func (e *Engine) checkHost(ctx context.Context, s *session, l videos.Look) error {
	if l.PresenterStyle == "" || l.Presenter != "" {
		return nil
	}
	settings, err := e.Services.Videos.Settings.Of(ctx, s.m.Workspace.ID)
	if err != nil {
		return err
	}
	if settings.Presenter != "" {
		return nil
	}

	return fmt.Errorf("%w: no video was started yet. look has a presenter_style and nobody presents. Name the "+
		"presenter in look too", errBadArguments)
}

/*
checkHosted refuses a script a host cannot carry: they open and close it
themselves, and say little.
*/
func checkHosted(p film.Plan, staging string) error {
	var wrong []string
	if n := len(p.Scenes); n > 0 && (!p.Scenes[0].OnCamera || !p.Scenes[n-1].OnCamera) {
		wrong = append(wrong, "the first and the last scene are slides with on_camera set, since the presenter opens "+
			"and closes this video")
	}
	if staging == film.StagingPanel && !slices.ContainsFunc(p.Scenes, lists) {
		wrong = append(wrong, "one scene on camera at least has a slide with points, which stand in the panel beside "+
			"the presenter as they list them. Write the narration of that scene anew around its points")
	}
	if staging == film.StagingPanel {
		wrong = append(wrong, away(p)...)
	}
	if most := onCameraMost(staging); most > 0 {
		if !slices.ContainsFunc(p.Scenes, func(s film.Scene) bool { return !isOnCamera(s) }) {
			wrong = append(wrong, "between the lines on camera the viewer sees the product or slides: add scenes "+
				"without on_camera that show how it works")
		}
		if n := letters(p, isOnCamera); n > most {
			wrong = append(wrong, fmt.Sprintf("the narrations on camera together have %d letters at most, these have "+
				"%d: say less there", most, n))
		}
	} else if n := letters(p, func(film.Scene) bool { return true }); n > maxHostedLetters {
		wrong = append(wrong, fmt.Sprintf("all narrations together have %d letters at most, these have %d: say less, "+
			"in fewer looks", maxHostedLetters, n))
	}
	if len(wrong) == 0 {
		return nil
	}

	return fmt.Errorf("%w: %s", film.ErrPlan, strings.Join(wrong, "; "))
}

/*
away names the scenes in which the viewer misses the presenter for too
long.
*/
func away(p film.Plan) []string {
	var wrong []string
	from, said := 0, 0
	for i, s := range p.Scenes {
		if !s.OnCamera {
			said += utf8.RuneCountInString(s.Narration)

			continue
		}
		if said > maxAwayLetters {
			wrong = append(wrong, fmt.Sprintf("scenes %d to %d say %d letters without the presenter, %d at most: put "+
				"a slide scene with on_camera between two of them, where the presenter says why the next part matters "+
				"or lists what to know, or say less", from+1, i, said, maxAwayLetters))
		}
		from, said = i+1, 0
	}

	return wrong
}

/*
onCameraMost is how many letters are said on camera when the presenter
leaves the picture in between, zero when they never do.
*/
func onCameraMost(staging string) int {
	switch staging {
	case film.StagingDesk:
		return maxDeskLetters
	case film.StagingPanel:
		return maxPanelLetters
	default:
		return 0
	}
}

/*
lists reports whether the presenter lists something in a scene.
*/
func lists(s film.Scene) bool {
	return s.OnCamera && s.Slide != nil && len(s.Slide.Points) > 0
}

/*
letters counts what some of the scenes say.
*/
func letters(p film.Plan, which func(film.Scene) bool) int {
	n := 0
	for _, s := range p.Scenes {
		if which(s) {
			n += len([]rune(s.Narration))
		}
	}

	return n
}

/*
host puts the presenter in a video that was spoken, and reports whether it
tried: one that would take too much footage, or has nobody on camera, is
left to be presented at its start and its end.
*/
func (e *Engine) host(ctx context.Context, s *session, script *recorder.Script, on filming) bool {
	staging := on.settings.PresenterStyle
	plan := script.Plan.Staged(staging, script.Lines)
	if !plan.Hosted() {
		return false
	}
	style := script.Style
	style.Staging = staging
	line := film.Cut(style, on.take, plan, script.Lines)
	reels := line.Reels(plan, script.Lines, staging, presenter.ReelMost)
	seconds := 0.0
	for _, r := range reels {
		seconds += r.Seconds()
	}
	if seconds > maxHostedSeconds {
		unsaved(ctx, "presenter_too_long", errTooLongToHost)
		return false
	}
	who := e.onCamera(ctx, s, on.settings)
	if who == nil {
		return true
	}
	track, err := voice.Track(line.Length, line.Said, script.Voices)
	if err != nil {
		unsaved(ctx, "presenter_unheard", err)
		return true
	}
	if len(film.Cameras(reels)) > 1 {
		e.turn(ctx, s, who)
	}
	footage, ok := e.takes(ctx, s, who, shooting{reels: reels, track: track, staging: staging})
	if ok {
		script.Plan, script.Host, script.Style.Staging = plan, footage, staging
		/* The desk is in the color of the video, and so is what is around the product. */
		if staging == film.StagingDesk && script.Style.Backdrop == film.BackdropSoft {
			script.Style.Backdrop = film.BackdropBrand
		}
	}

	/* Without the footage the lines are narrated over their slides. More clips would only fail and cost again. */
	return true
}

/*
turn draws the presenter as the second camera sees them. Without that
picture the front camera films everything.
*/
func (e *Engine) turn(ctx context.Context, s *session, who *presenting) {
	started := e.Clock.Now()
	drawn, err := e.Services.Videos.Painter.Turn(ctx, who.painted, who.picture)
	e.record(ctx, s, step{
		kind: enums.AIRunStepKindToolCall, name: "presenter_second_camera", started: started,
		provider: paidTo(who.painted, providerPicture), cost: drawn.CostMicros, request: "the side", err: err,
	})
	if err == nil {
		who.side = drawn.Pictures[0]
	}
}

/*
shooting is all footage a video needs, and its narration as one sound.
*/
type shooting struct {
	reels   []film.Reel
	track   []byte
	staging string
}

/*
takes makes the footage of all reels at once, and reports whether none is
missing.
*/
func (e *Engine) takes(ctx context.Context, s *session, who *presenting, all shooting) ([]recorder.Footage, bool) {
	made := make([]presented, len(all.reels))
	var wg sync.WaitGroup
	var steps sync.Mutex
	for i, reel := range all.reels {
		wg.Go(func() {
			for range takeTries {
				made[i] = who.take(ctx, presenter.Hosting{Staging: all.staging, Number: i, Reel: reel}, all.track)
				steps.Lock()
				e.record(ctx, s, made[i].step)
				steps.Unlock()
				if made[i].step.err == nil || ctx.Err() != nil {
					return
				}
			}
		})
	}
	wg.Wait()
	ok := true
	footage := make([]recorder.Footage, 0, len(all.reels))
	for i, m := range made {
		ok = ok && m.step.err == nil
		footage = append(footage, recorder.Footage{
			From: all.reels[i].From, Lead: all.reels[i].Lead, Cut: all.reels[i].Cut, Video: m.video,
		})
	}

	return footage, ok
}

/*
take makes the footage of one reel from its part of the narration.
*/
func (p *presenting) take(ctx context.Context, in presenter.Hosting, track []byte) presented {
	started := p.clock.Now()
	in.Picture = p.picture
	if in.Reel.Camera == film.CameraSide {
		if p.side == nil {
			in.Reel.Camera = film.CameraFront
		} else {
			in.Picture = p.side
		}
	}
	var (
		made presenter.Clip
		err  error
	)
	if in.Sound, err = voice.Cut(track, in.Reel.From, in.Reel.Heard(), in.Reel.Lead); err == nil {
		made, err = p.animator.Host(ctx, p.with, in)
	}

	return presented{video: made.Video, step: step{
		kind: enums.AIRunStepKindToolCall, name: "presenter_take", started: started,
		provider: paidTo(p.with, providerClip), cost: made.CostMicros,
		request: fmt.Sprintf("%.1f seconds from %.1f, %s camera", in.Reel.Seconds(), in.Reel.From, in.Reel.Camera),
		err:     err,
	}}
}
