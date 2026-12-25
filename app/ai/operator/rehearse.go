/*
|--------------------------------------------------------------------------
| Rehearsing A Video
|--------------------------------------------------------------------------
|
| The camera cannot look for the way, so a helper finds it first, in the
| browser and with the rules of the screenshot helper. It may wander: the
| video starts at the last page it opened, and what it does from there to
| the end is what gets filmed. Then it puts the product back, and those
| steps are kept too, so the video can be recorded any number of times.
|
*/

package operator

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/dimmihq/dimmi/app/actions/products"
	"github.com/dimmihq/dimmi/app/actions/videos"
	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/integrations/browser"
	"github.com/dimmihq/dimmi/app/integrations/film"
	"github.com/dimmihq/dimmi/app/models"
	"github.com/dimmihq/dimmi/app/support/prompts"
)

/*
The steps a rehearsal may take besides signing in, and the most a video
may show: more is a tour, not a task.
*/
const (
	rehearsalCalls = 36
	maxFilmed      = 14
)

/*
rehearsal is the video a helper finds the steps of.
*/
type rehearsal struct {
	row    models.ArticleVideo
	recipe *videos.Recipe
	ready  bool
	missed string
	/* Whether the helper was asked if the steps work a second time. */
	asked bool
	/* How often the route of a tour was sent back. */
	looks int
	/* Whether the helper was sent back once instead of giving up. */
	urged bool
	/* What it typed, and what is typed in its place on film. Named is set once it was asked for that. */
	renamed []string
	named   bool
}

/*
over reports whether the helper is done with it.
*/
func (r *rehearsal) over() bool { return r.ready || r.missed != "" }

/*
typing is what goes into a field, and what the camera types there when
that is something else.
*/
type typing struct {
	Text   string `json:"text"`
	OnFilm string `json:"on_film"`
}

/*
onFilm notes that a text is another one on film, and returns what the
film types. What a rehearsal adds stays in the product, for a helper
never deletes, and the same name twice would confuse a viewer.
*/
func (r *rehearsal) onFilm(in typing) string {
	filmed := strings.TrimSpace(in.OnFilm)
	if r == nil || r.recipe != nil || filmed == "" || filmed == in.Text {
		return in.Text
	}
	r.renamed = append(r.renamed, in.Text, filmed)

	return filmed
}

/*
askName asks once for the name something new has on film.
*/
func (r *rehearsal) askName(in typing) error {
	if r == nil || r.named || r.recipe != nil {
		return nil
	}
	r.named = true
	if strings.TrimSpace(in.OnFilm) != "" {
		return nil
	}

	return fmt.Errorf("%w: nothing was typed yet. When %q names something new, it stays in the product after this "+
		"try, and the video would show it twice. Then type another believable name of the same kind in text, and "+
		"put %q in on_film. When it names nothing new, call type_text again as before",
		errBadArguments, in.Text, in.Text)
}

/*
filmed are steps as the camera takes them: what the rehearsal added goes
by the name it has on film.
*/
func (r *rehearsal) filmed(steps []products.Step) []products.Step {
	names := strings.NewReplacer(r.renamed...)
	out := slices.Clone(steps)
	for i := range out {
		out[i].Label, out[i].OntoLabel = names.Replace(out[i].Label), names.Replace(out[i].OntoLabel)
		out[i].Target, out[i].Onto = targetOnFilm(out[i].Target, names), targetOnFilm(out[i].Onto, names)
	}

	return out
}

func targetOnFilm(t *browser.Target, names *strings.Replacer) *browser.Target {
	if t == nil {
		return nil
	}
	out := *t
	out.Name = names.Replace(t.Name)

	return &out
}

