package mcp_test

import (
	"maps"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/mcp"

	"github.com/dimmihq/dimmi/app/mcpserver"
	"github.com/dimmihq/dimmi/tests"
)

/*
maxOpenAITools is how many tools ChatGPT is asked to choose from.
*/
const maxOpenAITools = 120

/*
chatGPT connects the owner's agent to /mcp/openai with the scopes it asks
for.
*/
func chatGPT(t *testing.T, d tests.Desk) *mcp.Client {
	t.Helper()
	_, token := d.TC.MintToken(d.TC.Workspace.Owner, mcpserver.OpenAI().Scopes...)

	return agentAt(t, d, "/mcp/openai", token)
}

func TestOpenAITools(t *testing.T) {
	t.Parallel()

	t.Run("offers no more tools than decided, each for one kind of thing", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)

		tools := names(t, chatGPT(t, d))

		assert.ElementsMatch(t, append(mcpserver.OpenAI().Names(), "dimmi_guide"), tools)
		assert.LessOrEqual(t, len(tools), maxOpenAITools)
		for _, b := range mcpserver.OpenAI().Blends {
			assert.NotEqual(t, "kind", b.By, b.Name)
		}
	})

	t.Run("names only tools it offers and explains every argument", func(t *testing.T) {
		t.Parallel()
		explained(t, chatGPT(t, tests.NewDesk(t)))
	})

	t.Run("names no kind of a tool it takes apart", func(t *testing.T) {
		t.Parallel()
		s := mcpserver.OpenAI()

		texts := []string{s.Jobs, s.About}
		for _, b := range s.Blends {
			texts = append(texts, b.Use, b.Later, b.Hint, strings.Join(b.Next, " "))
		}

		for _, text := range texts {
			assert.NotRegexp(t, `kind=|workspace_item|help_center_content`, text)
		}
	})

	t.Run("leaves the address of every other assistant as it is", func(t *testing.T) {
		t.Parallel()

		offered := mcpserver.Everyday().Names()

		assert.Contains(t, offered, "dimmi_list_workspace_items")
		assert.NotContains(t, offered, "dimmi_list_members")
	})
}

func TestOpenAIWork(t *testing.T) {
	t.Parallel()

	t.Run("runs every list of the workspace", func(t *testing.T) {
		t.Parallel()
		c := chatGPT(t, tests.NewDesk(t))

		for _, pick := range workspaceKinds() {
			run(t, c, "dimmi_"+pick.Tool, map[string]any{})
		}
	})

	t.Run("adds and changes each of the smaller things a team keeps", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		c := chatGPT(t, d)

		for tool, item := range smallThings() {
			args := map[string]any{"name": "First"}
			maps.Copy(args, item.args)

			id := record(t, run(t, c, tool, args))["id"]
			run(t, c, tool, map[string]any{item.id: id, "name": "Second"})
			read := record(t, run(t, c, "dimmi_get_record", map[string]any{"id": id}))
			assert.Equal(t, "Second", read["name"], tool)
		}

		contact := made(t, c, "dimmi_save_contact", map[string]any{"name": "Ana", "email": "ana@acme.com"})
		run(t, c, "dimmi_create_tag", map[string]any{"name": "Refund"})
		run(t, c, "dimmi_create_contact_note", map[string]any{"contact": contact, "body": "Prefers email."})
		notes := list(t, run(t, c, "dimmi_list_contact_notes", map[string]any{"contact": contact})["data"])
		assert.Contains(t, notes[0]["body"], "Prefers email.")
	})

	t.Run("adds a draft without touching the one there, and changes it with a tool of its own", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		c := chatGPT(t, d)
		draft := map[string]any{
			"mode": "reply", "conversation_id": written(d, "ana@example.com"), "body": "First",
			"client_updated_at": "2030-01-01T10:00:00Z",
		}

		run(t, c, "dimmi_create_draft", draft)
		draft["body"] = "Second"
		again, err := c.CallTool(t.Context(), "dimmi_create_draft", draft)
		require.NoError(t, err)
		there := list(t, run(t, c, "dimmi_list_drafts", map[string]any{})["data"])
		changed := record(t, run(t, c, "dimmi_update_draft", map[string]any{
			"draft": there[0]["id"], "body": "Second", "client_updated_at": "2030-01-01T10:01:00Z",
		}))

		assert.True(t, again.IsError)
		assert.Contains(t, again.Text, "dimmi_update_draft")
		assert.NotContains(t, again.Text, "upsert")
		assert.Equal(t, "First", there[0]["body"])
		assert.Equal(t, "Second", changed["body"])
	})
}

/*
workspaceKinds are the everyday lists that need no record's id.
*/
func workspaceKinds() []mcpserver.Pick {
	var out []mcpserver.Pick

	for _, b := range mcpserver.Everyday().Blends {
		for _, pick := range b.Picks {
			if b.Name == "list_workspace_items" && (len(pick.Keep) == 0 || pick.Keep[0] == "q") {
				out = append(out, pick)
			}
		}
	}

	return out
}

/*
smallThing is what a save tool takes: the argument that names one to
change, and what a new one needs.
*/
type smallThing struct {
	id   string
	args map[string]any
}

/*
smallThings are the save tools of a company, an audience and a view.
*/
func smallThings() map[string]smallThing {
	return map[string]smallThing{
		"dimmi_save_company":  {"company", map[string]any{"domain": "acme.com"}},
		"dimmi_save_audience": {"audience", map[string]any{"rules": map[string]any{"visitors": "identified"}}},
		"dimmi_save_conversation_view": {"view", map[string]any{"scope": "personal", "definition": map[string]any{
			"op": "and", "groups": []any{map[string]any{"op": "or", "conditions": []any{
				map[string]any{"field": "priority", "op": "in", "value": []any{"urgent"}},
			}}},
		}}},
	}
}
