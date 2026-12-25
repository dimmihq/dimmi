/*
|--------------------------------------------------------------------------
| The Helper's Tools
|--------------------------------------------------------------------------
|
| Each tool takes one step in the browser and returns the page it led to,
| so a step is one model call and not two. Elements are named by the
| number the page gave them.
|
*/

package operator

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/dimmihq/dimmi/framework/auth/twofactor"

	"github.com/dimmihq/dimmi/app/actions/products"
	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/integrations/browser"
)

/*
elementSchema is the schema of a tool that acts on one element.
*/
const elementSchema = `{"type":"object","required":["element"],"properties":{"element":{"type":"integer",
"description":"The element's number, as the newest page shows it in square brackets."}}}`

/*
captureSchema is the schema of take_screenshot.
*/
const captureSchema = `{"type":"object","required":["screenshot","what_it_shows"],"properties":{
"screenshot":{"type":"integer","description":"The number of the screenshot you were asked for."},
"around":{"type":"array","items":{"type":"integer"},"maxItems":6,"description":"Cut the picture to these elements, ` +
	`with some room around them. Use it for a dialog, a menu with the button that opened it, or one part of a ` +
	`busy page. Leave out to show the whole window, which is right when the reader must see where on the page ` +
	`something is."},
"marks":{"type":"array","maxItems":9,"description":"What to point at in the picture: the control the reader uses ` +
	`next. One mark is usually enough.",
"items":{"type":"object","required":["kind","element"],"properties":{
"kind":{"type":"string","enum":["box","arrow","number","blur"],"description":"box frames an element, arrow points ` +
	`at it, number puts a numbered badge on it for steps, blur hides private text."},
"element":{"type":"integer","description":"The number of the element the mark is on: the button or field itself, ` +
	`not the area around it."},
"number":{"type":"integer","description":"For kind number: 1, 2, 3 in the order the reader acts."}}}},
"nothing_to_mark":{"type":"string","maxLength":200,"description":"Only for a picture without marks: why there is ` +
	`nothing in it the reader presses or fills in."},
"what_it_shows":{"type":"string","maxLength":600,"description":"What a reader sees, for the person writing the ` +
	`article: the screen, what is open, and the exact labels of the buttons and fields that matter, in quotes."}}}`

/*
browserTools are the tools of a screenshot helper.
*/
func (e *Engine) browserTools() []tool {
	step := func(name, description, args string, handle handler) tool {
		return tool{
			spec:   contracts.ToolSpec{Name: name, Description: description, Schema: schema(args)},
			handle: handle, alone: true,
		}
	}
	return []tool{
		step("open_page", "Open an address of the product. Use a link's address or one you saw, never a guess.",
			`{"type":"object","required":["address"],"properties":{"address":{"type":"string",
"description":"A full address, or a path such as /settings."}}}`, e.openPage),
		step("read_page", "Read the page again, or one part of it when it was too long to show whole.",
			`{"type":"object","properties":{"element":{"type":"integer",
"description":"Read only this element and what is in it."}}}`, e.readPage),
		step("click", "Click an element, such as a link, a tab, a menu or a button that opens a dialog.",
			elementSchema, e.clickElement),
		step("point_at", "Hold the mouse over an element without clicking, for buttons or tips that show only then.",
			elementSchema, e.pointAt),
		step("press_key", "Press a key: Escape closes a menu or a dialog.", `{"type":"object","required":["key"],
"properties":{"key":{"type":"string","enum":["Escape","ArrowDown","ArrowUp","Tab","Enter"]}}}`, e.pressKey),
		step("type_text", "Type into a field while signing in, words into a search box, or an example into a form "+
			"of a product you may change.",
			`{"type":"object","required":["element","text"],"properties":{"element":{"type":"integer"},
"text":{"type":"string","maxLength":200,"description":"{{username}}, {{password}} or {{code}}, which are filled in `+
				`for you on the sign-in page, or plain words."}}}`, e.typeText),
		step("finish_sign_in", "Say that you are signed in, before anything else.",
			`{"type":"object","properties":{}}`, e.finishSignIn),
		step("take_screenshot", "Take one of the screenshots you were asked for, of the page as it is now.",
			captureSchema, e.takeScreenshot),
		step("skip_screenshot", "Give up on a screenshot the product cannot show, saying why.",
			`{"type":"object","required":["screenshot","reason"],"properties":{"screenshot":{"type":"integer"},
"reason":{"type":"string","maxLength":300,"description":"What you looked for, where, and what you found instead."}}}`,
			e.skipScreenshot),
	}
}

