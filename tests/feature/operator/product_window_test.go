package operator_test

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/png"
	"time"

	"github.com/dimmihq/dimmi/app/integrations/browser"
)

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
	pressed  []string
	/* What an error message over the page says. */
	trouble string
	/* The product asks for the username alone first. */
	emailFirst bool
	/* How much wider the screen has become. */
	wider int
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
	out := map[int]browser.Target{
		4: {Role: "button", Name: "Share"}, 5: {Role: "link", Name: "Log out"},
		9: {Role: "searchbox", Name: "Search boards"},
	}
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
	title := "Board"
	if !w.in {
		title = "Sign in or create an account"
	}
	return browser.View{Title: title, URL: "https://app.example.com/board", Outline: string(raw)}, nil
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

func (w *window) Press(_ context.Context, key string) error {
	w.pressed = append(w.pressed, key)
	return nil
}

func (w *window) Drag(context.Context, int, int) error { return nil }

func (w *window) Scroll(context.Context, string) error { return nil }

func (w *window) Choose(context.Context, int, string) error { return nil }

func (w *window) Capture(_ context.Context, shot browser.Shot) (browser.Picture, error) {
	var buf bytes.Buffer
	_ = png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, 800+2*w.wider, 400)))
	out := browser.Picture{
		PNG: buf.Bytes(), Width: float64(400 + w.wider), Height: 200, Scale: 2, Boxes: map[int]browser.Box{},
		Elements: []browser.Box{{X: 100, Y: 80, Width: 90, Height: 30}},
	}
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
	return browser.Facts{
		Password: ref == 2, InDialog: ref == 7, Submits: ref == 3, Searches: ref == 9, Reads: target.Name,
	}, nil
}

func (w *window) Trouble(context.Context) (string, error) { return w.trouble, nil }

/*
AsksPassword reports a password field, which some products show only
after the username.
*/
func (w *window) AsksPassword(context.Context) (bool, error) {
	return !w.in && (!w.emailFirst || w.typed[1] != ""), nil
}

func (w *window) Find(_ context.Context, t browser.Target) (int, error) {
	for ref, target := range w.elements() {
		if target.Role == t.Role && target.Name == t.Name {
			return ref, nil
		}
	}
	return 0, browser.ErrNoElement
}

func (w *window) Restore(context.Context, browser.Storage) error { return nil }

func (w *window) Save(context.Context) (browser.Storage, error) {
	return browser.Storage{Origin: "https://app.example.com", Local: map[string]string{"token": "abc"}}, nil
}

func (w *window) ReadOnly() { w.readOnly = true }

func (w *window) Careful() { w.careful = true }

func (w *window) Billed() (string, time.Duration) { return browser.ServiceCloudflare, time.Minute }

func (w *window) Close(context.Context) { w.closed = true }
