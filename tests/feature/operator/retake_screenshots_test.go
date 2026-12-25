package operator_test

import (
	"net/url"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/dimmihq/dimmi/framework/testkit"

	"github.com/dimmihq/dimmi/app/drivers/llm/fake"
)

const captures = "/api/v1/article-captures"

var regexpImage = regexp.MustCompile(`/help-images/[0-9a-f-]+\.png`)

/*
withPicture has a helper take one picture of the Share dialog, with an
arrow, and returns where the article shows it.
*/
func (k *desk) withPicture() (path string, w *window, d *director) {
	k.t.Helper()
	d = &director{
		writer: func(turn int, read string) fake.Step {
			if turn == 0 {
				return askFor("The Share dialog, open")
			}
			if turn == 1 {
				return suggest(pictureLine.FindString(read))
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
				"screenshot": 1, "what_it_shows": "the dialog", "around": []int{6},
				"marks": []map[string]any{{"kind": "arrow", "element": 7}},
			}))
		},
	}
	w = k.withProduct(d)
	res := k.ask(k.thread(""), "Write an article on sharing a board, with screenshots").AssertOK()
	path = regexpImage.FindString(res.String("data.changesets.0.operations.0.text"))
	return path, w, d
}

/*
capture is the screenshot behind a picture, as the article editor finds
it.
*/
func (k *desk) capture(path string) *testkit.Response {
	k.t.Helper()
	return k.d.Owner.GetJSON(captures + "?paths=" + url.QueryEscape(path)).AssertOK()
}

func TestTeammatesChangeScreenshots(t *testing.T) {
	t.Parallel()

	t.Run("takes the same picture again without a model, and keeps the marks a teammate placed", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		first, w, d := k.withPicture()
		one := captures + "/" + k.capture(first).String("data.0.id")

		marked := k.d.Owner.PatchJSON(one, testkit.JSON{"marks": []testkit.JSON{
			{"kind": "box", "x": 20, "y": 30, "width": 60, "height": 20},
		}}).AssertOK()
		marked.AssertJSONPath("data.marks.0.kind", "box").AssertJSONPath("data.paths.0", first)
		assert.NotEqual(t, first, marked.String("data.path"))

		looked := d.look
		w.dialog = false
		again := k.d.Owner.PostJSON(one+"/retakes", nil).AssertCreated()

		assert.Equal(t, looked, d.look, "the kept steps lead there without a helper")
		assert.True(t, w.dialog)
		again.AssertJSONPath("data.marks.0.kind", "box").AssertJSONPath("data.marks.0.x", 20)
		assert.NotEqual(t, marked.String("data.path"), again.String("data.path"))
		k.capture(first).AssertJSONPath("data.0.path", again.String("data.path"))
		k.d.Owner.GetJSON(one+"/original").AssertOK().AssertHeader("Cache-Control", "private, no-store")
	})

	t.Run("refuses marks outside the picture", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		first, _, _ := k.withPicture()

		k.d.Owner.PatchJSON(captures+"/"+k.capture(first).String("data.0.id"), testkit.JSON{"marks": []testkit.JSON{
			{"kind": "box", "x": 5000, "y": 30, "width": 60, "height": 20},
		}}).AssertStatus(422)
	})

	t.Run("says where marks and elements are, and keeps a mark where a teammate put it", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		first, _, _ := k.withPicture()
		shown := k.capture(first)
		shown.AssertJSONPath("data.0.elements.0.width", 90).AssertJSONPath("data.0.marks.0.kind", "arrow")
		assert.NotEmpty(t, shown.String("data.0.marks.0.from.x"), "where the arrow was drawn")
		one := captures + "/" + shown.String("data.0.id")

		k.d.Owner.PatchJSON(one, testkit.JSON{"marks": []testkit.JSON{
			{
				"kind": "arrow", "x": 40, "y": 40, "width": 60, "height": 50, "color": "blue", "size": "large",
				"from": testkit.JSON{"x": 40, "y": 90}, "to": testkit.JSON{"x": 100, "y": 40},
			},
			{"kind": "text", "x": 200, "y": 20, "width": 80, "height": 30, "text": "Start here"},
		}}).AssertOK()

		k.d.Owner.PostJSON(one+"/retakes", nil).AssertCreated().
			AssertJSONPath("data.marks.0.to.x", 100).AssertJSONPath("data.marks.0.color", "blue").
			AssertJSONPath("data.marks.1.text", "Start here")
		k.d.Owner.PatchJSON(one, testkit.JSON{"marks": []testkit.JSON{
			{"kind": "text", "x": 200, "y": 20, "width": 80, "height": 30, "text": "从这里开始"},
		}}).AssertStatus(422)
	})

	t.Run("cannot retake a picture of a product that is no longer connected", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		first, _, _ := k.withPicture()
		product := k.d.Owner.GetJSON("/api/v1/product-connections").AssertOK().String("data.0.id")
		k.d.Owner.Delete("/api/v1/product-connections/" + product).AssertNoContent()

		shown := k.capture(first).AssertJSONPath("data.0.can_retake", false)
		k.d.Owner.PostJSON(captures+"/"+shown.String("data.0.id")+"/retakes", nil).
			AssertStatus(409).AssertJSONPath("code", "product_not_connected")
	})
}