/*
arrived returns the page a step led to.
*/
func (e *Engine) arrived(ctx context.Context, s *session, said string) (result, error) {
	page, err := e.page(ctx, s, 0)
	if err != nil {
		return result{}, err
	}
	return result{text: said + ".\n" + page, step: Step{Tool: "browser", Summary: said}}, nil
}

/*
openPage opens an address of the product. The steps to a picture start
over there.
*/
func (e *Engine) openPage(ctx context.Context, s *session, args json.RawMessage) (result, error) {
	var in struct {
		Address string `json:"address"`
	}
	if err := decode(args, &in); err != nil {
		return result{}, err
	}
	b := s.browse
	base, err := url.Parse(b.address)
	if err != nil {
		return result{}, fmt.Errorf("read the page's address: %w", err)
	}
	to, err := base.Parse(strings.TrimSpace(in.Address))
	if err != nil {
		return result{}, fmt.Errorf("%w: %q is no address", errBadArguments, in.Address)
	}
	if err := b.window.Goto(ctx, to.String()); err != nil {
		return result{}, err
	}
	opened := products.Step{Do: "open", Address: to.String()}
	if b.video != nil && b.video.recipe != nil {
		/* The way back to how the product was may lead over several pages. */
		b.trail = append(b.trail, opened)
	} else {
		b.trail, b.changed = []products.Step{opened}, b.changed && b.video == nil
	}
	b.pointing = false
	return e.arrived(ctx, s, "Opened "+to.Path)
}

/*
readPage reads the page, or a part of it.
*/
func (e *Engine) readPage(ctx context.Context, s *session, args json.RawMessage) (result, error) {
	var in struct {
		Element int `json:"element"`
	}
	if err := decode(args, &in); err != nil {
		return result{}, err
	}
	page, err := e.page(ctx, s, in.Element)
	return result{text: page, step: Step{Tool: "browser", Summary: "Read the page"}}, err
}

/*
element reads the number a step names and what the page calls it.
*/
func (b *browsing) element(args json.RawMessage) (int, browser.Target, error) {
	var in struct {
		Element int `json:"element"`
	}
	if err := decode(args, &in); err != nil {
		return 0, browser.Target{}, err
	}
	target, ok := b.window.TargetOf(in.Element)
	if !ok {
		return 0, target, fmt.Errorf("%w: there is no element [%d]; use a number from the newest page",
			errBadArguments, in.Element)
	}
	return in.Element, target, nil
}

/*
clickElement clicks an element that only opens or shows something.
*/
func (e *Engine) clickElement(ctx context.Context, s *session, args json.RawMessage) (result, error) {
	b := s.browse
	ref, target, err := b.element(args)
	if err != nil {
		return result{}, err
	}
	if err := b.refuseClick(ctx, ref); err != nil {
		return result{}, err
	}
	if err := b.refuseList(ctx, ref, target); err != nil {
		return result{}, err
	}
	step, err := b.stepOn(ctx, "click", ref, target)
	if err != nil {
		return result{}, err
	}
	if err := b.window.Click(ctx, ref); err != nil {
		return result{}, err
	}
	b.trail, b.pointing, b.changed = append(b.trail, step), false, b.changed || b.commits(target, step.Label)
	before := b.reading
	out, err := e.arrived(ctx, s, "Clicked "+named(target))
	if err == nil && b.reading == before {
		out.text = "Nothing on the page changed. If something should have opened, click it once more.\n" + out.text
	}
	return out, err
}

/*
pointAt holds the mouse over an element.
*/
func (e *Engine) pointAt(ctx context.Context, s *session, args json.RawMessage) (result, error) {
	b := s.browse
	ref, target, err := b.element(args)
	if err != nil {
		return result{}, err
	}
	step, err := b.stepOn(ctx, "point", ref, target)
	if err != nil {
		return result{}, err
	}
	if err := b.window.Hover(ctx, ref); err != nil {
		return result{}, err
	}
	b.trail, b.pointing = append(b.trail, step), true
	return e.arrived(ctx, s, "Pointed at "+named(target))
}

/*
pressKey presses a key. Enter would send a form, so it works only while
signing in.
*/
func (e *Engine) pressKey(ctx context.Context, s *session, args json.RawMessage) (result, error) {
	var in struct {
		Key string `json:"key"`
	}
	if err := decode(args, &in); err != nil {
		return result{}, err
	}
	b := s.browse
	if in.Key == "Enter" && !b.signing && !b.conn.AllowChanges && !b.searching() {
		return result{}, fmt.Errorf("%w: Enter would send something; you only look now", errBadArguments)
	}
	if err := b.window.Press(ctx, in.Key); err != nil {
		return result{}, err
	}
	b.changed = b.changed || (in.Key == "Enter" && b.conn.AllowChanges)
	b.trail = append(b.trail, products.Step{Do: "press", Key: in.Key})
	return e.arrived(ctx, s, "Pressed "+in.Key)
}

