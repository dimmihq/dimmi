package operator_test

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/png"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/httpclient"

	"github.com/dimmihq/dimmi/app/actions/products"
	"github.com/dimmihq/dimmi/app/ai/operator"
	"github.com/dimmihq/dimmi/app/auth/authz"
	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/drivers/llm/fake"
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/integrations/browser"
	"github.com/dimmihq/dimmi/app/managers"
	"github.com/dimmihq/dimmi/app/models"
)

const testPassword = "Orbit-Lantern-42" //nolint:gosec // A made-up account of a made-up product.

/*
director plays Operator and its screenshot helper at once: each request
goes to the part that wrote it, which answers from what it reads.
*/
type director struct {
	*fake.LLM
	writer, helper func(turn int, read string) fake.Step

	mu           sync.Mutex
	writes, look int
	read         strings.Builder
}

/*
Stream answers one request as whoever sent it.
*/
func (d *director) Stream(ctx context.Context, req contracts.ChatRequest) (contracts.ChatStream, error) {
	last := req.Messages[len(req.Messages)-1]
	var text strings.Builder
	for _, p := range last.Parts {
		text.WriteString(p.Text)
	}
	d.mu.Lock()
	for _, m := range req.Messages {
		for _, p := range m.Parts {
			d.read.WriteString(p.Text)
		}
	}
	var out fake.Step
	if strings.HasPrefix(req.System[0].Text, "You take screenshots") {
		out = d.helper(d.look, text.String())
		d.look++
	} else {
		out = d.writer(d.writes, text.String())
		d.writes++
	}
	d.mu.Unlock()
	return fake.New(d.Provider()).Script(out).Stream(ctx, req)
}

/*
window is a browser window onto a product of two pages: a sign-in form,
and a board with a Share button that opens a dialog.
*/
type window struct {
	in       bool
	dialog   bool
	readOnly bool
	careful  bool
	typed    map[int]string
	closed   bool
}

/*
elements are what the page shows, by number.
*/
func (w *window) elements() map[int]browser.Target {
	if !w.in {
		return map[int]browser.Target{
			1: {Role: "textbox", Name: "Username"}, 2: {Role: "textbox", Name: "Password"},
			3: {Role: "button", Name: "Log in"},
		}
	}
	out := map[int]browser.Target{4: {Role: "button", Name: "Share"}, 5: {Role: "link", Name: "Log out"}}
	if w.dialog {
		out[6] = browser.Target{Role: "dialog", Name: "Share this board"}
		out[7] = browser.Target{Role: "button", Name: "Create link"}
		out[8] = browser.Target{Role: "button", Name: "Delete board"}
	}
	return out
}

func (w *window) Goto(context.Context, string) error { return nil }

func (w *window) Read(context.Context, int) (browser.View, error) {
	raw, _ := json.Marshal(w.elements())
	return browser.View{Title: "Board", URL: "https://app.example.com/board", Outline: string(raw)}, nil
}

func (w *window) Click(_ context.Context, ref int) error {
	switch ref {
	case 3:
		w.in = w.typed[1] == "maya" && w.typed[2] == testPassword
	case 4:
		w.dialog = true
	}
	return nil
}

func (w *window) Hover(context.Context, int) error { return nil }

func (w *window) Type(_ context.Context, ref int, text string) error {
	w.typed[ref] = text
	return nil
}

func (w *window) Press(context.Context, string) error { return nil }

func (w *window) Capture(_ context.Context, shot browser.Shot) (browser.Picture, error) {
	var buf bytes.Buffer
	_ = png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, 800, 400)))
	out := browser.Picture{PNG: buf.Bytes(), Width: 400, Height: 200, Scale: 2, Boxes: map[int]browser.Box{}}
	for _, ref := range shot.Marked {
		out.Boxes[ref] = browser.Box{X: 100, Y: 80, Width: 90, Height: 30}
	}
	return out, nil
}

func (w *window) TargetOf(ref int) (browser.Target, bool) {
	t, ok := w.elements()[ref]
	return t, ok
}

func (w *window) Facts(_ context.Context, ref int) (browser.Facts, error) {
	target, _ := w.TargetOf(ref)
	return browser.Facts{Password: ref == 2, InDialog: ref == 7, Submits: ref == 3, Reads: target.Name}, nil
}

