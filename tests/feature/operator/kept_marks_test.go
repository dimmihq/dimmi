package operator_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/dimmihq/dimmi/framework/testkit"

	"github.com/dimmihq/dimmi/app/drivers/llm/fake"
)

/*
blurredArticle has an article with a picture on which a teammate blurred
a name. It returns the article and the picture's address.
*/
func (k *desk) blurredArticle(first string) (article, path string) {
	k.t.Helper()
	path = k.d.Owner.PatchJSON(captures+"/"+k.capture(first).String("data.0.id"), testkit.JSON{
		"marks": []testkit.JSON{
			{"kind": "blur", "x": 300, "y": 10, "width": 80, "height": 20},
			{"kind": "number", "x": 20, "y": 30, "width": 60, "height": 20, "number": 1},
		},
	}).AssertOK().String("data.path")
	hc := k.d.Owner.GetJSON("/api/v1/help-centers").AssertOK().String("data.0.id")
	article = k.d.Owner.PostJSON("/api/v1/help-centers/"+hc+"/articles", testkit.JSON{
		"title": "Share a board", "body_markdown": "Click **Share**.\n\n![The dialog](" + path + ")\n",
	}).AssertCreated().String("data.id")
	return article, path
}

/*
swap is an edit that puts a new picture in the place of the old one.
*/
func swap(article, path, read string) fake.Step {
	return tools(call("propose_article_edits", map[string]any{"fixes": []map[string]any{{
		"article_id": article, "suggestion_title": "Update the picture", "reason": "The button changed.",
		"edits": []map[string]any{{"find": "![The dialog](" + path + ")", "replace": pictureLine.FindString(read)}},
	}}}))
}

func TestOperatorKeepsWhatTheTeamHid(t *testing.T) {
	t.Parallel()

	t.Run("a picture that replaces another keeps its blur and marks, and needs no helper", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		first, _, d := k.withPicture()
		article, path := k.blurredArticle(first)
		looked := d.look
		start := d.writes
		d.writer = func(turn int, read string) fake.Step {
			switch turn - start {
			case 0:
				return tools(call("take_screenshots", map[string]any{"screenshots": []map[string]any{{
					"shows": "The Share dialog", "alt_text": "The dialog", "replaces": path,
				}}}))
			case 1:
				return tools(call("read_screenshots", map[string]any{}))
			case 2:
				assert.Contains(t, read, "It now reads")
				assert.Contains(t, read, "check that it still covers the right part")
				return swap(article, path, read)
			}
			return reply("Suggested.")
		}

		res := k.ask(k.thread(""), "Update the picture").AssertOK().AssertJSONPath("data.changesets.#", float64(1))

		assert.Equal(t, looked, d.look, "the kept steps lead there without a helper")
		fresh := regexpImage.FindString(res.String("data.changesets.0.operations.0.text"))
		assert.NotEqual(t, path, fresh)
		k.capture(fresh).AssertJSONPath("data.0.marks.0.kind", "blur").AssertJSONPath("data.0.marks.1.kind", "number")
		k.capture(path).AssertJSONPath("data.0.path", path)
	})

	t.Run("refuses a plain picture in the place of a blurred one", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		first, _, d := k.withPicture()
		article, path := k.blurredArticle(first)
		start, look := d.writes, d.look
		helper := d.helper
		d.helper = func(turn int, read string) fake.Step { return helper(turn-look, read) }
		var said string
		d.writer = func(turn int, read string) fake.Step {
			switch turn - start {
			case 0:
				return askFor("The Share dialog, open")
			case 1:
				return swap(article, path, read)
			}
			said = read
			return reply("Could not.")
		}

		k.ask(k.thread(""), "Update the picture").AssertOK().AssertJSONPath("data.changesets.#", float64(0))

		assert.Contains(t, said, "marked, blurred or cut the picture "+path)
	})

	t.Run("gives up when the screen has another size, so the blur would miss", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		first, w, _ := k.withPicture()
		_, path := k.blurredArticle(first)
		one := captures + "/" + k.capture(path).String("data.0.id")
		w.wider = 40

		k.d.Owner.PostJSON(one+"/retakes", nil).AssertStatus(409).AssertJSONPath("code", "capture_not_retaken")

		k.capture(path).AssertJSONPath("data.0.path", path).AssertJSONPath("data.0.status", "ready")
	})
}
