package mcp_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/testkit"

	"github.com/dimmihq/dimmi/tests"
)

/*
TestArticleMedia holds the server to what an assistant must know before a
help article gets screenshots or a video: what is set up, what Operator
can do, and that no account of the customer's product is shown.
*/
func TestArticleMedia(t *testing.T) {
	t.Parallel()

	t.Run("lists the connected products without their test account", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		c := everyday(t, d)
		d.Owner.PostJSON("/api/v1/product-connections", testkit.JSON{
			"name": "Plotline", "address": "https://app.plotline.test", "username": "docs@plotline.test",
			"password": "a-secret-word", "instructions": "Pick the Acme workspace.",
		}).AssertCreated()

		res, err := c.CallTool(t.Context(), "dimmi_list_workspace_items", map[string]any{"kind": "products"})

		require.NoError(t, err)
		require.False(t, res.IsError, res.Text)
		assert.Contains(t, res.Text, "Plotline")
		assert.Contains(t, res.Text, "browser_available: false")

		for _, secret := range []string{"docs@plotline.test", "a-secret-word", "Acme"} {
			assert.NotContains(t, res.Text, secret)
			assert.NotContains(t, string(res.Structured), secret)
		}
	})

	t.Run("says how videos look, who can present them and whether the server makes any", func(t *testing.T) {
		t.Parallel()
		c := everyday(t, tests.NewDesk(t))

		res, err := c.CallTool(t.Context(), "dimmi_list_workspace_items", map[string]any{"kind": "video_settings"})

		require.NoError(t, err)
		require.False(t, res.IsError, res.Text)

		for _, said := range []string{
			"videos_available: false", "presenters_available: false", "Daniel", "side panel",
		} {
			assert.Contains(t, res.Text, said)
		}
	})

	t.Run("explains screenshots, videos and presenters when asked", func(t *testing.T) {
		t.Parallel()
		c := everyday(t, tests.NewDesk(t))

		whole, err := c.CallTool(t.Context(), "dimmi_guide", map[string]any{})
		require.NoError(t, err)
		chapter, err := c.CallTool(t.Context(), "dimmi_guide", map[string]any{"topic": "screenshots_and_videos"})
		require.NoError(t, err)

		assert.Contains(t, whole.Text, "screenshots_and_videos")

		for _, said := range []string{
			"dimmi_ask_operator", "dimmi_list_workspace_items (kind products)",
			"dimmi_list_workspace_items (kind video_settings)", "Settings, Screenshots", "With a side panel",
			"8 cents", "made by AI", "cannot be made from here",
		} {
			assert.Contains(t, chapter.Text, said)
		}
	})

	t.Run("sends an agent to Operator for the skills only Operator can carry out", func(t *testing.T) {
		t.Parallel()
		c := everyday(t, tests.NewDesk(t))

		for skill, said := range map[string]string{
			"write_article_with_screenshots": "Ask for the article with dimmi_ask_operator",
			"write_article_with_video":       "Videos are made only for people who ask Operator in dimmi itself",
		} {
			res, err := c.CallTool(t.Context(), "dimmi_get_skill_by_name", map[string]any{"skill": skill})

			require.NoError(t, err)
			assert.Contains(t, res.Text, said)
		}
	})
}