func (w *window) AsksPassword(context.Context) (bool, error) { return !w.in, nil }

func (w *window) Find(context.Context, browser.Target) (int, error) { return 0, nil }

func (w *window) Restore(context.Context, browser.Storage) error { return nil }

func (w *window) Save(context.Context) (browser.Storage, error) {
	return browser.Storage{Origin: "https://app.example.com", Local: map[string]string{"token": "abc"}}, nil
}

func (w *window) ReadOnly() { w.readOnly = true }

func (w *window) Careful() { w.careful = true }

func (w *window) Billed() (string, time.Duration) { return browser.ServiceCloudflare, time.Minute }

func (w *window) Close(context.Context) { w.closed = true }

/*
oneWindow opens the test's window.
*/
type oneWindow struct{ w *window }

func (oneWindow) Configured() bool { return true }

func (o oneWindow) Open(context.Context, browser.Options) (operator.Window, error) { return o.w, nil }

/*
withProduct connects a product with a test account, and has Operator
and its helper answered by the director.
*/
func (k *desk) withProduct(d *director) *window {
	k.t.Helper()
	d.LLM = k.llm
	a := k.d.TC.App
	a.LLM.Extend(enums.AIProvider("fake"), func(
		context.Context, *managers.LLMManager, models.AiProviderKey, managers.Credentials, *httpclient.Client,
	) (contracts.LLM, error) {
		return d, nil
	})
	w := &window{typed: map[int]string{}}
	engine := a.Actions.OperatorAgent.Engine
	engine.Services.Products.Browser = oneWindow{w}
	ws := k.d.TC.Workspace
	admin := authz.NewMembership(ws.Workspace, ws.Owner, []string{"articles:read", "ai_actions:manage"})
	k.d.TC.InWorkspace(func(ctx context.Context) error {
		_, err := a.Actions.Products.Connections.Create(ctx, products.ConnectionInput{
			Membership: admin, Name: new("Orbit"), Address: new("https://app.example.com"),
			Username: new("maya"), Password: new(testPassword),
		})
		return err
	})
	return w
}

/*
signIn are the helper's first turns.
*/
func signIn(turn int) (fake.Step, bool) {
	steps := []fake.Step{
		tools(call("type_text", map[string]any{"element": 1, "text": "{{username}}"})),
		tools(call("type_text", map[string]any{"element": 2, "text": "{{password}}"})),
		tools(call("click", map[string]any{"element": 3})),
		tools(call("finish_sign_in", map[string]any{})),
	}
	if turn < len(steps) {
		return steps[turn], true
	}
	return fake.Step{}, false
}

var pictureLine = regexp.MustCompile(`!\[[^\]]*\]\(screenshot:acap_[0-9a-z]+\)`)

/*
askFor is Operator's first turn: the pictures the article needs.
*/
func askFor(shows ...string) fake.Step {
	list := make([]map[string]any, 0, len(shows))
	for _, s := range shows {
		list = append(list, map[string]any{"shows": s, "alt_text": s})
	}
	return tools(call("take_screenshots", map[string]any{"screenshots": list}))
}

/*
unmarkedShot takes the first picture, which has nothing to press.
*/
func unmarkedShot() fake.Step {
	return tools(call("take_screenshot", map[string]any{
		"screenshot": 1, "what_it_shows": "x", "nothing_to_mark": "a result",
	}))
}

/*
suggest is an article whose text holds the lines given.
*/
func suggest(lines ...string) fake.Step {
	return tools(call("propose_new_article", map[string]any{
		"article_title": "Share a board", "suggestion_title": "Add a guide to sharing", "reason": "Customers ask.",
		"article_body": "Click **Share**.\n\n" + strings.Join(lines, "\n\n"),
	}))
}