/*
rehearse runs a helper to its end and returns what it cost. The video is
queued to be made or given up on when it returns, whatever went wrong.
*/
func (e *Engine) rehearse(ctx context.Context, parent *session, b *browsing) int64 {
	b.parent, b.missed = parent, map[int]string{}
	s := &session{
		m: parent.m, thread: parent.thread, settings: parent.settings, agent: parent.agent, key: parent.key,
		llm: parent.llm, model: lightModel(parent), background: parent.background, browse: b,
	}
	s.settings.ToolLayer, s.settings.Effort = false, contracts.EffortLow
	why := e.look(ctx, s)
	if errors.Is(ctx.Err(), context.Canceled) {
		why = "Operator was stopped, or its page was closed, before it knew the way. Keep it open until it answers"
	}
	saved := context.WithoutCancel(ctx)
	if b.video.ready && why == "" {
		v := e.Services.Videos
		_, err := v.Store.Rehearsed(saved, b.video.row, *b.video.recipe, v.Push)
		unsaved(saved, "video_save_failed", err)
		if err == nil {
			return s.tally.cost
		}
		why = "its steps could not be saved"
	}
	e.goWithout(saved, b.video.row, cmp.Or(why, b.video.missed,
		"the helper ran out of steps before it had the whole way"))

	return s.tally.cost
}

/*
goWithout has a video told on slides when the product could not be shown,
or gives it up when that would show nothing.
*/
func (e *Engine) goWithout(ctx context.Context, row models.ArticleVideo, why string) {
	v := e.Services.Videos
	told, err := v.Store.OnSlides(ctx, row, why, v.Push)
	unsaved(ctx, "video_save_failed", err)
	if !told {
		_, err = v.Store.Fail(ctx, row, why)
		unsaved(ctx, "video_save_failed", err)
	}
}

/*
tryAll has the first model find the steps, and a second one when it gave
up.
*/
func (e *Engine) tryAll(ctx context.Context, s *session) string {
	r := s.browse.video
	second := secondBrowserModel(s)
	status := e.pass(ctx, s)
	if r.ready || second == "" || ctx.Err() != nil {
		return status
	}
	before := cmp.Or(r.missed, "it ran out of steps")
	r.missed, r.recipe = "", nil
	s.model, s.toolCalls, s.failure = second, 0, nil
	s.browse.guidance = strings.TrimSpace(s.browse.guidance + "\nAn earlier try gave up: " + before)

	return e.pass(ctx, s)
}

/*
rehearseQuestion is what the helper of a video is asked.
*/
func (b *browsing) rehearseQuestion(signIn, page string) string {
	return prompts.Task(taskRehearseQuestion, prompts.Vars{
		"product": b.conn.Name, "address": b.conn.Address, "sign_in": signIn,
		"instructions": cmp.Or(strings.TrimSpace(b.conn.Instructions), "None."),
		"guidance":     cmp.Or(b.guidance, "None."), "title": b.video.row.Title, "request": b.video.row.Request,
		"tour": tourOf(b.video.row.Kind), "before": "", "page": page,
	})
}

