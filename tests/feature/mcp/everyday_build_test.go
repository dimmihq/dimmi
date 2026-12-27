package mcp_test

import (
	"encoding/json"
	"maps"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/testkit"

	"github.com/dimmihq/dimmi/app/ai/operator"
	"github.com/dimmihq/dimmi/tests"
)

/*
definition reads an example the guide teaches.
*/
func definition(t *testing.T, example string) map[string]any {
	t.Helper()

	var out map[string]any
	require.NoError(t, json.Unmarshal([]byte(example), &out))

	return out
}

func TestEverydayAutomations(t *testing.T) {
	t.Parallel()

	t.Run("builds the workflow its guide shows, puts it live and pauses it", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		c := everyday(t, d)

		guide := run(t, c, "dimmi_guide", map[string]any{"topic": "workflows"})
		assert.Contains(t, guide["guide"], operator.WorkflowExample)
		assert.Contains(t, guide["guide"], "- conversation.first_message:")
		assert.NotContains(t, guide["guide"], "propose_workflow_edit")

		made := record(t, run(t, c, "dimmi_save_workflow", map[string]any{
			"name": "Urgent first", "spec": definition(t, operator.WorkflowExample),
		}))
		id := made["id"]
		assert.Equal(t, "draft", made["status"])

		saved := record(t, run(t, c, "dimmi_save_workflow", map[string]any{
			"workflow": id, "description": "Marks urgent ones.", "spec": made["spec"],
			"lock_version": made["lock_version"],
		}))
		assert.Equal(t, "Marks urgent ones.", saved["description"])

		approve(t, c, "dimmi_publish_content", map[string]any{"workflow": id})
		assert.Equal(t, "live", record(t, run(t, c, "dimmi_get_record", map[string]any{"id": id}))["status"])

		approve(t, c, "dimmi_unpublish_content", map[string]any{"workflow": id})
		assert.Equal(t, "paused", record(t, run(t, c, "dimmi_get_record", map[string]any{"id": id}))["status"])
	})

	t.Run("does not put a workflow live through a save", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)

		for _, name := range []string{"status", "publish", "test_on_test_conversations"} {
			res, err := everyday(t, d).CallTool(t.Context(), "dimmi_save_workflow",
				map[string]any{"workflow": "wf_00000000000000000000000000", name: "live"})
			require.NoError(t, err)
			assert.True(t, res.IsError)
			assert.Contains(t, res.Text, `"`+name+`" is not an argument of this tool`)
		}
	})

	t.Run("builds the series its guide shows", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		c := everyday(t, d)

		guide := run(t, c, "dimmi_guide", map[string]any{"topic": "series"})
		assert.Contains(t, guide["guide"], operator.SeriesExample)

		made := record(t, run(t, c, "dimmi_save_series", map[string]any{
			"name": "Welcome", "subject": "contact", "spec": definition(t, operator.SeriesExample),
		}))
		saved := record(t, run(t, c, "dimmi_save_series", map[string]any{
			"series": made["id"], "name": "Welcome aboard", "lock_version": made["lock_version"],
		}))

		assert.Equal(t, "Welcome aboard", saved["name"])
		assert.Equal(t, made["spec"], saved["spec"])
		approval := run(t, c, "dimmi_publish_content", map[string]any{"series": made["id"]})
		assert.Equal(t, "approval_required", approval["status"])
	})

	t.Run("writes a broadcast, counts who gets it and asks before it goes out", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		c := everyday(t, d)

		made := record(t, run(t, c, "dimmi_save_broadcast", map[string]any{"name": "Maintenance", "channel": "chat"}))
		id := made["id"]
		saved := record(t, run(t, c, "dimmi_save_broadcast", map[string]any{
			"broadcast": id, "body": "We are down on Sunday.", "rules": map[string]any{"visitors": "everyone"},
		}))
		assert.Equal(t, "draft", saved["status"])

		run(t, c, "dimmi_estimate_broadcast", map[string]any{"broadcast": id})
		held := run(t, c, "dimmi_send_broadcast", map[string]any{"broadcast": id, "action": "send"})
		assert.Equal(t, "approval_required", held["status"])
		assert.Equal(t, "draft", record(t, run(t, c, "dimmi_get_record", map[string]any{"id": id}))["status"])
	})

	t.Run("sets up an AI agent and its test", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		c := everyday(t, d)

		made := record(t, run(t, c, "dimmi_save_ai_agent", map[string]any{"name": "Billing helper"}))
		view, _ := made["agent"].(map[string]any)
		agent := view["id"]
		run(t, c, "dimmi_save_ai_agent", map[string]any{"agent": agent, "guidance": "Be brief."})
		held := run(t, c, "dimmi_publish_content", map[string]any{"agent": agent})
		assert.Equal(t, "approval_required", held["status"])

		body := map[string]any{"agent": agent, "name": "Refund", "messages": []any{
			map[string]any{"text": "Can I get a refund?"},
		}}
		test := record(t, run(t, c, "dimmi_save_test", body))["id"]
		body["simulation"], body["name"] = test, "Refund asked"
		assert.Equal(t, "Refund asked", record(t, run(t, c, "dimmi_save_test", body))["name"])

		listed := run(t, c, "dimmi_list_workspace_items", map[string]any{"kind": "ai_agent_tests", "agent": agent})
		assert.Len(t, list(t, listed["data"]), 1)

		procedure := record(t, run(t, c, "dimmi_save_procedure", map[string]any{"name": "Refunds"}))["id"]
		run(t, c, "dimmi_save_test", map[string]any{
			"procedure": procedure, "name": "Refund", "messages": body["messages"],
		})
		tests := run(t, c, "dimmi_list_workspace_items", map[string]any{
			"kind": "procedure_tests", "procedure": procedure,
		})
		assert.Len(t, list(t, tests["data"]), 1)
	})
}

