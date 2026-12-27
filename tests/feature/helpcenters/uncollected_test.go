package helpcenters_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/testkit"
)

/*
otherArticles returns the group of articles in no collection as the page
shows it, once for each place it is drawn.
*/
func otherArticles(html string) []string {
	var out []string
	for _, part := range strings.Split(html, `<section aria-label="Articles">`)[1:] {
		group, _, _ := strings.Cut(part, "</section>")
		out = append(out, group)
	}

	return out
}

func TestArticlesInNoCollection(t *testing.T) {
	t.Parallel()

	t.Run("lists them after the collections, on the home page and in the menu", func(t *testing.T) {
		t.Parallel()
		c := newCenter(t)
		c.published(t, testkit.JSON{"title": "Reset your password", "body_markdown": "Ask for a link."})
		col := c.d.Owner.PostJSON("/api/v1/help-centers/"+c.id+"/collections", testkit.JSON{"name": "Billing"}).
			AssertCreated().String("data.id")
		c.published(t, testkit.JSON{"title": "Read an invoice", "collection_id": col, "body_markdown": "Totals."})

		home := string(c.page("").AssertOK().Body)
		groups := otherArticles(home)
		require.Len(t, groups, 2)
		for _, group := range groups {
			assert.Contains(t, group, "Reset your password")
			assert.NotContains(t, group, "Read an invoice")
			assert.NotContains(t, group, "/collections/")
		}
		assert.Less(t, strings.LastIndex(home, `<section aria-label="Billing">`),
			strings.LastIndex(home, `<section aria-label="Articles">`))

		menu := otherArticles(string(c.page("/articles/reset-your-password").AssertOK().Body))
		require.Len(t, menu, 1)
		assert.Contains(t, menu[0], `aria-current="page"`)
	})

	t.Run("shows no such group when every article has a collection", func(t *testing.T) {
		t.Parallel()
		c := newCenter(t)
		col := c.d.Owner.PostJSON("/api/v1/help-centers/"+c.id+"/collections", testkit.JSON{"name": "Billing"}).
			AssertCreated().String("data.id")
		c.published(t, testkit.JSON{"title": "Read an invoice", "collection_id": col, "body_markdown": "Totals."})

		assert.Empty(t, otherArticles(string(c.page("").AssertOK().Body)))
	})

	t.Run("lists the articles of a deleted collection", func(t *testing.T) {
		t.Parallel()
		c := newCenter(t)
		col := c.d.Owner.PostJSON("/api/v1/help-centers/"+c.id+"/collections", testkit.JSON{"name": "Billing"}).
			AssertCreated().String("data.id")
		c.published(t, testkit.JSON{"title": "Read an invoice", "collection_id": col, "body_markdown": "Totals."})
		c.d.Owner.Delete("/api/v1/collections/" + col).AssertNoContent()

		groups := otherArticles(string(c.page("").AssertOK().Body))
		require.NotEmpty(t, groups)
		assert.Contains(t, groups[0], "Read an invoice")
	})
}