/*
rehearsalTools are the tools of a video's helper: the browser's, and the
ones that say where the video ends.
*/
func (e *Engine) rehearsalTools() []tool {
	out := slices.DeleteFunc(e.browserTools(), func(t tool) bool {
		return slices.Contains([]string{"take_screenshot", "skip_screenshot", "type_text"}, t.spec.Name)
	})
	step := func(name, description, args string, handle handler) tool {
		return tool{
			spec:   contracts.ToolSpec{Name: name, Description: description, Schema: schema(args)},
			handle: handle, alone: true,
		}
	}

	return append(out,
		step("type_text", "Type into a field while signing in, or an example into a form of a product you may change.",
			`{"type":"object","required":["element","text"],"properties":{"element":{"type":"integer"},
"text":{"type":"string","maxLength":200,"description":"{{username}}, {{password}} or {{code}}, which are filled in `+
				`for you on the sign-in page, or plain words."},
"on_film":{"type":"string","maxLength":200,"description":"What the camera types here instead of text. For the name of `+
				`something new: text is the name for this try, and on_film the one viewers see, so that what you `+
				`leave behind does not show as a double."}}}`, e.typeText),
		step("drag", "Pick an element up with the mouse and drop it on another, such as a card on a card of "+
			"another column, or on that column's name when it is empty.",
			`{"type":"object","required":["element","onto"],"properties":{"element":{"type":"integer"},
"onto":{"type":"integer","description":"The number of the element to drop it on."}}}`, e.dragElement),
		step("choose", "Choose a line of a list, such as a status or a country. For a combobox whose lines cannot be "+
			"clicked.",
			`{"type":"object","required":["element","choice"],"properties":{"element":{"type":"integer",
"description":"The number of the list, not of the line."},"choice":{"type":"string","maxLength":100,
"description":"What the line says, letter for letter."}}}`, e.chooseLine),
		step("scroll", "Scroll the page, when what the viewer must see is further down.",
			`{"type":"object","required":["way"],"properties":{"way":{"type":"string","enum":["down","up"]}}}`,
			e.scrollPage),
		step("end_video", "Say that the video ends here, with the result on the screen.",
			`{"type":"object","required":["outcome"],"properties":{"outcome":{"type":"string","maxLength":400,
"description":"How the viewer sees that it worked: what is on the screen now that was not before."},
"shows":{"type":"array","description":"For a tour: every single thing the video must show, one by one, with the step `+
				`that brings it onto the screen.","items":{"type":"object","required":["what","step"],"properties":{
"what":{"type":"string","maxLength":100},"step":{"type":"integer","description":"Counted from 1 since your last `+
				`open_page; 0 for the page the video starts on, -1 when no step shows it."}}}}}}`, e.endVideo),
		step("ready_to_record", "Say that the same steps can be filmed now, starting from the same page.",
			`{"type":"object","properties":{"leave_out":{"type":"array","items":{"type":"integer"},
"description":"Numbers of steps from the list end_video gave you that a viewer does not need and that the `+
				`others work without, such as a menu opened by mistake."}}}`, e.readyToRecord),
		step("give_up", "Give up on the video, saying why.",
			`{"type":"object","required":["reason"],"properties":{"reason":{"type":"string","maxLength":300,
"description":"What you looked for, where, and what you found instead."},"needs_saving":{"type":"boolean",
"description":"true when the way is there and all that stops you is that a step saves and you only look."}}}`,
			e.giveUpVideo),
	)
}

/*
dragElement drags one element onto another.
*/
func (e *Engine) dragElement(ctx context.Context, s *session, args json.RawMessage) (result, error) {
	var in struct {
		Onto int `json:"onto"`
	}
	b := s.browse
	ref, target, err := b.element(args)
	if err != nil {
		return result{}, err
	}
	if err := decode(args, &in); err != nil {
		return result{}, err
	}
	onto, ok := b.window.TargetOf(in.Onto)
	if !ok {
		return result{}, fmt.Errorf("%w: there is no element [%d] to drop it on", errBadArguments, in.Onto)
	}
	if b.signing || !b.conn.AllowChanges {
		return result{}, fmt.Errorf("%w: dragging changes the product, and you only look now", errBadArguments)
	}
	step, err := b.stepOn(ctx, film.DoDrag, ref, target)
	if err != nil {
		return result{}, err
	}
	facts, err := b.window.Facts(ctx, in.Onto)
	if err != nil {
		return result{}, err
	}
	step.Onto, step.OntoLabel = &onto, facts.Reads
	if err := b.window.Drag(ctx, ref, in.Onto); err != nil {
		return result{}, err
	}
	b.trail, b.pointing, b.changed = append(b.trail, step), false, true
	before := b.reading
	out, err := e.arrived(ctx, s, "Dragged "+named(target)+" onto "+named(onto))
	if err == nil && b.reading == before {
		out.text = "Nothing on the page changed. Try the heading or link inside the card, and a card in the column " +
			"you want to drop it in.\n" + out.text
	}

	return out, err
}

