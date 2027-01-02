/*
|--------------------------------------------------------------------------
| Presenting
|--------------------------------------------------------------------------
|
| A video may open and close with a person on camera. Whoever the settings
| name gets new clothes for the video, and each line meant for the camera
| becomes a clip of them saying it. None of this may cost a workspace its
| video: a line whose clip fails is narrated like the others. Drawing a
| person from a description is a run of its own, billed like a video.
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

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/fault"
	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/actions/videos"
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/integrations/film"
	"github.com/dimmihq/dimmi/app/integrations/presenter"
	"github.com/dimmihq/dimmi/app/integrations/recorder"
	"github.com/dimmihq/dimmi/app/integrations/voice"
	"github.com/dimmihq/dimmi/app/models"
	"github.com/dimmihq/dimmi/app/support/prompts"
)

/*
What the pictures and the clips are recorded under in a run's steps, how
often somebody is on camera in a video, and the most letters a line there
has. A clip costs far more than a line of narration, and nobody wants to
be talked at for long.
*/
const (
	providerPicture = "presenter:openai"
	providerClip    = "presenter:muse"
	providerMade    = "video:made"
	ownProvider     = "own:"
	maxOnCamera     = 3
	maxWithPanel    = 4
	maxCameraLine   = 220
)

/*
Painter draws presenters and dresses them, as presenter.Painter does.
*/
type Painter interface {
	/*
		Draw draws several versions of a described person.
	*/
	Draw(ctx context.Context, with presenter.Access, description string, versions int) (presenter.Drawn, error)

	/*
		Dress changes what a person wears and where they stand.
	*/
	Dress(ctx context.Context, with presenter.Access, in presenter.Dressing) (presenter.Drawn, error)

	/*
		Turn is a picture of somebody at a desk as a second camera sees it.
	*/
	Turn(ctx context.Context, with presenter.Access, picture []byte) (presenter.Drawn, error)
}

/*
Animator has a person in a picture say a line, as presenter.Animator does.
*/
type Animator interface {
	/*
		Say makes the clip of one line.
	*/
	Say(ctx context.Context, with presenter.Access, in presenter.Saying) (presenter.Clip, error)

	/*
		Host makes a take of them at work, saying several lines.
	*/
	Host(ctx context.Context, with presenter.Access, in presenter.Hosting) (presenter.Clip, error)
}

/*
PresenterKeys are the keys a workspace's presenters are made with. One
without a key is an access that is not configured, and no error.
*/
type PresenterKeys interface {
	/*
		Pictures is how presenters are drawn and dressed.
	*/
	Pictures(ctx context.Context, workspaceID ids.UUID) (presenter.Access, error)

	/*
		Clips is how they are put on camera.
	*/
	Clips(ctx context.Context, workspaceID ids.UUID) (presenter.Access, error)

	/*
		NeedOwn reports whether the one for clips has to be the workspace's.
	*/
	NeedOwn() bool
}

/*
stage is what a workspace's presenters are made with.
*/
type stage struct{ pictures, clips presenter.Access }

/*
stageOf finds the keys of a workspace that has presenters turned on. It is
ErrNoPresenters when a key is missing, since a face that can never speak is
of no use, and videos.ErrPresentersNeedKey when that is the key for clips
and the workspace has to bring it.
*/
func (e *Engine) stageOf(ctx context.Context, workspaceID ids.UUID) (stage, error) {
	v := e.Services.Videos
	if v == nil || v.Presenters == nil || v.Keys == nil {
		return stage{}, ErrNoPresenters
	}
	settings, err := v.Settings.Of(ctx, workspaceID)
	if err != nil {
		return stage{}, err
	}
	if err := settings.Presents(v.Keys.NeedOwn()); err != nil {
		return stage{}, err
	}
	pictures, err := v.Keys.Pictures(ctx, workspaceID)
	if err != nil {
		return stage{}, err
	}
	clips, err := v.Keys.Clips(ctx, workspaceID)
	if err != nil {
		return stage{}, err
	}
	if !clips.Configured() && v.Keys.NeedOwn() {
		return stage{}, videos.ErrPresentersNeedKey
	}
	if !pictures.Configured() || !clips.Configured() {
		return stage{}, ErrNoPresenters
	}
	return stage{pictures: pictures, clips: clips}, nil
}