func TestEverydayItems(t *testing.T) {
	t.Parallel()

	t.Run("adds, changes and reads every kind of workspace item", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		c := everyday(t, d)

		for kind, item := range map[string]struct {
			id   string
			args map[string]any
		}{
			"company":  {"company", map[string]any{"domain": "acme.com"}},
			"audience": {"audience", map[string]any{"rules": map[string]any{"visitors": "identified"}}},
			"saved_view": {"view", map[string]any{"scope": "personal", "definition": map[string]any{
				"op": "and", "groups": []any{map[string]any{"op": "or", "conditions": []any{
					map[string]any{"field": "priority", "op": "in", "value": []any{"urgent"}},
				}}},
			}}},
		} {
			args := map[string]any{"kind": kind, "name": "First"}
			maps.Copy(args, item.args)

			id := record(t, run(t, c, "dimmi_save_workspace_item", args))["id"]
			run(t, c, "dimmi_save_workspace_item", map[string]any{"kind": kind, item.id: id, "name": "Second"})
			read := record(t, run(t, c, "dimmi_get_record", map[string]any{"id": id}))
			assert.Equal(t, "Second", read["name"], kind)
		}

		run(t, c, "dimmi_save_workspace_item", map[string]any{"kind": "tag", "name": "Refund"})
	})

	t.Run("posts a feature request and changes it", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		c := everyday(t, d)
		centers := run(t, c, "dimmi_list_workspace_items", map[string]any{"kind": "help_centers"})
		center := list(t, centers["data"])[0]["id"]

		label := map[string]any{"kind": "changelog_label", "help_center": center, "name": "Improved"}
		run(t, c, "dimmi_save_workspace_item", label)

		post := record(t, approve(t, c, "dimmi_save_feature_request", map[string]any{
			"help_center": center, "title": "Dark mode",
		}))
		changed := record(t, approve(t, c, "dimmi_save_feature_request", map[string]any{
			"post": post["id"], "title": "A dark theme",
		}))
		assert.Equal(t, "A dark theme", changed["title"])
	})

	t.Run("translates an article, publishes the translation and takes it down", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		c := everyday(t, d)
		center, _ := list(t, run(t, c, "dimmi_list_workspace_items",
			map[string]any{"kind": "help_centers"})["data"])[0]["id"].(string)
		d.Owner.PatchJSON("/api/v1/help-centers/"+center, testkit.JSON{"locales": []string{"en", "fr"}}).AssertOK()

		article := record(t, run(t, c, "dimmi_save_article", map[string]any{
			"help_center": center, "title": "Refunds", "body_markdown": "Ask within 30 days.",
		}))["id"]
		approve(t, c, "dimmi_publish_content", map[string]any{"article": article})

		french := map[string]any{"article": article, "locale": "fr"}
		run(t, c, "dimmi_save_article", map[string]any{
			"article": article, "locale": "fr", "title": "Remboursements", "body_markdown": "Sous 30 jours.",
		})
		approve(t, c, "dimmi_publish_content", french)
		read := record(t, run(t, c, "dimmi_get_record", map[string]any{"id": article, "locale": "fr"}))
		assert.Equal(t, "Remboursements", read["title"])
		assert.Equal(t, "published", read["status"])

		approve(t, c, "dimmi_unpublish_content", french)
		assert.Equal(t, "Refunds", record(t, run(t, c, "dimmi_get_record", map[string]any{"id": article}))["title"])
	})
}
