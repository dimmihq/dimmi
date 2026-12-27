package mcp_test

import (
	"regexp"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/httpclient"
	"github.com/dimmihq/dimmi/framework/mcp"
	"github.com/dimmihq/dimmi/framework/testkit"

	"github.com/dimmihq/dimmi/app/mcpserver"
	"github.com/dimmihq/dimmi/tests"
)

/*
supportAgent connects an MCP client to /mcp/support with the token.
*/
func supportAgent(t *testing.T, d tests.Desk, token string) *mcp.Client {
	t.Helper()
	hc, err := httpclient.New(httpclient.Config{AllowPrivateNetworks: true})
	require.NoError(t, err)

	client, err := mcp.Connect(t.Context(), d.TC.URL()+"/mcp/support", mcp.ClientOptions{
		Name: "test-agent", Version: "1.0.0", HTTP: hc,
		Headers: fhttp.Header{"Authorization": {"Bearer " + token}},
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = client.Close() })

	return client
}

func TestSupportServer(t *testing.T) {
	t.Parallel()

	t.Run("offers exactly its tools to a token with its scopes", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		support := mcpserver.Support()
		_, token := d.TC.MintToken(d.TC.Workspace.Owner, support.Scopes...)

		tools := names(t, supportAgent(t, d, token))

		assert.ElementsMatch(t, append(slices.Clone(support.Tools), "dimmi_guide"), tools)
	})

	t.Run("needs every scope it asks for", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		support := mcpserver.Support()

		for _, scope := range support.Scopes {
			rest := slices.DeleteFunc(slices.Clone(support.Scopes), func(s string) bool { return s == scope })
			_, token := d.TC.MintToken(d.TC.Workspace.Owner, rest...)

			assert.Less(t, len(names(t, supportAgent(t, d, token))), len(support.Tools)+1, scope+" opens no tool")
		}
	})

	t.Run("names only tools it offers and explains every argument", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		_, token := d.TC.MintToken(d.TC.Workspace.Owner, "*")
		c := supportAgent(t, d, token)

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
	})

	t.Run("still asks before it reaches a customer", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		id := conversation(t, d, "Where is my invoice?")
		_, token := d.TC.MintToken(d.TC.Workspace.Owner, mcpserver.Support().Scopes...)

		res, err := supportAgent(t, d, token).CallTool(t.Context(), "dimmi_reply_to_conversation",
			map[string]any{"conversation": id, "body": "It is attached."})
		require.NoError(t, err)

		assert.Contains(t, res.Text, "Not done yet")
		assert.Zero(t, replies(t, d, id))
	})

	t.Run("points an app without a token to the scopes it needs", func(t *testing.T) {
		t.Parallel()
		tc := tests.New(t)
		url := tc.App.Application.Config.App.URL

		tc.Client().PostJSON("/mcp/support", testkit.JSON{}).AssertUnauthorized().AssertHeader("WWW-Authenticate",
			`Bearer resource_metadata="`+url+`/.well-known/oauth-protected-resource/mcp/support"`)

		var meta struct {
			Resource string   `json:"resource"`
			Scopes   []string `json:"scopes_supported"`
		}
		tc.Client().GetJSON("/.well-known/oauth-protected-resource/mcp/support").AssertOK().Decode(&meta)

		assert.Equal(t, url+"/mcp/support", meta.Resource)
		assert.ElementsMatch(t, append(mcpserver.Support().Scopes, "offline_access"), meta.Scopes)
	})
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