/*
paidTo is what a step is recorded under. The workspace pays its own
provider for what its own key did, so that step goes by a name the bill
leaves out.
*/
func paidTo(with presenter.Access, provider string) string {
	if with.Own {
		return ownProvider + provider
	}
	return provider
}

/*
CanPresent reports whether a workspace can put somebody on camera.
*/
func (e *Engine) CanPresent(ctx context.Context, workspaceID ids.UUID) bool {
	return e.CheckPresenters(ctx, workspaceID) == nil
}

/*
CheckPresenters says why a workspace can put nobody on camera, nil when it
can.
*/
func (e *Engine) CheckPresenters(ctx context.Context, workspaceID ids.UUID) error {
	_, err := e.stageOf(ctx, workspaceID)

	return err
}

/*
ErrNoPresenters refuses a presenter on an install that cannot make any.
*/
var ErrNoPresenters = fault.New(fault.Conflict, "presenters_not_configured",
	"Presenters need a key for pictures and one for video clips, and one of them is missing.")

/*
noPresenter refuses an order that asks for a presenter the workspace
cannot have. A teammate in a chat can have them turned on, so they choose;
a routine has nobody to ask.
*/
func (e *Engine) noPresenter(ctx context.Context, s *session, l videos.Look) error {
	if l.Presenter == videos.NoPresenter || l.Presenter+l.PresenterPlace+l.PresenterStyle == "" {
		return nil
	}
	err := e.CheckPresenters(ctx, s.m.Workspace.ID)
	switch {
	case err == nil:
		return nil
	case canTurnOn(err) && s.routine == nil && !s.background:
		return fmt.Errorf("%w: no video was started. %s Do not make a video now. Tell the teammate this, with where "+
			"to turn them on. Offer the same video without a presenter, where the voice tells it, and make it when "+
			"they say yes, with presenter none in look", errBadArguments, refusal(err))
	default:
		return fmt.Errorf("%w: no video was started. %s Make it without one, with presenter none in look, and say so",
			errBadArguments, refusal(err))
	}
}

/*
canTurnOn reports whether an admin of the workspace can do something about
it having no presenters.
*/
func canTurnOn(err error) bool {
	return errors.Is(err, videos.ErrPresentersOff) || errors.Is(err, videos.ErrPresentersNeedKey)
}

/*
presenting is the person of one video, dressed for it.
*/
type presenting struct {
	clock    clock.Clock
	animator Animator
	with     presenter.Access
	picture  []byte
	/* How the second camera sees them, empty when there is none, and what pictures are drawn with. */
	side    []byte
	painted presenter.Access
}

/*
presented is a line said on camera: the clip with its own sound, when its
words are said, and the step that records what it cost.
*/
type presented struct {
	video []byte
	line  film.Line
	step  step
}

/*
onCamera gets the presenter ready for a video, nil when the settings name
nobody or the clothes could not be changed. Each video of a workspace has
the next outfit.
*/
func (e *Engine) onCamera(ctx context.Context, s *session, as videos.Settings) *presenting {
	if as.Presenter == "" {
		return nil
	}
	on, err := e.stageOf(ctx, s.m.Workspace.ID)
	if err != nil {
		unsaved(ctx, "presenter_unavailable", err)
		return nil
	}
	v := e.Services.Videos
	picture, err := v.Presenters.Picture(ctx, s.m.Workspace.ID, as.Presenter)
	if err != nil {
		unsaved(ctx, "presenter_missing", err)
		return nil
	}
	count, err := v.Presenters.Versions(ctx, s.m.Workspace.ID)
	if err != nil {
		unsaved(ctx, "presenter_outfit_failed", err)
	}
	in := presenter.Dressing{Picture: picture, Place: as.PresenterPlace, Color: as.Accent}
	if as.PresenterStyle != videos.PresenterOpens {
		in.Staging = as.PresenterStyle
		in.Logo, err = v.Settings.Logo(ctx, s.m.Workspace.ID)
		unsaved(ctx, "presenter_logo_missing", err)
	}
	in.Outfit = presenter.OutfitFor(count, in.Staging)
	outfit, started := in.Outfit, e.Clock.Now()
	drawn, err := v.Painter.Dress(ctx, on.pictures, in)
	e.record(ctx, s, step{
		kind: enums.AIRunStepKindToolCall, name: "presenter_outfit", started: started,
		provider: paidTo(on.pictures, providerPicture),
		cost:     drawn.CostMicros, request: outfit + ", " + as.PresenterPlace, err: err,
	})
	if err != nil {
		return nil
	}
	return &presenting{
		clock: e.Clock, animator: v.Animator, with: on.clips, picture: drawn.Pictures[0], painted: on.pictures,
	}
}

