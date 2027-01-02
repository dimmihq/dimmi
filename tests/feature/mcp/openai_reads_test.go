package mcp_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/mcp"

	"github.com/dimmihq/dimmi/tests"
)

/*
stored is a checksum of every table's rows, besides when a token was last
used.
*/
func stored(t *testing.T, d tests.Desk) map[string]string {
	t.Helper()
	db := d.TC.Operator()

	rows, err := db.Query(t.Context(), "SELECT tablename FROM pg_tables WHERE schemaname = 'public'")
	require.NoError(t, err)
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var table string
		require.NoError(t, rows.Scan(&table))
		tables = append(tables, table)
	}
	require.NoError(t, rows.Err())

	out := map[string]string{}
	for _, table := range tables {
		if strings.HasSuffix(table, "access_tokens") {
			continue
		}

		var sum string
		require.NoError(t, db.QueryRow(t.Context(), fmt.Sprintf(
			`SELECT count(*) || ':' || coalesce(md5(string_agg(r::text, ',' ORDER BY r::text)), '') FROM %q r`, table,
		)).Scan(&sum))
		out[table] = sum
	}

	return out
}

/*
reads are the tools whose name says that they only read.
*/
func reads(t *testing.T, c *mcp.Client) []mcp.ToolInfo {
	t.Helper()
	tools, next, err := c.ListTools(t.Context(), "")
	require.NoError(t, err)
	require.Empty(t, next)

	var out []mcp.ToolInfo
	for _, tool := range tools {
		for _, verb := range []string{"list", "get", "search", "estimate", "who"} {
			if strings.HasPrefix(tool.Name, "dimmi_"+verb+"_") {
				out = append(out, tool)
			}
		}
	}

	require.Greater(t, len(out), 60)

	return out
}

/*
filled picks the arguments a tool takes from the ones known.
*/
func filled(t *testing.T, tool mcp.ToolInfo, known map[string]any) map[string]any {
	t.Helper()
	var schema struct {
		Properties map[string]any `json:"properties"`
		Required   []string       `json:"required"`
	}
	require.NoError(t, json.Unmarshal(tool.InputSchema, &schema))

	out := map[string]any{}
	for _, name := range schema.Required {
		if value, ok := known[name]; ok {
			out[name] = value
		}
	}

	if tool.Name == "dimmi_get_results" && known != nil {
		out["help_center"] = known["help_center"]
	}

	return out
}

/*
workspaceRecords makes one of most things, and returns their ids by the
argument that takes them.
*/
func workspaceRecords(t *testing.T, d tests.Desk, c *mcp.Client) map[string]any {
	t.Helper()
	center := list(t, run(t, c, "dimmi_list_help_centers", nil)["data"])[0]["id"]
	article := made(t, c, "dimmi_save_article", map[string]any{
		"help_center": center, "title": "Refunds", "body_markdown": "Ask us.",
	})

	contact := made(t, c, "dimmi_save_contact", map[string]any{"name": "Bo", "email": "bo@acme.com"})
	helper, _ := record(t, run(t, c, "dimmi_save_ai_agent", map[string]any{"name": "Helper"}))["agent"].(map[string]any)
	agent := helper["id"]
	// Saving a ticket needs a type, and only the dashboard has made them.
	kind := d.Owner.GetJSON("/api/v1/ticket-types").AssertOK().String("data.0.id")

	return map[string]any{
		"help_center": center, "article": article, "id": article,
		"conversation": written(d, "ana@acme.com"),
		"contact":      contact,
		"company":      made(t, c, "dimmi_save_company", map[string]any{"name": "Acme", "domain": "acme.com"}),
		"procedure":    made(t, c, "dimmi_save_procedure", map[string]any{"name": "Refunds"}),
		"agent":        agent,
		"simulation": made(t, c, "dimmi_save_test", map[string]any{
			"agent": agent, "name": "Refund", "messages": []any{map[string]any{"text": "I want a refund."}},
		}),
		"ticket": made(t, c, "dimmi_save_ticket", map[string]any{
			"type_id": kind, "title": "Refund", "contact_id": contact,
		}),
		"routine": record(t, approve(t, c, "dimmi_save_operator_routine", map[string]any{
			"name": "Morning", "prompt": "Say who waits.", "cadence": "daily",
			"run_at": "2030-01-01T09:00:00Z", "timezone": "UTC",
		}))["id"],
		"workflow": made(t, c, "dimmi_save_workflow", map[string]any{
			"name": "Welcome", "trigger": "conversation.first_message",
		}),
		"post": record(t, approve(t, c, "dimmi_save_feature_request", map[string]any{
			"help_center": center, "title": "Dark mode",
		}))["id"],
		"broadcast": made(t, c, "dimmi_save_broadcast", map[string]any{"name": "News", "channel": "email"}),
		"report":    "overview", "metric": "new_conversations", "q": "refund", "search_text": "refund",
		"skill": "audit_articles",
	}
}

func TestOpenAIReads(t *testing.T) {
	t.Parallel()

	check := func(t *testing.T, d tests.Desk, c *mcp.Client, known map[string]any) []string {
		t.Helper()
		var failed []string
		before := stored(t, d)

		for _, tool := range reads(t, c) {
			res, err := c.CallTool(t.Context(), tool.Name, filled(t, tool, known))
			require.NoError(t, err)

			if res.IsError {
				failed = append(failed, tool.Name+": "+res.Text)
			}

			after := stored(t, d)
			maps.DeleteFunc(after, func(table, sum string) bool { return before[table] == sum })
			assert.Empty(t, after, "%s only reads, yet it wrote", tool.Name)
			maps.Copy(before, after)
		}

		return failed
	}

	t.Run("writes nothing in a workspace nobody has opened yet", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)

		c := chatGPT(t, d)
		center := list(t, run(t, c, "dimmi_list_help_centers", nil)["data"])[0]["id"]

		check(t, d, c, map[string]any{"help_center": center})

		for _, page := range []string{
			"/schedules", "/ticket-types", "/feedback-statuses",
			fmt.Sprintf("/help-centers/%s/feedback-boards", center),
			fmt.Sprintf("/help-centers/%s/changelog-labels", center),
		} {
			assert.NotEmpty(t, d.Owner.GetJSON("/api/v1"+page).AssertOK().String("data.0.object"), page)
		}
	})

	t.Run("writes nothing in a workspace at work", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		c := chatGPT(t, d)

		failed := check(t, d, c, workspaceRecords(t, d, c))

		// The simulation known is an agent's, not a workflow's.
		require.Len(t, failed, 1)
		assert.Contains(t, failed[0], "workflow_simulation_not_found")
	})
}
