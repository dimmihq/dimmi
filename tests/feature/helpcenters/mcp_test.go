package helpcenters_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/testkit"
)

/*
ask sends the help center one MCP message as an AI assistant, with no
credential, under the path's language.
*/
func (c center) ask(language, method string, params testkit.JSON) *testkit.Response {
	return c.d.TC.Client().WithHeader("Accept", "application/json, text/event-stream").
		PostJSON(c.address(language+"/mcp"), testkit.JSON{
			"jsonrpc": "2.0", "id": 1, "method": method, "params": params,
		})
}

/*
use calls a tool of the help center's MCP server.
*/
func (c center) use(language, tool string, args testkit.JSON) *testkit.Response {
	return c.ask(language, "tools/call", testkit.JSON{"name": tool, "arguments": args}).AssertOK()
}

func TestHelpCenterMCP(t *testing.T) {
	t.Parallel()

	t.Run("introduces the help center and offers three tools that only read", func(t *testing.T) {
		t.Parallel()
		c := newCenter(t)
		c.d.Owner.PatchJSON("/api/v1/help-centers/"+c.id, testkit.JSON{"name": "Acme Docs"}).AssertOK()

		c.ask("", "initialize", testkit.JSON{
			"protocolVersion": "2025-06-18", "capabilities": testkit.JSON{},
			"clientInfo": testkit.JSON{"name": "assistant", "version": "1"},
		}).AssertOK().AssertJSONPath("result.serverInfo.title", "Acme Docs")

		res := c.ask("", "tools/list", testkit.JSON{}).AssertOK().
			AssertJSONPath("result.tools.0.name", "fetch").
			AssertJSONPath("result.tools.1.name", "list_collections").
			AssertJSONPath("result.tools.2.name", "search")
		assert.Equal(t, 3, strings.Count(string(res.Body), `"readOnlyHint":true`))
	})

	t.Run("searches and reads published articles, linking their pages", func(t *testing.T) {
		t.Parallel()
		c := newCenter(t)
		c.published(t, testkit.JSON{
			"title": "Reset your password", "description": "Get back in.", "body_markdown": "Open **Sign in**.",
		})
		c.article(t, testkit.JSON{"title": "Unreleased password draft", "body_markdown": "Secret."})
		url := c.d.Owner.GetJSON("/api/v1/help-centers/"+c.id).AssertOK().String("data.url") +
			"/articles/reset-your-password"

		found := c.use("", "search", testkit.JSON{"query": "password"}).
			AssertJSONPath("result.structuredContent.results.0.id", "reset-your-password").
			AssertJSONPath("result.structuredContent.results.0.url", url)
		assert.NotContains(t, string(found.Body), "Unreleased")

		for _, id := range []string{"reset-your-password", url, url + ".md?ref=1#top"} {
			c.use("", "fetch", testkit.JSON{"id": id}).
				AssertJSONPath("result.structuredContent.title", "Reset your password").
				AssertJSONPath("result.structuredContent.text", "Open **Sign in**.").
				AssertJSONPath("result.structuredContent.url", url).
				AssertJSONPath("result.structuredContent.metadata.description", "Get back in.")
		}

		missing := c.use("", "fetch", testkit.JSON{"id": "unreleased-password-draft"}).
			AssertJSONPath("result.isError", true)
		assert.Contains(t, missing.String("result.content.0.text"), "No public article has this id.")
		assert.NotContains(t, string(missing.Body), "structuredContent", "clients check it against the output schema")
	})

	t.Run("lists collections and what is inside one", func(t *testing.T) {
		t.Parallel()
		c := newCenter(t)
		collections := "/api/v1/help-centers/" + c.id + "/collections"
		parent := c.d.Owner.PostJSON(collections, testkit.JSON{"name": "Account"}).AssertCreated().String("data.id")
		child := c.d.Owner.PostJSON(collections, testkit.JSON{"name": "Security", "parent_id": parent}).
			AssertCreated().String("data.id")
		c.published(t, testkit.JSON{"title": "Two factors", "body_markdown": "On.", "collection_id": child})
		c.published(t, testkit.JSON{"title": "Loose end", "body_markdown": "Off."})

		top := c.use("", "list_collections", nil).
			AssertJSONPath("result.structuredContent.collections.0.id", "account").
			AssertJSONPath("result.structuredContent.collections.0.articles", float64(1)).
			AssertJSONPath("result.structuredContent.articles.0.id", "loose-end")
		assert.NotContains(t, string(top.Body), "security")
		assert.NotContains(t, string(top.Body), "two-factors")
		c.use("", "list_collections", testkit.JSON{"collection": "account"}).
			AssertJSONPath("result.structuredContent.collections.0.id", "security")
		c.use("", "list_collections", testkit.JSON{"collection": "security"}).
			AssertJSONPath("result.structuredContent.articles.0.id", "two-factors")
		c.use("", "list_collections", testkit.JSON{"collection": "nope"}).
			AssertJSONPath("result.isError", true)
	})

	t.Run("never shows an article kept to an audience", func(t *testing.T) {
		t.Parallel()
		c := newCenter(t)
		users := c.audience(t, "Signed-in users", testkit.JSON{"visitors": "identified"})
		id := c.published(t, testkit.JSON{"title": "Enterprise billing", "body_markdown": "Invoices go out monthly."})
		c.d.Owner.PatchJSON("/api/v1/articles/"+id+"/audience", testkit.JSON{"audience_id": users}).AssertOK()

		for _, res := range []*testkit.Response{
			c.use("", "search", testkit.JSON{"query": "invoices"}),
			c.use("", "fetch", testkit.JSON{"id": "enterprise-billing"}),
			c.use("", "list_collections", nil),
		} {
			assert.NotContains(t, string(res.Body), "Enterprise billing")
			assert.NotContains(t, string(res.Body), "Invoices go out")
		}
	})

	t.Run("reads in the language its address names", func(t *testing.T) {
		t.Parallel()
		c := newCenter(t)
		c.speaks(t, "fr")
		id := c.published(t, testkit.JSON{"title": "Reset your password", "body_markdown": "Open Sign in."})
		c.french(t, id, testkit.JSON{
			"title": "Changer de mot de passe", "body_markdown": "Ouvrez la page.",
		})

		c.use("/fr", "search", testkit.JSON{"query": "passe"}).
			AssertJSONPath("result.structuredContent.results.0.id", "changer-de-mot-de-passe")
		c.use("/en", "fetch", testkit.JSON{"id": "reset-your-password"}).
			AssertJSONPath("result.structuredContent.text", "Open Sign in.")
		c.ask("/de", "tools/list", testkit.JSON{}).AssertNotFound()
	})

	t.Run("answers only posts to a help center that exists, and limits each address", func(t *testing.T) {
		t.Parallel()
		c := newCenter(t)
		c.d.TC.Client().WithHeader("Accept", "text/event-stream").Send("GET", c.address("/mcp"), nil).
			AssertStatus(fhttp.StatusMethodNotAllowed)
		c.d.TC.Client().WithHeader("Accept", "application/json, text/event-stream").
			PostJSON("/hc/nobody-here/mcp", testkit.JSON{"jsonrpc": "2.0", "id": 1, "method": "ping"}).AssertNotFound()

		res := c.ask("", "ping", nil).AssertOK()
		require.Equal(t, "300", res.Header.Get("X-RateLimit-Limit"))
	})

	t.Run("offers its address in every article's menu", func(t *testing.T) {
		t.Parallel()
		c := newCenter(t)
		c.published(t, testkit.JSON{"title": "Reset your password", "body_markdown": "Open Sign in."})
		root := c.d.Owner.GetJSON("/api/v1/help-centers/" + c.id).AssertOK().String("data.url")

		page := string(c.page("/articles/reset-your-password").AssertOK().Body)
		assert.Contains(t, page, `data-copy-text="`+root+`/mcp"`)
		assert.Contains(t, page, "Connect to Claude, ChatGPT, or Cursor")
	})
}