/*
searching reports whether the last step typed into a search box, where
Enter only searches.
*/
func (b *browsing) searching() bool {
	return len(b.trail) > 0 && b.trail[len(b.trail)-1].Do == "type"
}

/*
typeText types into a field of the sign-in page, filling in what a
placeholder stands for. The password goes into a password field alone.
*/
func (e *Engine) typeText(ctx context.Context, s *session, args json.RawMessage) (result, error) {
	var in typing
	b := s.browse
	ref, target, err := b.element(args)
	if err != nil {
		return result{}, err
	}
	if err := decode(args, &in); err != nil {
		return result{}, err
	}
	if !b.signing {
		return e.writeText(ctx, s, ref, in)
	}
	text, err := e.fillIn(ctx, b, ref, in.Text)
	if err != nil {
		return result{}, err
	}
	if err := b.window.Type(ctx, ref, text); err != nil {
		return result{}, err
	}
	return e.arrived(ctx, s, "Typed "+truncate(in.Text, 40)+" into "+named(target))
}

/*
writeText types into a field of the signed-in product: words into a
search box, which change nothing, and an example into any field where an
admin allows changes.
*/
func (e *Engine) writeText(ctx context.Context, s *session, ref int, in typing) (result, error) {
	b := s.browse
	facts, err := b.window.Facts(ctx, ref)
	if err != nil {
		return result{}, err
	}
	if !b.conn.AllowChanges && !facts.Searches {
		return result{}, fmt.Errorf("%w: you may only type into a search box now; you only look", errBadArguments)
	}
	if facts.Password || strings.Contains(in.Text, "{{") {
		return result{}, fmt.Errorf("%w: type an example, never a password or a placeholder", errBadArguments)
	}
	target, _ := b.window.TargetOf(ref)
	if !facts.Searches {
		if err := b.video.askName(in); err != nil {
			return result{}, err
		}
	}
	step, err := b.stepOn(ctx, "type", ref, target)
	if err != nil {
		return result{}, err
	}
	if err := b.window.Type(ctx, ref, in.Text); err != nil {
		return result{}, err
	}
	step.Text = b.video.onFilm(in)
	b.entered = b.entered || strings.ReplaceAll(in.Text, " ", "") == "{{password}}"
	b.trail, b.changed = append(b.trail, step), b.changed || !facts.Searches
	return e.arrived(ctx, s, "Typed "+truncate(in.Text, 40)+" into "+named(target))
}

/*
fillIn is the text a placeholder stands for.
*/
func (e *Engine) fillIn(ctx context.Context, b *browsing, ref int, text string) (string, error) {
	missing := fmt.Errorf("%w: the test account has no %s", errBadArguments, strings.Trim(text, "{} "))
	switch strings.ReplaceAll(text, " ", "") {
	case "{{username}}":
		if b.conn.Username == nil {
			return "", missing
		}
		return *b.conn.Username, nil
	case "{{password}}":
		if b.secrets.Password == "" {
			return "", missing
		}
		facts, err := b.window.Facts(ctx, ref)
		if err != nil {
			return "", err
		}
		if !facts.Password {
			return "", fmt.Errorf("%w: [%d] is not a password field", errBadArguments, ref)
		}
		return b.secrets.Password, nil
	case "{{code}}":
		if b.secrets.AuthenticatorKey == "" {
			return "", missing
		}
		return twofactor.Code(b.secrets.AuthenticatorKey, e.Clock.Now())
	}
	if strings.Contains(text, "{{") {
		return "", fmt.Errorf("%w: only {{username}}, {{password}} and {{code}} are filled in, each on its own",
			errBadArguments)
	}
	return text, nil
}

/*
pending is the shot a number names, refused when it was taken or never
asked for.
*/
func (b *browsing) pendingShot(n int) (*shot, error) {
	if n < 1 || n > len(b.shots) || !slices.Contains(b.left(), n) {
		return nil, fmt.Errorf("%w: screenshot %d is not one still to take; those are %v", errBadArguments, n, b.left())
	}
	return b.shots[n-1], nil
}

