package helpcenters_test

import (
	"bytes"
	"encoding/json"
	"html"
	"image/png"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/testkit"
)

/*
cardOf is the address of the picture a page's shared link shows.
*/
func cardOf(t *testing.T, page string) string {
	t.Helper()
	found := regexp.MustCompile(`<meta property="og:image" content="([^"]+)">`).FindStringSubmatch(page)
	require.Len(t, found, 2, "the page names a picture")

	return html.UnescapeString(found[1])
}

func TestArticleSEO(t *testing.T) {
	t.Parallel()

	t.Run("goes live on publish and comes back with a restored version", func(t *testing.T) {
		t.Parallel()
		c := newCenter(t)
		id := c.published(t, testkit.JSON{"title": "Refunds", "body_markdown": "Ask us."})
		article := "/api/v1/articles/" + id
		c.d.Owner.GetJSON(article).AssertOK().AssertJSONPath("data.seo.title", nil).
			AssertJSONPath("data.seo.noindex", false).AssertJSONPath("data.seo.image_url", nil)
		c.d.Owner.PatchJSON(article, testkit.JSON{"title": "Refunds"}).AssertOK().
			AssertJSONPath("data.has_unpublished_changes", false)

		c.d.Owner.PatchJSON(article, testkit.JSON{"seo": testkit.JSON{"title": "Get a refund", "noindex": true}}).
			AssertOK().AssertJSONPath("data.seo.title", "Get a refund").AssertJSONPath("data.seo.noindex", true).
			AssertJSONPath("data.has_unpublished_changes", true)
		assert.NotContains(t, string(c.page("/articles/refunds").AssertOK().Body), "Get a refund")

		c.d.Owner.PostJSON(article+"/publications", nil).AssertOK()
		res := c.page("/articles/refunds").AssertOK().AssertHeader("X-Robots-Tag", "noindex")
		page := string(res.Body)
		assert.Contains(t, page, "<title>Get a refund</title>")
		assert.Contains(t, page, `content="noindex"`)
		assert.NotContains(t, page, "application/ld+json")
		c.page("/articles/refunds.md").AssertOK().AssertHeader("X-Robots-Tag", "noindex")
		assert.NotContains(t, string(c.page("/sitemap.xml").AssertOK().Body), "/articles/refunds")
		assert.Contains(t, string(c.page("/search?q=refunds").AssertOK().Body), "/articles/refunds")

		c.d.Owner.PatchJSON(article, testkit.JSON{"seo": testkit.JSON{"title": ""}}).AssertOK().
			AssertJSONPath("data.seo.title", nil).AssertJSONPath("data.seo.noindex", true)
		first := c.d.Owner.GetJSON(article + "/versions").AssertOK().String("data.1.id")
		c.d.Owner.PostJSON(article+"/restorations", testkit.JSON{"version_id": first}).AssertOK().
			AssertJSONPath("data.seo.noindex", false)
	})

	t.Run("draws a picture for the article and describes it to search engines", func(t *testing.T) {
		t.Parallel()
		c := newCenter(t)
		c.published(t, testkit.JSON{
			"title": `Reset </script> & "go"`, "slug": "reset", "description": "How to.", "body_markdown": "Open it.",
		})
		page := string(c.page("/articles/reset").AssertOK().Body)
		card := cardOf(t, page)
		assert.True(t, strings.HasPrefix(card, c.address("/articles/reset/social.png?v=")) ||
			strings.Contains(card, "/hc/"+c.subdomain+"/articles/reset/social.png?v="), card)
		assert.Contains(t, page, `<meta name="twitter:card" content="summary_large_image">`)

		_, rest, found := strings.Cut(page, `<script type="application/ld+json">`)
		require.True(t, found)
		raw, _, _ := strings.Cut(rest, "</script>")
		var schema struct {
			Graph []struct {
				Type     string           `json:"@type"`
				Headline string           `json:"headline"`
				Image    string           `json:"image"`
				Items    []map[string]any `json:"itemListElement"` //nolint:tagliatelle // schema.org names it so
			} `json:"@graph"`
		}
		require.NoError(t, json.Unmarshal([]byte(raw), &schema), "a title cannot end the script")
		require.Len(t, schema.Graph, 2)
		assert.Equal(t, `Reset </script> & "go"`, schema.Graph[0].Headline)
		assert.Equal(t, card, schema.Graph[0].Image)
		assert.Equal(t, "BreadcrumbList", schema.Graph[1].Type)
		assert.Len(t, schema.Graph[1].Items, 2)

		res := c.page("/articles/reset/social.png").AssertOK().AssertHeader("Content-Type", "image/png").
			AssertHeader("Cache-Control", "public, max-age=86400")
		cfg, err := png.DecodeConfig(bytes.NewReader(res.Body))
		require.NoError(t, err)
		assert.Equal(t, []int{1200, 630}, []int{cfg.Width, cfg.Height})

		c.d.Owner.PatchJSON("/api/v1/help-centers/"+c.id, testkit.JSON{
			"settings": testkit.JSON{"primary_color": "#123456"},
		}).AssertOK()
		assert.NotEqual(t, card, cardOf(t, string(c.page("/articles/reset").AssertOK().Body)),
			"a new brand color gives the picture a new address")
		c.page("/articles/nope/social.png").AssertNotFound()
	})

	t.Run("never draws a card of an article anyone may not read", func(t *testing.T) {
		t.Parallel()
		c := newCenter(t)
		c.article(t, testkit.JSON{"title": "Unreleased", "body_markdown": "Soon."})
		c.page("/articles/unreleased/social.png").AssertNotFound()

		id := c.published(t, testkit.JSON{"title": "Members only", "body_markdown": "Hi."})
		c.page("/articles/members-only/social.png").AssertOK()
		audience := c.d.Owner.PostJSON("/api/v1/audiences", testkit.JSON{
			"name": "Signed in", "rules": testkit.JSON{"visitors": "identified"},
		}).AssertCreated().String("data.id")
		c.d.Owner.PatchJSON("/api/v1/articles/"+id+"/audience", testkit.JSON{"audience_id": audience}).AssertOK()
		c.page("/articles/members-only/social.png").AssertNotFound()
	})

	t.Run("shows the team's own picture and refuses unsafe ones", func(t *testing.T) {
		t.Parallel()
		c := newCenter(t)
		kept := c.d.Owner.PostForm("/api/v1/help-images",
			testkit.FormFile{Field: "image", Name: "a.png", Contents: picture(t, 12, 6)}, nil).
			AssertCreated().String("data.url")
		id := c.published(t, testkit.JSON{
			"title": "Own", "body_markdown": "Hi.", "seo": testkit.JSON{"image_url": kept},
		})
		own := cardOf(t, string(c.page("/articles/own").AssertOK().Body))
		assert.True(t, strings.HasSuffix(own, kept) && strings.HasPrefix(own, "http"), own)

		for _, bad := range []string{
			"http://example.com/a.png", "javascript:alert(1)", "/help-images/../a.png", "//example.com/a.png", "a.png",
		} {
			c.d.Owner.PatchJSON("/api/v1/articles/"+id, testkit.JSON{"seo": testkit.JSON{"image_url": bad}}).
				AssertStatus(fhttp.StatusUnprocessableEntity).AssertJSONPath("code", "seo_image_invalid")
		}
		c.d.Owner.PatchJSON("/api/v1/articles/"+id, testkit.JSON{
			"seo": testkit.JSON{"image_url": "https://cdn.example.com/a.png"},
		}).AssertOK().AssertJSONPath("data.seo.image_url", "https://cdn.example.com/a.png")
	})

	t.Run("hides every translation and keeps the search title to the source", func(t *testing.T) {
		t.Parallel()
		c := newCenter(t)
		c.speaks(t, "fr")
		id := c.published(t, testkit.JSON{
			"title": "Export data", "body_markdown": "Use export.", "seo": testkit.JSON{"title": "Export everything"},
		})
		c.french(t, id, testkit.JSON{"title": "Exporter", "body_markdown": "Exportez."})
		french := string(c.page("/fr/articles/exporter").AssertOK().Body)
		assert.NotContains(t, french, "Export everything")
		assert.Contains(t, cardOf(t, french), "/fr/articles/exporter/social.png?v=")
		c.page("/fr/articles/exporter/social.png").AssertOK()

		c.d.Owner.PatchJSON("/api/v1/articles/"+id, testkit.JSON{"seo": testkit.JSON{"noindex": true}}).AssertOK()
		c.d.Owner.PostJSON("/api/v1/articles/"+id+"/publications", nil).AssertOK()
		page := c.page("/fr/articles/exporter").AssertOK().AssertHeader("X-Robots-Tag", "noindex")
		assert.NotContains(t, string(page.Body), `rel="alternate" hreflang=`)
		assert.NotContains(t, string(c.page("/fr/sitemap.xml").AssertOK().Body), "exporter")
	})
}
