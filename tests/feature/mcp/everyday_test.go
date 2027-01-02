package mcp_test

import (
	"encoding/json"
	"maps"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/mcp"
	"github.com/dimmihq/dimmi/framework/testkit"

	appauth "github.com/dimmihq/dimmi/app/auth"
	"github.com/dimmihq/dimmi/app/mcpserver"
	"github.com/dimmihq/dimmi/tests"
)

/*
maxEverydayTools is how many tools an assistant is asked to choose from.
Raising it is a decision, not a side effect of a new endpoint.
*/
const maxEverydayTools = 66

/*
run calls a tool that must succeed and returns its structured result.
*/
func run(t *testing.T, c *mcp.Client, tool string, args map[string]any) map[string]any {
	t.Helper()
	res, err := c.CallTool(t.Context(), tool, args)
	require.NoError(t, err)
	require.False(t, res.IsError, res.Text)

	var out map[string]any
	require.NoError(t, json.Unmarshal(res.Structured, &out))

	return out
}

/*
approve calls a tool that asks first, checks that it did, and calls it
again with the person's approval.
*/
func approve(t *testing.T, c *mcp.Client, tool string, args map[string]any) map[string]any {
	t.Helper()
	held := run(t, c, tool, args)
	require.Equal(t, "approval_required", held["status"])

	again := maps.Clone(args)
	again["confirmation_token"] = held["confirmation_token"]

	return run(t, c, tool, again)
}

/*
record is the record a tool's structured result holds.
*/
func record(t *testing.T, result map[string]any) map[string]any {
	t.Helper()
	data, ok := result["data"].(map[string]any)
	require.True(t, ok, result)

	return data
}

/*
kinds are the kinds a blend picks between without the id of a record.
*/
func kinds(blend string) []string {
	var out []string

	for _, b := range mcpserver.Everyday().Blends {
		if b.Name != blend {
			continue
		}

		for _, pick := range b.Picks {
			if len(pick.Keep) == 0 || pick.Keep[0] == "q" {
				out = append(out, pick.Kind)
			}
		}
	}

	return out
}

/*
list reads a JSON array of objects.
*/
func list(t *testing.T, value any) []map[string]any {
	t.Helper()
	items, ok := value.([]any)
	require.True(t, ok, value)
	require.NotEmpty(t, items)

	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		object, ok := item.(map[string]any)
		require.True(t, ok, item)
		out = append(out, object)
	}

	return out
}

/*
everyday connects the owner's agent to /mcp with the scopes it asks for.
*/
func everyday(t *testing.T, d tests.Desk) *mcp.Client {
	t.Helper()
	_, token := d.TC.MintToken(d.TC.Workspace.Owner, mcpserver.Everyday().Scopes...)

	return agentAt(t, d, "/mcp", token)
}

/*
explained checks that the server names only tools it offers and explains
every argument.
*/
func explained(t *testing.T, c *mcp.Client) {
	t.Helper()

	tools, next, err := c.ListTools(t.Context(), "")
	require.NoError(t, err)
	require.Empty(t, next)

	offered := make([]string, 0, len(tools))
	for _, tool := range tools {
		offered = append(offered, tool.Name)
	}

	guide, err := c.CallTool(t.Context(), "dimmi_guide", map[string]any{})
	require.NoError(t, err)

	texts := map[string]string{"guide": guide.Text}
	for _, tool := range tools {
		texts[tool.Name] = tool.Description + string(tool.InputSchema)
		assert.NotContains(t, string(tool.InputSchema), `"description":""`, tool.Name)
		assert.NotEmpty(t, tool.Description, tool.Name)
	}

	for where, text := range texts {
		assert.NotRegexp(t, `(GET|POST|PATCH|PUT|DELETE) /`, text, where)

		for _, name := range regexp.MustCompile(`\bdimmi_[a-z0-9_]+`).FindAllString(text, -1) {
			assert.Contains(t, offered, name, where)
		}
	}
}

