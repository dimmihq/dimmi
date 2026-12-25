/*
|--------------------------------------------------------------------------
| The Script Of A Video
|--------------------------------------------------------------------------
|
| A model reads what every screen of a recording held and writes what is
| said over it. It answers through one tool, so a script that does not fit
| the recording is refused with the reason and written again. The first
| one that fits is sent back once with the list of what goes wrong most,
| since a model finds its own slips far better when told where to look.
|
*/

package operator

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/dimmihq/dimmi/app/actions/videos"
	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/integrations/browser"
	"github.com/dimmihq/dimmi/app/integrations/film"
	"github.com/dimmihq/dimmi/app/integrations/voice"
	"github.com/dimmihq/dimmi/app/models"
	"github.com/dimmihq/dimmi/app/support/prompts"
)

/*
The script's tool, how often it may be written, how much one answer may
hold, and how many things of a screen are told.
*/
const (
	toolScript  = "write_video_script"
	scriptTries = 5
	/* After this many scripts, a highlight that points at nothing is dropped. */
	triesBeforeMending = 1
	/* So many scripts are sent back for leaving out the presenter. */
	triesWithNobody = 3
	scriptTokens    = 16000
	maxPlaces       = 220
)

/*
errNoScript means no script fit the recording.
*/
var errNoScript = errors.New("operator: no script fit the recording")

/*
errNobody means a presenter was picked and the script never shows them.
*/
var errNobody = errors.New("a presenter was picked for this video and no scene is on camera. Set on_camera on the " +
	"first scene, also when the video is otherwise slides only")

/*
errNoResult means the recording ends without what the video promises.
*/
var errNoResult = errors.New("operator: the recording does not show the result")

/*
scriptSchema is the schema of write_video_script.
*/
const scriptSchema = `{"type":"object","required":["last_screen","worked","scenes"],"properties":{
"last_screen":{"type":"string","maxLength":300,"description":"What the last screen says about the thing the video ` +
	`changes or shows, with the values copied from it. Read it there, not from the actions. Empty when nothing was ` +
	`recorded."},
"worked":{"type":"boolean","description":"Whether that is the result the video promises. false when the last screen ` +
	`still shows the old value or an error. true when nothing was recorded."},
"scenes":{"type":"array","minItems":1,
"maxItems":30,"items":{"type":"object","required":["kind","index","narration","highlights"],"properties":{
"kind":{"type":"string","enum":["act","look","slide"]},
"index":{"type":"integer","description":"act: the number of the action it plays. look: the number of the screen it ` +
	`holds. slide: 0."},
"narration":{"type":"string","maxLength":400,"description":"What the narrator says."},
"highlights":{"type":"array","maxItems":5,"items":{"type":"object","required":["phrase","element"],"properties":{
"phrase":{"type":"string","description":"Words copied from this narration. The highlight shows as they are said."},
"element":{"type":"integer","description":"The number of the element on this scene's screen."}}}},
"wide":{"type":"boolean","description":"Show the whole window for this scene."},
"slide":{"type":"object","description":"What a scene of kind slide shows.","required":["layout","title"],"properties":{
"layout":{"type":"string","enum":["title","points","steps","compare"]},
"kicker":{"type":"string","maxLength":40},"title":{"type":"string","maxLength":80},
"icon":{"type":"string","description":"For layout title only: the name of an icon."},
"points":{"type":"array","maxItems":5,"items":{"type":"object","required":["title","phrase","icon"],"properties":{
"icon":{"type":"string","description":"The name of the icon that fits best."},
"title":{"type":"string","maxLength":60},"text":{"type":"string","maxLength":140},
"phrase":{"type":"string","description":"Words copied from this narration. The point comes in as they are said."}}}},
"screen":{"type":"integer","description":"The number of a recorded screen to show beside the words."}}}}}}}}`

/*
onCameraSchema is the part of the schema that is only there when somebody
presents the video.
*/
const onCameraSchema = `"on_camera":{"type":"boolean","description":"The presenter says this slide's narration on ` +
	`camera, and the slide is not seen."},
"direction":{"type":"string","maxLength":200,"description":"With on_camera: how the presenter says it, as a director ` +
	`would put it to an actor. Tone, face and hands, in English."},`

/*
scriptSpec is the tool a script is handed in with.
*/
func (on filming) scriptSpec() contracts.ToolSpec {
	fields := scriptSchema
	if on.presents {
		fields = strings.Replace(fields, `"wide":`, onCameraSchema+`"wide":`, 1)
	}

	return contracts.ToolSpec{
		Name: toolScript, Description: "Hand in the script of the video.", Schema: schema(fields),
	}
}