/*
refuseList sends a helper that clicks a list the browser draws itself to
the tool that chooses from it.
*/
func (b *browsing) refuseList(ctx context.Context, ref int, target browser.Target) error {
	if b.video == nil || !slices.Contains([]string{"combobox", "listbox"}, target.Role) {
		return nil
	}
	facts, err := b.window.Facts(ctx, ref)
	if err != nil || len(facts.Choices) == 0 {
		return err
	}

	return fmt.Errorf("%w: the lines of this list cannot be clicked. Use choose. It says %s now, and has: %s",
		errBadArguments, untrusted(facts.Holds), untrusted(strings.Join(facts.Choices, " | ")))
}

/*
chooseLine picks a line of a list.
*/
func (e *Engine) chooseLine(ctx context.Context, s *session, args json.RawMessage) (result, error) {
	var in struct {
		Choice string `json:"choice"`
	}
	b := s.browse
	ref, target, err := b.element(args)
	if err != nil {
		return result{}, err
	}
	if err := decode(args, &in); err != nil {
		return result{}, err
	}
	if b.signing || !b.conn.AllowChanges {
		return result{}, fmt.Errorf("%w: choosing can change the product, and you only look now", errBadArguments)
	}
	step, err := b.stepOn(ctx, film.DoChoose, ref, target)
	if err != nil {
		return result{}, err
	}
	step.Text = strings.TrimSpace(in.Choice)
	if err := b.window.Choose(ctx, ref, step.Text); err != nil {
		return result{}, err
	}
	b.trail, b.pointing, b.changed = append(b.trail, step), false, true

	return e.arrived(ctx, s, fmt.Sprintf("Chose %q in %s", step.Text, named(target)))
}

/*
scrollPage scrolls the page.
*/
func (e *Engine) scrollPage(ctx context.Context, s *session, args json.RawMessage) (result, error) {
	var in struct {
		Way string `json:"way"`
	}
	if err := decode(args, &in); err != nil {
		return result{}, err
	}
	if in.Way != "up" {
		in.Way = "down"
	}
	b := s.browse
	if err := b.window.Scroll(ctx, in.Way); err != nil {
		return result{}, err
	}
	b.trail = append(b.trail, products.Step{Do: film.DoScroll, Key: in.Way})

	return e.arrived(ctx, s, "Scrolled "+in.Way)
}

/*
endVideo keeps the steps since the last page that was opened, and lets
the helper put the product back.
*/
func (e *Engine) endVideo(_ context.Context, s *session, args json.RawMessage) (result, error) {
	var in struct {
		Outcome string    `json:"outcome"`
		Shows   []shownAt `json:"shows"`
	}
	if err := decode(args, &in); err != nil {
		return result{}, err
	}
	b := s.browse
	r := b.video
	switch steps := len(b.trail) - 1; {
	case b.signing:
		return result{}, fmt.Errorf("%w: call finish_sign_in first, once you are signed in", errBadArguments)
	case r.recipe != nil:
		return result{}, fmt.Errorf("%w: the video has its end; put the product back if you must, then call "+
			"ready_to_record", errBadArguments)
	case steps < 1 && r.row.Kind == videos.KindGuide:
		return result{}, fmt.Errorf("%w: nothing happened since you opened this page, so there is nothing to film",
			errBadArguments)
	case steps > maxFilmed:
		return result{}, fmt.Errorf("%w: that is %d steps, and a video shows %d at most. Open the page it starts on "+
			"with open_page and take the shortest way", errBadArguments, steps, maxFilmed)
	}
	if err := r.lookOver(b.trail[1:], in.Shows); err != nil {
		return result{}, err
	}
	r.recipe = &videos.Recipe{
		Start: b.trail[0].Address, Steps: r.filmed(straight(b.trail[1:])), Outcome: strings.TrimSpace(in.Outcome),
		Changes: b.changed,
	}
	b.trail, b.changed = b.trail[:1], false
	text := fmt.Sprintf("The camera will start on %s and film these steps:\n%sNow put the product back if the same "+
		"steps would not work a second time. Then call ready_to_record.", r.recipe.Start, routeOf(r.recipe.Steps))

	return result{text: text, step: Step{Tool: "browser", Summary: "Found the way"}}, nil
}