func TestEverydayTools(t *testing.T) {
	t.Parallel()

	t.Run("offers a few dozen tools to a token with its scopes", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)

		tools := names(t, everyday(t, d))

		assert.ElementsMatch(t, append(mcpserver.Everyday().Names(), "dimmi_guide"), tools)
		assert.LessOrEqual(t, len(tools), maxEverydayTools)
	})

	t.Run("needs every scope it asks for", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		without := opened(t, d, "billing:read")

		for _, scope := range mcpserver.Everyday().Scopes {
			assert.Greater(t, opened(t, d, scope), without, scope+" opens nothing")
		}
	})

	t.Run("names only tools it offers and explains every argument", func(t *testing.T) {
		t.Parallel()
		explained(t, everyday(t, tests.NewDesk(t)))
	})
}

func TestEverydayWork(t *testing.T) {
	t.Parallel()

	t.Run("writes, publishes, changes and takes down an article", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		c := everyday(t, d)
		centers := run(t, c, "dimmi_list_workspace_items", map[string]any{"kind": "help_centers"})
		center := list(t, centers["data"])[0]["id"]

		article := record(t, run(t, c, "dimmi_save_article", map[string]any{
			"help_center": center, "title": "Refunds", "body_markdown": "Ask within 30 days.",
		}))
		id := article["id"]
		assert.Equal(t, "draft", article["status"])

		published := record(t, approve(t, c, "dimmi_publish_content", map[string]any{"article": id}))
		assert.Equal(t, "published", published["status"])

		changed := record(t, run(t, c, "dimmi_save_article", map[string]any{
			"article": id, "title": "Refund policy", "lock_version": published["lock_version"],
		}))
		assert.Equal(t, "Refund policy", changed["title"])
		assert.Equal(t, id, changed["id"])

		approve(t, c, "dimmi_unpublish_content", map[string]any{"article": id})
		read := record(t, run(t, c, "dimmi_get_record", map[string]any{"id": id}))
		assert.Equal(t, "draft", read["status"])

		drafts := run(t, c, "dimmi_list_help_center_content", map[string]any{
			"kind": "articles", "help_center": center, "status": "draft",
		})
		assert.NotEmpty(t, drafts["data"])
	})

	t.Run("does not take an article down through a save", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)

		res, err := everyday(t, d).CallTool(t.Context(), "dimmi_save_article",
			map[string]any{"article": "art_00000000000000000000000000", "status": "draft"})
		require.NoError(t, err)

		assert.True(t, res.IsError)
		assert.Contains(t, res.Text, `"status" is not an argument of this tool`)
	})

	t.Run("creates a customer, changes it and reads it by its id", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		c := everyday(t, d)

		contact := record(t, run(t, c, "dimmi_save_contact", map[string]any{"email": "ana@example.com"}))
		run(t, c, "dimmi_save_contact", map[string]any{"contact_id": contact["id"], "name": "Ana Lima"})
		read := record(t, run(t, c, "dimmi_get_record", map[string]any{"id": contact["id"]}))

		assert.Equal(t, "Ana Lima", read["name"])
	})

	t.Run("lists every kind it offers", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		c := everyday(t, d)

		for _, kind := range kinds("list_workspace_items") {
			run(t, c, "dimmi_list_workspace_items", map[string]any{"kind": kind})
		}
	})

	t.Run("says what an id or a kind it does not know should be", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		c := everyday(t, d)

		for tool, want := range map[string]struct {
			args map[string]any
			text string
		}{
			"dimmi_get_record":           {map[string]any{"id": "refund-policy"}, "art_"},
			"dimmi_list_workspace_items": {map[string]any{"kind": "invoices"}, "help_centers"},
			"dimmi_publish_content":      {map[string]any{}, "Send one of article, entry, procedure, agent, workflow"},
		} {
			res, err := c.CallTool(t.Context(), tool, want.args)
			require.NoError(t, err)
			assert.True(t, res.IsError, tool)
			assert.Contains(t, res.Text, want.text, tool)
		}
	})
}