/*
clip has the presenter say a line that was spoken. It changes nothing of
the session, so lines can be made side by side; the caller records the
step, also of a clip that failed.
*/
func (p *presenting) clip(ctx context.Context, scene film.Scene, said voice.Spoken) presented {
	started := p.clock.Now()
	made, err := p.animator.Say(ctx, p.with, presenter.Saying{
		Picture: p.picture, Text: scene.Narration, Direction: scene.Direction, Spoken: said,
	})
	return presented{video: made.Video, line: made.Line, step: step{
		kind: enums.AIRunStepKindToolCall, name: "presenter_clip", started: started,
		provider: paidTo(p.with, providerClip), cost: made.CostMicros, request: scene.Narration, err: err,
	}}
}

/*
present puts the presenter on camera in the scenes that ask for it, all
at once since a clip takes most of a minute. A scene whose clip fails
keeps its slide and its narration.
*/
func (e *Engine) present(ctx context.Context, s *session, script *recorder.Script, as videos.Settings) {
	scenes := script.Plan.Scenes
	if !slices.ContainsFunc(scenes, isOnCamera) {
		return
	}
	who := e.onCamera(ctx, s, as)
	if who == nil {
		return
	}
	clips := make([]presented, len(scenes))
	var wg sync.WaitGroup
	for i, scene := range scenes {
		if scene.OnCamera {
			wg.Go(func() {
				clips[i] = who.clip(ctx, scene, voice.Spoken{Sound: script.Voices[i], Line: script.Lines[i]})
			})
		}
	}
	wg.Wait()
	script.Plan.Scenes = slices.Clone(scenes)
	for i, clip := range clips {
		if !scenes[i].OnCamera {
			continue
		}
		e.record(ctx, s, clip.step)
		if clip.step.err == nil {
			script.Plan.Scenes[i].Kind = film.SceneClip
			script.Voices[i], script.Lines[i] = clip.video, clip.line
		}
	}
}

/*
presenterRules is what the writer of a script is told about the
presenter, nothing when nobody presents the video.
*/
func (on filming) presenterRules() string {
	if !on.presents {
		return ""
	}
	form := taskPlanVideoPresenter
	switch {
	case !on.hosted():
	case on.settings.PresenterStyle == film.StagingDesk:
		form = taskPlanVideoDesk
	case on.settings.PresenterStyle == film.StagingPanel:
		form = taskPlanVideoPanel
	default:
		form = taskPlanVideoHost
	}
	return prompts.Task(form, nil) + "\n\n" + prompts.Task(taskPlanVideoDirections, nil)
}

/*
countVideo records that a video was made, which is what dimmi Cloud counts
and bills. Each new recording is made anew and counts again.
*/
func (e *Engine) countVideo(ctx context.Context, s *session) {
	e.record(ctx, s, step{
		kind: enums.AIRunStepKindToolCall, name: "video", started: e.Clock.Now(), provider: providerMade,
	})
}

/*
allowVideo refuses a workspace that may have no more videos made.
*/
func (e *Engine) allowVideo(ctx context.Context, workspaceID ids.UUID) error {
	if allowed := e.Services.Videos.Allowed; allowed != nil {
		return allowed(ctx, workspaceID)
	}
	return nil
}