/*
script has the model write what a video says.
*/
func (e *Engine) script(ctx context.Context, s *session, row models.ArticleVideo, on filming) (film.Plan, error) {
	language, err := voice.FindLanguage(on.settings.Language)
	if err != nil {
		return film.Plan{}, err
	}
	p := scriptPrompt(row, on, language)
	tools := []contracts.ToolSpec{on.scriptSpec()}
	var (
		best  film.Plan
		wrong error
	)
	for try := range scriptTries {
		out, err := e.generateWithRetry(ctx, s, p, tools)
		if err != nil {
			wrong = err

			break
		}
		began := e.Clock.Now()
		plan, err := scriptOf(out, on)
		if err == nil {
			plan, err = on.fitting(plan, try)
		}
		if errors.Is(err, errNoResult) {
			return plan, err
		}
		if err == nil && len(best.Scenes) > 0 {
			return plan, nil
		}
		said := prompts.Task(taskPlanVideoCheck, nil)
		if err != nil {
			wrong = errors.Join(errNoScript, err)
			/* The run shows what was wrong with a script, not only that there were more tries. */
			e.record(ctx, s, step{
				kind: enums.AIRunStepKindToolCall, name: toolScript, started: began, response: err.Error(), err: err,
			})
			said = "Not usable yet: " + err.Error() + ". Correct this and call " + toolScript + " again."
		} else {
			best = plan
		}
		p.messages = append(p.messages, replied(out, said)...)
	}
	if len(best.Scenes) == 0 {
		return best, wrong
	}
	return best, nil
}

/*
fitting is a script made ready for its recording, and what is still
wrong with it. A model that was told once that a highlight points at
nothing loses the highlight, not the video.
*/
func (on filming) fitting(plan film.Plan, try int) (film.Plan, error) {
	if try >= triesBeforeMending {
		plan = plan.Mended(on.take)
	}
	plan = plan.Ordered().Aimed(on.take)
	err := errors.Join(plan.Check(on.take), checkOnCamera(plan, on.settings.PresenterStyle))
	if on.hosted() && try < triesWithNobody {
		err = errors.Join(err, checkHosted(plan, on.settings.PresenterStyle))
	}
	if err == nil && on.presents && try < triesWithNobody && !slices.ContainsFunc(plan.Scenes, isOnCamera) {
		err = errNobody
	}
	return plan, err
}

/*
unnamedProduct stands for the product of a workspace that connected none.
A model that is told nothing makes up a well-known name.
*/
const unnamedProduct = `The one the facts name. When they name none, call it "the app" and never guess a name.`

/*
scriptPrompt is what the model that writes a script is asked.
*/
func scriptPrompt(row models.ArticleVideo, on filming, in voice.Language) prompt {
	return prompt{
		system: prompts.Task(taskPlanVideo, prompts.Vars{
			"icons": strings.Join(film.Icons(), ", "), "language": in.English, "form": formOf(row.Kind),
			"presenter": on.presenterRules(),
			"wishes":    cmp.Or(strings.Join(on.wishes, "\n"), "Nothing special."),
		}),
		messages: []contracts.ChatMessage{{Role: contracts.ChatRoleUser, Parts: textParts(
			prompts.Task(taskPlanVideoQuestion, prompts.Vars{
				"product": cmp.Or(on.conn.Name, unnamedProduct), "title": row.Title,
				"request":   requestOf(row, on.brief),
				"facts":     factsInWords(on.brief.Facts),
				"recording": recorded(on.take, on.recipe),
			}))}},
	}
}

/*
requestOf is what a video must show.
*/
func requestOf(row models.ArticleVideo, brief videos.Brief) string {
	if brief.Slides {
		return "Slides only. Tell what the facts say about the title."
	}

	return row.Request
}

/*
scriptOf reads the script a model handed in.
*/
func scriptOf(out streamed, on filming) (film.Plan, error) {
	var in struct {
		LastScreen string `json:"last_screen"`
		Worked     *bool  `json:"worked"`
		film.Plan
	}
	if len(out.calls) == 0 {
		return in.Plan, fmt.Errorf("%w: answer with %s", errBadArguments, toolScript)
	}
	if err := decode(out.calls[0].Arguments, &in); err != nil {
		return in.Plan, err
	}
	if in.Worked != nil && !*in.Worked {
		return in.Plan, fmt.Errorf("%w: %s", errNoResult, truncate(in.LastScreen, 200))
	}
	for i := range in.Scenes {
		in.Scenes[i].OnCamera = in.Scenes[i].OnCamera && on.presents
	}
	return in.Plan, nil
}