func TestEverydayConnection(t *testing.T) {
	t.Parallel()

	t.Run("still asks before it reaches a customer", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		id := conversation(t, d, "Where is my invoice?")

		res, err := everyday(t, d).CallTool(t.Context(), "dimmi_reply_to_conversation",
			map[string]any{"conversation": id, "body": "It is attached."})
		require.NoError(t, err)

		assert.Contains(t, res.Text, "Not done yet")
		assert.Zero(t, replies(t, d, id))
	})

	t.Run("points an app without a token to the scopes it needs", func(t *testing.T) {
		t.Parallel()
		tc := tests.New(t)
		url := tc.App.Application.Config.App.URL

		for path, scopes := range map[string][]string{
			"/mcp":        append(mcpserver.Everyday().Scopes, appauth.OfflineAccess),
			"/mcp/openai": append(mcpserver.OpenAI().Scopes, appauth.OfflineAccess),
			"/mcp/all":    appauth.OAuthScopes(),
		} {
			tc.Client().PostJSON(path, testkit.JSON{}).AssertUnauthorized().AssertHeader("WWW-Authenticate",
				`Bearer resource_metadata="`+url+`/.well-known/oauth-protected-resource`+path+`"`)

			var meta struct {
				Resource string   `json:"resource"`
				Scopes   []string `json:"scopes_supported"`
			}
			tc.Client().GetJSON("/.well-known/oauth-protected-resource" + path).AssertOK().Decode(&meta)

			assert.Equal(t, url+path, meta.Resource)
			assert.ElementsMatch(t, scopes, meta.Scopes)
		}
	})
}

/*
opened is how many tools a token with only the scope sees.
*/
func opened(t *testing.T, d tests.Desk, scope string) int {
	t.Helper()
	_, token := d.TC.MintToken(d.TC.Workspace.Owner, scope)

	return len(names(t, agentAt(t, d, "/mcp", token)))
}

func TestCards(t *testing.T) {
	t.Parallel()

	t.Run("sends the page for the tools that show a card", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)

		listed := rpc(t, d, "tools/list", testkit.JSON{})
		cards := 0
		for _, tool := range list(t, listed["tools"]) {
			meta, _ := tool["_meta"].(map[string]any)
			if meta == nil {
				continue
			}

			cards++
			assert.Equal(t, map[string]any{"resourceUri": "ui://dimmi/card/v1.html"}, meta["ui"])
		}

		assert.Len(t, mcpserver.Everyday().Cards, cards)

		read := rpc(t, d, "resources/read", testkit.JSON{"uri": "ui://dimmi/card/v1.html"})
		page := list(t, read["contents"])[0]
		assert.Equal(t, "text/html;profile=mcp-app", page["mimeType"])
		assert.Contains(t, page["text"], d.TC.App.Application.Config.App.URL)
		assert.NotContains(t, page["text"], "__DIMMI_")
		assert.NotRegexp(t, `(src|href)="https?:`, page["text"])
		assert.Contains(t, page["_meta"], "ui")
		assert.Contains(t, page["text"], mcpserver.CardFontPath)
	})

	t.Run("lets the sandbox a card runs in load dimmi's typeface", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)

		res := d.TC.Client().GetJSON(mcpserver.CardFontPath).AssertOK().
			AssertHeader("Content-Type", "font/woff2").AssertHeader("Access-Control-Allow-Origin", "*")

		assert.Equal(t, mcpserver.CardFont, res.Body)
	})
}

/*
rpc makes one raw protocol call to /mcp as the owner and returns its result.
*/
func rpc(t *testing.T, d tests.Desk, method string, params testkit.JSON) map[string]any {
	t.Helper()
	_, token := d.TC.MintToken(d.TC.Workspace.Owner, "*")

	var out struct {
		Result map[string]any `json:"result"`
	}
	d.TC.Client().WithHeader("Authorization", "Bearer "+token).
		WithHeader("Accept", "application/json, text/event-stream").
		PostJSON("/mcp", testkit.JSON{"jsonrpc": "2.0", "id": 1, "method": method, "params": params}).
		AssertOK().Decode(&out)

	return out.Result
}

func TestOpenAIChallenge(t *testing.T) {
	t.Parallel()

	t.Run("answers 404 until a token is set", func(t *testing.T) {
		t.Parallel()
		tests.New(t).Client().GetJSON("/.well-known/openai-apps-challenge").AssertNotFound()
	})

	t.Run("sends the token alone", func(t *testing.T) {
		t.Parallel()
		tc := tests.New(t, tests.WithEnv("DIMMI_PLUGINS__OPENAI_CHALLENGE=token-123"))

		res := tc.Client().GetJSON("/.well-known/openai-apps-challenge").AssertOK()

		assert.Equal(t, "token-123", string(res.Body))
	})
}