/*
showsPresenter reports whether a scene has footage of the presenter.
*/
func showsPresenter(s film.Scene) bool { return s.Kind == film.SceneClip || s.Kind == film.SceneHost }

/*
isOnCamera reports whether the presenter says a scene.
*/
func isOnCamera(s film.Scene) bool { return s.OnCamera }

/*
checkOnCamera refuses a script that puts the presenter where they do not
belong: over the product, too often or for too long.
*/
func checkOnCamera(p film.Plan, staging string) error {
	most := maxOnCamera
	if staging == film.StagingPanel {
		most = maxWithPanel
	}
	var wrong []string
	count := 0
	for i, scene := range p.Scenes {
		if !scene.OnCamera {
			continue
		}
		count++
		if scene.Kind != film.SceneSlide {
			wrong = append(wrong, fmt.Sprintf("scene %d: only a slide can be on camera", i+1))
		}
		if n := len([]rune(scene.Narration)); n > maxCameraLine {
			wrong = append(wrong, fmt.Sprintf("scene %d: a line on camera has %d letters at most, this has %d", i+1,
				maxCameraLine, n))
		}
	}
	if count > most {
		wrong = append(wrong, fmt.Sprintf("%d scenes at most are on camera", most))
	}
	if len(wrong) == 0 {
		return nil
	}
	return fmt.Errorf("%w: %s", film.ErrPlan, strings.Join(wrong, "; "))
}

/*
DrawPresenter draws the pictures of a described person to choose from. One
that cannot be drawn is marked with the reason, which is no error of the
job.
*/
func (e *Engine) DrawPresenter(ctx context.Context, workspaceID, id ids.UUID) error {
	e.prepare()
	v := e.Services.Videos
	row, err := v.Presenters.Find(ctx, workspaceID, id)
	if errors.Is(err, exceptions.ErrNotFound) {
		return nil
	}
	if err != nil || row.Status != videos.PresenterDrawing {
		return err
	}
	on, err := e.stageOf(ctx, workspaceID)
	var s *session
	if err == nil {
		s, err = e.openDrawing(ctx, row)
	}
	if err == nil {
		err = e.draw(ctx, s, on, row)
		e.closeMaking(context.WithoutCancel(ctx), s, err)
	}
	if err == nil {
		return nil
	}
	saved := context.WithoutCancel(ctx)
	unsaved(saved, "presenter_failed", err)
	return v.Presenters.Fail(saved, row, plainPresenter(err))
}

/*
openDrawing opens the run a presenter is drawn in, as the workspace's
owner.
*/
func (e *Engine) openDrawing(ctx context.Context, row models.VideoPresenter) (*session, error) {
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
	s.making, s.question = true, "Drawing a presenter: "+row.Description
	err = e.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		var err error
		s.run, err = e.startRun(ctx, models.New(tx), s)
		return err
	})
	return s, err
}

/*
draw has the pictures drawn and keeps them.
*/
func (e *Engine) draw(ctx context.Context, s *session, on stage, row models.VideoPresenter) error {
	v, started := e.Services.Videos, e.Clock.Now()
	drawn, err := v.Painter.Draw(ctx, on.pictures, row.Description, videos.PresenterVersions)
	e.record(ctx, s, step{
		kind: enums.AIRunStepKindToolCall, name: "presenter_pictures", started: started,
		provider: paidTo(on.pictures, providerPicture), cost: drawn.CostMicros, request: row.Description, err: err,
	})
	if err != nil {
		return err
	}
	return v.Presenters.Drawn(ctx, row, drawn.Pictures)
}

/*
plainPresenter says why a presenter could not be drawn, in words for a
teammate.
*/
func plainPresenter(err error) string {
	switch {
	case errors.Is(err, presenter.ErrRefused):
		return "No picture can be drawn of this description. Leave out names of real people and try other words."
	case canTurnOn(err), errors.Is(err, ErrNoPresenters), errors.Is(err, ErrNoModel), errors.Is(err, ErrCapped):
		return refusal(err)
	default:
		return "The pictures could not be drawn. Try again in a little while."
	}
}
