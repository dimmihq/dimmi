package operator_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/httpclient"
	"github.com/dimmihq/dimmi/framework/mcp"
	"github.com/dimmihq/dimmi/framework/testkit"

	"github.com/dimmihq/dimmi/app/drivers/llm/fake"
	"github.com/dimmihq/dimmi/app/mcpserver"
)

/*
assistant connects the owner's assistant to /mcp.
*/
func (k *desk) assistant() *mcp.Client {
	k.t.Helper()
	_, token := k.d.TC.MintToken(k.d.TC.Workspace.Owner, mcpserver.Everyday().Scopes...)
	hc, err := httpclient.New(httpclient.Config{AllowPrivateNetworks: true})
	require.NoError(k.t, err)

	c, err := mcp.Connect(k.t.Context(), k.d.TC.URL()+"/mcp", mcp.ClientOptions{
		Name: "test-agent", Version: "1.0.0", HTTP: hc,
		Headers: fhttp.Header{"Authorization": {"Bearer " + token}},
	})
	require.NoError(k.t, err)
	k.t.Cleanup(func() { _ = c.Close() })

	return c
}

func TestAskOverMCP(t *testing.T) {
	t.Parallel()

	t.Run("opens a thread for a question without one, and goes on with it", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		k.llm.Script(reply("Two are waiting."), reply("Ana, since noon."))
		c := k.assistant()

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

	t.Run("keeps working when the assistant stops waiting, and the answer is on the thread", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		slow := reply("Two are waiting.")
		slow.Delay = time.Second
		k.llm.Script(slow)
		c, thread := k.assistant(), k.thread("")

		ctx, cancel := context.WithTimeout(t.Context(), 500*time.Millisecond)
		defer cancel()
		_, err := c.CallTool(ctx, "dimmi_ask_operator", map[string]any{"thread": thread, "body": "Who is waiting?"})
		require.Error(t, err)

		require.EventuallyWithT(t, func(ct *assert.CollectT) {
			read, err := c.CallTool(t.Context(), "dimmi_get_record", map[string]any{"id": thread})
			require.NoError(ct, err)
			assert.Contains(ct, read.Text, "Two are waiting.")
		}, 10*time.Second, 200*time.Millisecond)
	})
}

/*
TestVideosOverMCP holds Operator to making videos only for who asks in
dimmi: the assistants' stores allow no connector that makes them.
*/
func TestVideosOverMCP(t *testing.T) {
	t.Parallel()

	refused := func(t *testing.T) (*desk, *camera, *string) {
		t.Helper()
		k, told := newDesk(t), ""
		k.withProduct(k.filmCrew(func(turn int, read string) fake.Step {
			if turn == 0 {
				return videoAsk()
			}
			told = read

			return reply("Ask me in dimmi for the video.")
		}, rehearsed, func(int, string) fake.Step { return scriptFor("The dialog opens.") }))
		cam, _ := k.withVideos()

		return k, cam, &told
	}

	t.Run("makes none for an assistant, and tells Operator where to send the person", func(t *testing.T) {
		t.Parallel()
		k, cam, told := refused(t)

		res, err := k.assistant().CallTool(t.Context(), "dimmi_ask_operator",
			map[string]any{"body": "Make a video of sharing a board"})

		require.NoError(t, err)
		require.False(t, res.IsError, res.Text)
		assert.Contains(t, *told, "videos are only made for who asks in dimmi itself")
		assert.Empty(t, cam.filmed)
		assert.Equal(t, 0, k.count("SELECT count(*) FROM article_videos"))
	})

	t.Run("makes none in a routine an assistant starts", func(t *testing.T) {
		t.Parallel()
		k, cam, told := refused(t)
		routine := k.routine(testkit.JSON{"name": "Board video", "prompt": "Make a video of sharing a board."})

		res, err := k.assistant().CallTool(t.Context(), "dimmi_run_operator_routine",
			map[string]any{"routine": routine})
		require.NoError(t, err)
		require.False(t, res.IsError, res.Text)
		k.d.TC.Drain()

		assert.Contains(t, *told, "videos are only made for who asks in dimmi itself")
		assert.Empty(t, cam.filmed)
	})
}