func TestOperatorTakesScreenshots(t *testing.T) {
	t.Parallel()

	t.Run("writes an article with a picture a helper took, billed to the workspace", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		var line string
		d := &director{
			writer: func(turn int, read string) fake.Step {
				switch turn {
				case 0:
					return askFor("The Share dialog, open")
				case 1:
					line = pictureLine.FindString(read)
					return tools(call("read_screenshots", map[string]any{}))
				case 2:
					assert.Contains(t, read, "the dialog Share this board")
					assert.Contains(t, read, `click button <untrusted>"Share"</untrusted>`)
					return suggest(line)
				}
				return reply("Suggested.")
			},
			helper: func(turn int, _ string) fake.Step {
				if s, ok := signIn(turn); ok {
					return s
				}
				if turn == 4 {
					return tools(call("click", map[string]any{"element": 4}))
				}
				return tools(call("take_screenshot", map[string]any{
					"screenshot": 1, "what_it_shows": "the dialog Share this board", "around": []int{6},
					"marks": []map[string]any{{"kind": "arrow", "element": 7}},
				}))
			},
		}
		w := k.withProduct(d)

		res := k.ask(k.thread(""), "Write an article on sharing a board, with screenshots").AssertOK()

		body := res.String("data.changesets.0.operations.0.text")
		assert.Regexp(t, `!\[The Share dialog, open\]\(/help-images/[0-9a-f-]+\.png\)`, body)
		assert.True(t, w.readOnly)
		assert.True(t, w.closed)
		assert.NotContains(t, d.read.String(), testPassword)
		assert.Equal(t, 1, k.count("SELECT count(*) FROM article_captures WHERE status = 'ready' "+
			"AND recipe->'steps'->1->'target'->>'name' = 'Share' AND marks->0->>'kind' = 'arrow'"))
		assert.Equal(t, 1, k.count("SELECT count(*) FROM ai_runs WHERE config_snapshot->>'purpose' = 'screenshots' "+
			"AND status = 'completed' AND input_tokens > 0"))
		assert.Equal(t, 1, k.count("SELECT count(*) FROM ai_run_steps WHERE provider = 'cloudflare:browser-run' "+
			"AND cost_micros = 1500"))
		assert.Equal(t, 1, k.count("SELECT count(*) FROM product_connections WHERE signed_in_at IS NOT NULL "+
			"AND session_encrypted IS NOT NULL"))
	})

	t.Run("refuses an article that names a picture that was not taken", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		var line, refused string
		d := &director{
			writer: func(turn int, read string) fake.Step {
				switch turn {
				case 0:
					return askFor("A page the product does not have")
				case 1:
					line = pictureLine.FindString(read)
					return suggest(line)
				case 2:
					refused = read
					return suggest()
				}
				return reply("Suggested without a picture.")
			},
			helper: func(turn int, _ string) fake.Step {
				if s, ok := signIn(turn); ok {
					return s
				}
				return tools(call("skip_screenshot", map[string]any{"screenshot": 1, "reason": "No such page."}))
			},
		}
		k.withProduct(d)

		res := k.ask(k.thread(""), "Write it with a screenshot").AssertOK()

		require.NotEmpty(t, line)
		assert.Contains(t, refused, "was not taken: No such page.")
		assert.NotContains(t, res.String("data.changesets.0.operations.0.text"), "![")
	})
}

