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
	"github.com/dimmihq/dimmi/app/support/markup"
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
"marks":{"type":"array","maxItems":9,"description":"What to point at in the picture. One mark is usually enough, ` +
	`and none when the picture is already about one thing.",
"items":{"type":"object","required":["kind","element"],"properties":{
"kind":{"type":"string","enum":["box","arrow","number","blur"],"description":"box frames an element, arrow points ` +
	`at it, number puts a numbered badge on it for steps, blur hides private text."},
"element":{"type":"integer","description":"The number of the element the mark is on: the button or field itself, ` +
	`not the area around it."},
"number":{"type":"integer","description":"For kind number: 1, 2, 3 in the order the reader acts."}}}},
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
		step("type_text", "Type into a field while signing in. It is refused once you called finish_sign_in.",
			`{"type":"object","required":["element","text"],"properties":{"element":{"type":"integer"},
"text":{"type":"string","maxLength":200,"description":"{{username}}, {{password}} or {{code}}, which are filled in `+
				`for you, or a plain word the sign-in page asks for."}}}`, e.typeText),
		step("finish_sign_in", "Say that you are signed in. From then on you can only look.",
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
	b.trail, b.pointing = []products.Step{{Do: "open", Address: to.String()}}, false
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
	if err := b.window.Click(ctx, ref); err != nil {
		return result{}, err
	}
	b.trail, b.pointing = append(b.trail, products.Step{Do: "click", Target: &target}), false
	return e.arrived(ctx, s, "Clicked "+named(target))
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
	if err := b.window.Hover(ctx, ref); err != nil {
		return result{}, err
	}
	b.trail, b.pointing = append(b.trail, products.Step{Do: "point", Target: &target}), true
	return e.arrived(ctx, s, "Pointed at "+named(target))
}

/*
named is an element in words.
*/
func named(t browser.Target) string {
	if t.Name == "" {
		return "a " + t.Role
	}
	return fmt.Sprintf("%q", truncate(t.Name, 60))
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
	if in.Key == "Enter" && !b.signing {
		return result{}, fmt.Errorf("%w: Enter would send something; you only look now", errBadArguments)
	}
	if err := b.window.Press(ctx, in.Key); err != nil {
		return result{}, err
	}
	b.trail = append(b.trail, products.Step{Do: "press", Key: in.Key})
	return e.arrived(ctx, s, "Pressed "+in.Key)
}

/*
typeText types into a field of the sign-in page, filling in what a
placeholder stands for. The password goes into a password field alone.
*/
func (e *Engine) typeText(ctx context.Context, s *session, args json.RawMessage) (result, error) {
	var in struct {
		Text string `json:"text"`
	}
	b := s.browse
	ref, target, err := b.element(args)
	if err != nil {
		return result{}, err
	}
	if err := decode(args, &in); err != nil {
		return result{}, err
	}
	if !b.signing {
		return result{}, fmt.Errorf("%w: you may only type while signing in; now you only look", errBadArguments)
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
finishSignIn ends the part where the helper may type, and keeps the
sign-in for the next visit.
*/
func (e *Engine) finishSignIn(ctx context.Context, s *session, _ json.RawMessage) (result, error) {
	b := s.browse
	if !b.signing {
		return e.arrived(ctx, s, "You are signed in already")
	}
	asks, err := b.window.AsksPassword(ctx)
	if err != nil {
		return result{}, err
	}
	if asks {
		return result{}, fmt.Errorf("%w: the page still asks for a password, so you are not signed in yet. If the "+
			"product refuses the account, skip every screenshot with what it says", errBadArguments)
	}
	b.window.ReadOnly()
	b.signing = false
	stored, err := b.window.Save(ctx)
	if err == nil {
		err = e.Services.Products.Connections.SignedIn(ctx, b.conn, stored)
	}
	unsaved(ctx, "product_session_save_failed", err)
	out, err := e.arrived(ctx, s, "Signed in to "+b.conn.Name)
	b.trail, b.pointing = []products.Step{{Do: "open", Address: b.address}}, false
	return out, err
}

/*
capturing is one picture as the helper asks for it.
*/
type capturing struct {
	Screenshot int    `json:"screenshot"`
	Around     []int  `json:"around"`
	Shows      string `json:"what_it_shows"`
	Marks      []struct {
		Kind    string `json:"kind"`
		Element int    `json:"element"`
		Number  int    `json:"number"`
	} `json:"marks"`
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
	taken, err := b.capture(ctx, in)
	if err != nil {
		return result{}, err
	}
	row, err := e.Services.Products.Captures.Finish(ctx, h.row, taken)
	if err != nil {
		return result{}, err
	}
	h.row, h.sees = row, b.told(in, taken)
	h.settle()
	said := fmt.Sprintf("Took screenshot %d of %d", in.Screenshot, len(b.shots))
	return result{
		text: said + fmt.Sprintf(". Still to take: %v.", b.left()), step: Step{Tool: toolTakeShots, Summary: said},
	}, nil
}

/*
capture takes the picture and places the marks on what they name.
*/
func (b *browsing) capture(ctx context.Context, in capturing) (products.Taken, error) {
	var out products.Taken
	shot := browser.Shot{Around: in.Around, Pointing: b.pointing}
	recipe := products.Recipe{Steps: slices.Clone(b.trail), Pointing: b.pointing}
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
		if m.Kind == markup.KindNumber && m.Number == 0 {
			m.Number = i + 1
		}
		shot.Marked = append(shot.Marked, m.Element)
		recipe.Marks = append(recipe.Marks, products.RecipeMark{Kind: m.Kind, Number: m.Number, Target: target})
	}
	picture, err := b.window.Capture(ctx, shot)
	if err != nil {
		return out, err
	}
	if out.Marks, err = marksOn(in, picture); err != nil {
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
marksOn puts each mark where its element is in the picture.
*/
func marksOn(in capturing, picture browser.Picture) ([]markup.Mark, error) {
	var out []markup.Mark
	for _, m := range in.Marks {
		box, ok := picture.Boxes[m.Element]
		if !ok {
			return nil, fmt.Errorf("%w: [%d] does not show in that picture; show a part of the page that has it, or "+
				"leave the mark out", errBadArguments, m.Element)
		}
		out = append(out, markup.Mark{
			Kind: m.Kind, X: box.X, Y: box.Y, Width: box.Width, Height: box.Height, Number: m.Number,
		})
	}
	if err := markup.Check(out, markup.Crop{}); err != nil {
		return nil, fmt.Errorf("%w: %w", errBadArguments, err)
	}
	return out, nil
}

/*
told is what the writer reads of a picture: what it shows, the clicks
that led there and what is marked on it.
*/
func (b *browsing) told(in capturing, taken products.Taken) string {
	var out strings.Builder
	out.WriteString("Shows: " + untrusted(strings.TrimSpace(in.Shows)) + "\nSteps to it: ")
	for i, st := range taken.Recipe.Steps {
		if i > 0 {
			out.WriteString(", then ")
		}
		switch st.Do {
		case "open":
			out.WriteString("open " + st.Address)
		case "press":
			out.WriteString("press " + st.Key)
		default:
			out.WriteString(st.Do + " " + st.Target.Role + " " + untrusted(named(*st.Target)))
		}
	}
	for i, m := range taken.Recipe.Marks {
		if i == 0 {
			out.WriteString("\nMarked on it:")
		}
		what := m.Kind
		if m.Kind == markup.KindNumber {
			what = fmt.Sprintf("number %d", m.Number)
		}
		out.WriteString(" " + what + " on " + untrusted(named(m.Target)) + ";")
	}
	return strings.TrimSuffix(out.String(), ";")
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
	if _, err := b.pendingShot(in.Screenshot); err != nil {
		return result{}, err
	}
	reason := strings.TrimSpace(in.Reason)
	b.missed[in.Screenshot] = truncate(reason, 300)
	if b.signing {
		unsaved(ctx, "product_sign_in_note_failed", e.Services.Products.Connections.SignInFailed(ctx, b.conn, reason))
	}
	said := fmt.Sprintf("Could not take screenshot %d", in.Screenshot)
	return result{
		text: said + fmt.Sprintf(". Still to take: %v.", b.left()), step: Step{Tool: toolTakeShots, Summary: said},
	}, nil
}