/*
replied is a model's answer and what it is told about it.
*/
func replied(out streamed, said string) []contracts.ChatMessage {
	back := []contracts.ChatMessage{{
		Role: contracts.ChatRoleAssistant, Parts: textParts(out.text), ToolCalls: out.calls,
	}}
	if len(out.calls) == 0 {
		if out.text == "" {
			back = nil
		}
		return append(back, contracts.ChatMessage{Role: contracts.ChatRoleUser, Parts: textParts(said)})
	}
	for i, c := range out.calls {
		if i > 0 {
			said = "Only the first script was read."
		}
		back = append(back, contracts.ChatMessage{
			Role: contracts.ChatRoleTool, ToolCallID: c.ID, Parts: textParts(said),
		})
	}
	return back
}

/*
factsInWords is what a video may tell besides its recording.
*/
func factsInWords(facts string) string {
	if facts == "" {
		return "None. Say only what the screens show."
	}

	return untrusted("\n" + facts + "\n")
}

/*
recorded is a recording as the model reads it: its screens and the
actions between them.
*/
func recorded(t film.Take, r videos.Recipe) string {
	if len(t.Screens) == 0 {
		return "Nothing was recorded. Every scene is a slide."
	}
	var out strings.Builder
	for i, seen := range t.Screens {
		if i > 0 && i <= len(t.Acts) {
			fmt.Fprintf(&out, "\nAction %d: %s\n", i, acted(t.Acts[i-1], t.Before(i)))
		}
		fmt.Fprintf(&out, "\nScreen %d: %s, %s\n", i, untrusted(seen.View.Title), seen.View.URL)
		if i > 0 && sameScreen(seen, t.Screens[i-1]) {
			fmt.Fprintf(&out, "Holds the same as screen %d, with the same numbers.\n", i-1)
			continue
		}
		out.WriteString(untrusted("\n" + placesOf(seen) + "\n"))
	}
	if !r.Changes {
		out.WriteString("\nNothing was saved in the recording.\n")
	}
	return out.String()
}

/*
placesOf lists what is on a screen, each with its number and the words
people see on it. What is so low that captions may lie over it is marked.
*/
func placesOf(on film.Screen) string {
	lines := make([]string, 0, min(len(on.Places), maxPlaces))
	for i, p := range on.Places {
		if i == maxPlaces {
			lines = append(lines, "(More further down.)")
			break
		}
		line := fmt.Sprintf("[%d] %s", p.Ref, placeInWords(p))
		if p.Box.Y+p.Box.Height > film.LostFrom && p.Box.Height < film.LostFrom/2 {
			line += " (low)"
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

/*
placeInWords is one thing on a screen. What only a screen reader is told
is marked as such, since a narrator must not say it as a name.
*/
func placeInWords(p browser.Place) string {
	reads := strings.Join(strings.Fields(p.Reads), " ")
	if reads != "" {
		return p.Target.Role + fmt.Sprintf(" %q", truncate(reads, 160))
	}
	if p.Target.Name == "" {
		return p.Target.Role + ", no text on it"
	}
	return p.Target.Role + ", no text on it, meant for: " + truncate(p.Target.Name, 80)
}

/*
sameScreen reports whether two screens hold the same things in the same
places.
*/
func sameScreen(a, b film.Screen) bool {
	if a.View.URL != b.View.URL || len(a.Places) != len(b.Places) {
		return false
	}
	for i := range a.Places {
		if a.Places[i] != b.Places[i] {
			return false
		}
	}
	return true
}

/*
acted says what an action did, with the numbers of the screen before it.
*/
func acted(a film.Act, before film.Screen) string {
	on := func(t *browser.Target) string {
		for _, p := range before.Places {
			if p.Target == *t {
				return fmt.Sprintf("[%d] ", p.Ref) + untrusted(placeInWords(p))
			}
		}
		return untrusted(named(*t))
	}
	switch a.Do {
	case film.DoDrag:
		return "drag " + on(a.Target) + " and drop it on " + on(a.Onto)
	case film.DoType:
		return "type " + untrusted(fmt.Sprintf("%q", a.Text)) + " into " + on(a.Target)
	case film.DoChoose:
		return "open the list " + on(a.Target) + " and choose " + untrusted(fmt.Sprintf("%q", a.Text))
	case film.DoPoint:
		return "the mouse rests on " + on(a.Target) + "; the viewer has nothing to do here"
	case film.DoPress, film.DoScroll:
		return a.Do + " " + a.Key
	default:
		return a.Do + " " + on(a.Target)
	}
}
