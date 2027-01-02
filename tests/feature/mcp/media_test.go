package mcp_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/testkit"

	"github.com/dimmihq/dimmi/tests"
)

/*
TestArticleMedia holds the server to what an assistant must know before a
help article gets screenshots: what is set up, what Operator can do, and
that no account of the customer's product is shown. Nothing it reads may
help to prepare a video.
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

	t.Run("explains screenshots and says nothing about making a video but where", func(t *testing.T) {
		t.Parallel()
		c := everyday(t, tests.NewDesk(t))

		whole, err := c.CallTool(t.Context(), "dimmi_guide", map[string]any{})
		require.NoError(t, err)
		chapter, err := c.CallTool(t.Context(), "dimmi_guide", map[string]any{"topic": "screenshots"})
		require.NoError(t, err)

		assert.Contains(t, whole.Text, "screenshots (pictures of the product")

		for _, said := range []string{
			"dimmi_ask_operator", "dimmi_list_workspace_items (kind products)", "Settings, Screenshots",
			"https://trydimmi.com/docs/help-center/videos/",
		} {
			assert.Contains(t, chapter.Text, said)
		}

		for _, drafting := range []string{"presenter", "voice", "narrat", "launch", "paste"} {
			assert.NotContains(t, strings.ToLower(chapter.Text), drafting)
		}
	})

	t.Run("offers nothing that sets up or prepares a video", func(t *testing.T) {
		t.Parallel()
		c := everyday(t, tests.NewDesk(t))

		settings, err := c.CallTool(t.Context(), "dimmi_list_workspace_items", map[string]any{"kind": "video_settings"})
		require.NoError(t, err)
		skills, err := c.CallTool(t.Context(), "dimmi_list_skills", map[string]any{})
		require.NoError(t, err)
		skill, err := c.CallTool(t.Context(), "dimmi_get_skill_by_name",
			map[string]any{"skill": "write_article_with_video"})
		require.NoError(t, err)

		assert.True(t, settings.IsError)
		assert.NotContains(t, skills.Text, "write_article_with_video")
		assert.True(t, skill.IsError)
	})

	t.Run("keeps the video skill for those who call the API", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)

		d.Owner.GetJSON("/api/v1/operator/skills/write_article_with_video").AssertOK()
	})

	t.Run("sends an agent to Operator for the skill only Operator can carry out", func(t *testing.T) {
		t.Parallel()
		c := everyday(t, tests.NewDesk(t))

		res, err := c.CallTool(t.Context(), "dimmi_get_skill_by_name",
			map[string]any{"skill": "write_article_with_screenshots"})

		require.NoError(t, err)
		assert.Contains(t, res.Text, "Ask for the article with dimmi_ask_operator")
	})
}