/*
readyToRecord ends the rehearsal and keeps the browser signed in for the
camera.
*/
func (e *Engine) readyToRecord(ctx context.Context, s *session, args json.RawMessage) (result, error) {
	var in struct {
		LeaveOut []int `json:"leave_out"`
	}
	if err := decode(args, &in); err != nil {
		return result{}, err
	}
	b := s.browse
	r := b.video
	if r.recipe == nil {
		return result{}, fmt.Errorf("%w: call end_video first, with the result on the screen", errBadArguments)
	}
	if r.recipe.Changes && len(b.trail) == 1 && !r.asked {
		r.asked = true
		return result{}, fmt.Errorf("%w: you changed something in the product and put nothing back. The camera "+
			"starts from how it is now. If a step sets, moves or renames something that was there before, put it back "+
			"first, with the values it had. If the steps only add something new, call ready_to_record again",
			errBadArguments)
	}
	if err := r.leaveOut(in.LeaveOut); err != nil {
		return result{}, err
	}
	r.recipe.Undo = r.filmed(b.trail[1:])
	if stored, err := b.window.Save(ctx); err == nil {
		unsaved(ctx, "product_session_save_failed", e.Services.Products.Connections.SignedIn(ctx, b.conn, stored))
	}
	r.ready = true

	return result{text: "Noted.", step: Step{Tool: "browser", Summary: "Ready to record"}}, nil
}

/*
leaveOut drops steps a viewer does not need, keeping all of them for when
the others turn out not to work alone.
*/
func (r *rehearsal) leaveOut(steps []int) error {
	all := r.recipe.Steps
	for _, n := range steps {
		if n < 1 || n > len(all) {
			return fmt.Errorf("%w: there is no step %d", errBadArguments, n)
		}
	}
	if len(steps) >= len(all) {
		return fmt.Errorf("%w: leave at least one step in", errBadArguments)
	}
	if len(steps) == 0 {
		return nil
	}
	r.recipe.Full, r.recipe.Steps = all, nil
	for i, st := range all {
		if !slices.Contains(steps, i+1) {
			r.recipe.Steps = append(r.recipe.Steps, st)
		}
	}

	return nil
}

/*
giveUpVideo ends the rehearsal without steps.
*/
func (e *Engine) giveUpVideo(ctx context.Context, s *session, args json.RawMessage) (result, error) {
	var in struct {
		Reason      string `json:"reason"`
		NeedsSaving bool   `json:"needs_saving"`
	}
	if err := decode(args, &in); err != nil {
		return result{}, err
	}
	b := s.browse
	if b.video.recipe != nil && !b.video.recipe.Changes {
		/* The way was found, and nothing has to be put back. */
		return e.readyToRecord(ctx, s, json.RawMessage(`{}`))
	}
	if in.NeedsSaving && !b.signing && !b.conn.AllowChanges {
		in.Reason = errMayNotChange.Error()
	} else if !b.signing && !b.video.urged {
		b.video.urged = true
		return result{}, fmt.Errorf("%w: do not give up yet. A click that changed nothing was on something already "+
			"open: go on with the next thing. Open the page again and try every other tab, menu and button that could "+
			"lead there. Call give_up again only when none of what the video must show is anywhere", errBadArguments)
	}
	reason := cmp.Or(truncate(strings.TrimSpace(in.Reason), 300), "the helper found no way to show this")
	b.video.missed = reason
	if b.signing {
		b.video.missed = errSignedOut.Error()
		unsaved(ctx, "product_sign_in_note_failed", e.Services.Products.Connections.SignInFailed(ctx, b.conn, reason))
	}

	return result{text: "Noted.", step: Step{Tool: "browser", Summary: "Could not find the way"}}, nil
}