/*
takeScreenshot takes one picture and hands it to whoever waits for it.
*/
func (e *Engine) takeScreenshot(ctx context.Context, s *session, args json.RawMessage) (result, error) {
	var in capturing
	if err := decode(args, &in); err != nil {
		return result{}, err
	}
	b := s.browse
	if b.signing {
		return result{}, fmt.Errorf("%w: call finish_sign_in first, once you are signed in", errBadArguments)
	}
	h, err := b.pendingShot(in.Screenshot)
	if err != nil {
		return result{}, err
	}
	in.Marks = tidied(in.Marks)
	if !points(in.Marks) && strings.TrimSpace(in.Unmarked) == "" {
		return result{}, fmt.Errorf("%w: mark the control the reader uses next, such as the field or button they "+
			"start with. When there is nothing to press or fill in, say why in nothing_to_mark", errBadArguments)
	}
	if err := b.spoiled(ctx, in.Screenshot); err != nil {
		return result{}, err
	}
	if err := h.uncovered(in.Marks); err != nil {
		return result{}, err
	}
	taken, err := b.capture(ctx, in)
	if err != nil {
		return result{}, err
	}
	if err := e.keepShot(ctx, h, taken); err != nil {
		return result{}, err
	}
	h.sees = b.told(in, taken) + h.covered()
	h.settle()
	said := fmt.Sprintf("Took screenshot %d of %d", in.Screenshot, len(b.shots))
	return result{
		text: said + fmt.Sprintf(". Still to take: %v.", b.left()), step: Step{Tool: toolTakeShots, Summary: said},
	}, nil
}

/*
spoiled holds a picture back, once, while an error message lies over the
page: it is there by accident unless the article is about it.
*/
func (b *browsing) spoiled(ctx context.Context, screenshot int) error {
	if b.held == screenshot {
		return nil
	}
	says, err := b.window.Trouble(ctx)
	if err != nil || says == "" {
		return err
	}
	b.held = screenshot
	return fmt.Errorf("%w: an error message is on the page: %s. Close it or read the page again until it is gone, "+
		"then take the picture. If the picture is about that message, take it as it is",
		errBadArguments, untrusted(says))
}

/*
capture takes the picture and places the marks on what they name.
*/
func (b *browsing) capture(ctx context.Context, in capturing) (products.Taken, error) {
	var out products.Taken
	shot := browser.Shot{Around: in.Around, Pointing: b.pointing}
	recipe := products.Recipe{Steps: slices.Clone(b.trail), Pointing: b.pointing, Changes: b.changed}
	for _, ref := range in.Around {
		target, ok := b.window.TargetOf(ref)
		if !ok {
			return out, fmt.Errorf("%w: there is no element [%d]", errBadArguments, ref)
		}
		recipe.Around = append(recipe.Around, target)
	}
	for i := range in.Marks {
		m := &in.Marks[i]
		target, ok := b.window.TargetOf(m.Element)
		if !ok {
			return out, fmt.Errorf("%w: there is no element [%d] to mark", errBadArguments, m.Element)
		}
		facts, err := b.window.Facts(ctx, m.Element)
		if err != nil {
			return out, err
		}
		m.suit(facts, i+1)
		shot.Marked = append(shot.Marked, m.Element)
		recipe.Marks = append(recipe.Marks, products.RecipeMark{
			Kind: m.Kind, Number: m.Number, Target: target, Label: facts.Reads,
		})
	}
	picture, err := b.window.Capture(ctx, shot)
	if err != nil {
		return out, err
	}
	if out.Marks, err = marksOn(in, picture, &recipe); err != nil {
		return out, err
	}
	view, err := b.window.Read(ctx, 0)
	if err != nil {
		return out, err
	}
	out.Picture, out.Recipe, out.Title, out.Address = picture, recipe, view.Title, view.URL
	return out, nil
}

/*
skipScreenshot gives up on one picture.
*/
func (e *Engine) skipScreenshot(ctx context.Context, s *session, args json.RawMessage) (result, error) {
	var in struct {
		Screenshot int    `json:"screenshot"`
		Reason     string `json:"reason"`
	}
	if err := decode(args, &in); err != nil {
		return result{}, err
	}
	b := s.browse
	reason := truncate(strings.TrimSpace(in.Reason), 300)
	if b.onlySignIn {
		b.refused = reason
		return result{text: "Noted.", step: Step{Tool: toolTakeShots, Summary: "Could not sign in"}}, nil
	}
	if _, err := b.pendingShot(in.Screenshot); err != nil {
		return result{}, err
	}
	b.missed[in.Screenshot] = reason
	if b.signing {
		unsaved(ctx, "product_sign_in_note_failed", e.Services.Products.Connections.SignInFailed(ctx, b.conn, reason))
	}
	said := fmt.Sprintf("Could not take screenshot %d", in.Screenshot)
	return result{
		text: said + fmt.Sprintf(". Still to take: %v.", b.left()), step: Step{Tool: toolTakeShots, Summary: said},
	}, nil
}
