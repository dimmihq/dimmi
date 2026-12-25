package operator

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/app/models"
)

/*
TestLostBlur warns the reviewer only when a blurred picture went and no
blurred one came.
*/
func TestLostBlur(t *testing.T) {
	picture := func(path, page, marks string) models.ArticleCapture {
		return models.ArticleCapture{
			Paths: []string{path}, PageAddress: "https://app.example.com" + page, Marks: json.RawMessage(marks),
			Recipe: json.RawMessage(`{"steps":[{"do":"open"}]}`),
		}
	}
	const blur = `[{"kind":"blur"}]`
	before := []models.ArticleCapture{picture("a1", "/labels", blur), picture("b1", "/form", `[]`)}
	body := "a2 b2"
	op := Operation{Current: "a1 b1", Body: &body}

	lost, err := lostBlur(op, before, []models.ArticleCapture{
		picture("a2", "/labels", blur), picture("b2", "/form", `[]`),
	})
	require.NoError(t, err)
	assert.False(t, lost, "the blur came along, and the other picture never had one")

	lost, err = lostBlur(op, before, []models.ArticleCapture{
		picture("a2", "/teams", `[]`), picture("b2", "/form", `[]`),
	})
	require.NoError(t, err)
	assert.True(t, lost, "another screen took the blurred one's place")

	_, err = lostBlur(op, before, []models.ArticleCapture{picture("a2", "/labels", `[]`)})
	require.ErrorContains(t, err, "replaces")
}
