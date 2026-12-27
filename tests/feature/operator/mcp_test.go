package operator_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/httpclient"
	"github.com/dimmihq/dimmi/framework/mcp"

	"github.com/dimmihq/dimmi/app/mcpserver"
)

func TestAskOverMCP(t *testing.T) {
	t.Parallel()

	t.Run("opens a thread for a question without one, and goes on with it", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		k.llm.Script(reply("Two are waiting."), reply("Ana, since noon."))
		_, token := k.d.TC.MintToken(k.d.TC.Workspace.Owner, mcpserver.Everyday().Scopes...)
		hc, err := httpclient.New(httpclient.Config{AllowPrivateNetworks: true})
		require.NoError(t, err)

		c, err := mcp.Connect(t.Context(), k.d.TC.URL()+"/mcp", mcp.ClientOptions{
			Name: "test-agent", Version: "1.0.0", HTTP: hc,
			Headers: fhttp.Header{"Authorization": {"Bearer " + token}},
		})
		require.NoError(t, err)
		t.Cleanup(func() { _ = c.Close() })

		first, err := c.CallTool(t.Context(), "dimmi_ask_operator", map[string]any{"body": "Who is waiting?"})
		require.NoError(t, err)
		require.False(t, first.IsError, first.Text)
		assert.Contains(t, first.Text, "Two are waiting.")

		threads, err := c.CallTool(t.Context(), "dimmi_list_workspace_items",
			map[string]any{"kind": "operator_threads"})
		require.NoError(t, err)

		var page struct {
			Data []struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(threads.Structured, &page))
		require.Len(t, page.Data, 1)

		next, err := c.CallTool(t.Context(), "dimmi_ask_operator",
			map[string]any{"thread": page.Data[0].ID, "body": "Who is first?"})
		require.NoError(t, err)
		assert.Contains(t, next.Text, "Ana, since noon.")
	})
}