/*
TestOperatorBrowsesWithinItsLimits is what a helper may do in the product,
with and without leave to change its test account.
*/
func TestOperatorBrowsesWithinItsLimits(t *testing.T) {
	t.Parallel()

	t.Run("only looks once it is signed in, and types the password into a password field alone", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		var answers []string
		tried := []fake.Step{
			tools(call("type_text", map[string]any{"element": 1, "text": "{{password}}"})),
			unmarkedShot(),
			tools(call("type_text", map[string]any{"element": 1, "text": "{{username}}"})),
			tools(call("type_text", map[string]any{"element": 2, "text": "{{password}}"})),
			tools(call("click", map[string]any{"element": 3})),
			tools(call("finish_sign_in", map[string]any{})),
			tools(call("type_text", map[string]any{"element": 4, "text": "hello"})),
			tools(call("press_key", map[string]any{"key": "Enter"})),
			tools(call("click", map[string]any{"element": 5})),
			tools(call("click", map[string]any{"element": 4})),
			tools(call("click", map[string]any{"element": 7})),
			unmarkedShot(),
		}
		d := &director{
			writer: func(turn int, _ string) fake.Step {
				return []fake.Step{
					askFor("The board"), tools(call("read_screenshots", map[string]any{})), reply("Done."),
				}[turn]
			},
			helper: func(turn int, read string) fake.Step {
				answers = append(answers, read)
				return tried[turn]
			},
		}
		k.withProduct(d)

		k.ask(k.thread(""), "Take a picture of the board").AssertOK()

		require.Len(t, answers, len(tried))
		assert.Contains(t, answers[1], "is not a password field")
		assert.Contains(t, answers[2], "call finish_sign_in first")
		assert.Contains(t, answers[7], "you only look")
		assert.Contains(t, answers[8], "you only look")
		assert.Contains(t, answers[9], "signs out")
		assert.Contains(t, answers[11], "would save or change something")
	})

	t.Run("fills in and saves where an admin allows it, and still never deletes", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		var answers []string
		var read string
		tried := []fake.Step{
			tools(call("click", map[string]any{"element": 4})),
			tools(call("type_text", map[string]any{"element": 6, "text": "Renewal reminder"})),
			tools(call("type_text", map[string]any{"element": 6, "text": "{{password}}"})),
			tools(call("click", map[string]any{"element": 8})),
			tools(call("click", map[string]any{"element": 7})),
			unmarkedShot(),
		}
		d := &director{
			writer: func(turn int, got string) fake.Step {
				read = got
				return []fake.Step{
					askFor("The new link"), tools(call("read_screenshots", map[string]any{})), reply("Done."),
				}[turn]
			},
			helper: func(turn int, read string) fake.Step {
				if step, ok := signIn(turn); ok {
					return step
				}
				answers = append(answers, read)
				return tried[turn-4]
			},
		}
		w := k.withProduct(d)
		_, err := k.d.TC.Operator().Exec(t.Context(), "UPDATE product_connections SET allow_changes = true")
		require.NoError(t, err)

		k.ask(k.thread(""), "Take a picture of the new link").AssertOK()

		require.Len(t, answers, len(tried))
		assert.True(t, w.careful)
		assert.False(t, w.readOnly)
		assert.Equal(t, "Renewal reminder", w.typed[6])
		assert.Contains(t, answers[3], "never a password")
		assert.Contains(t, answers[4], "never delete, pay, send or invite")
		assert.Contains(t, answers[5], "Clicked")
		assert.Contains(t, read, `type <untrusted>"Renewal reminder"</untrusted> into`)
	})
}

/*
TestOperatorPicturesArePlain is that a picture points at something, and
that pictures are only offered where they can be taken.
*/
func TestOperatorPicturesArePlain(t *testing.T) {
	t.Parallel()

	t.Run("asks for a mark, and refuses an article that tells customers what it could not check", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		var unmarked, doubted, line string
		d := &director{
			writer: func(turn int, read string) fake.Step {
				switch turn {
				case 0:
					return askFor("The Share dialog")
				case 1:
					line = pictureLine.FindString(read)
					return suggest(line + "\n\nThe save button was not confirmed here.")
				case 2:
					doubted = read
					return suggest(line)
				}
				return reply("Suggested.")
			},
			helper: func(turn int, read string) fake.Step {
				if s, ok := signIn(turn); ok {
					return s
				}
				shot := map[string]any{"screenshot": 1, "what_it_shows": "the board"}
				if turn == 5 {
					unmarked = read
					shot["marks"] = []map[string]any{{"kind": "arrow", "element": 4}}
				}
				return tools(call("take_screenshot", shot))
			},
		}
		k.withProduct(d)

		k.ask(k.thread(""), "Write an article on sharing a board, with screenshots").AssertOK()

		assert.Contains(t, unmarked, "mark the control the reader uses next")
		assert.Contains(t, doubted, "A customer must not read what you could not check")
	})

	t.Run("says so when no product is connected", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		k.d.TC.App.Actions.OperatorAgent.Engine.Services.Products.Browser = oneWindow{&window{}}
		k.llm.Script(askFor("The board"), reply("Connect one."))

		k.ask(k.thread(""), "Take a picture of the board").AssertOK()

		assert.Contains(t, k.toolResult(), "no product is connected")
	})

	t.Run("is not offered on an install without a browser", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		k.llm.Script(reply("Hello."))

		k.ask(k.thread(""), "Hello").AssertOK()

		assert.NotContains(t, offered(k.llm.Sent()[0]), "take_screenshots")
	})
}
