package mcp_test

import (
	"maps"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/mcp"
	"github.com/dimmihq/dimmi/framework/testkit"

	"github.com/dimmihq/dimmi/tests"
)

/*
items lists one kind of thing the workspace has, which must not be empty.
*/
func items(t *testing.T, c *mcp.Client, kind string, args map[string]any) []map[string]any {
	t.Helper()
	call := map[string]any{"kind": kind}

	maps.Copy(call, args)

	return list(t, run(t, c, "dimmi_list_workspace_items", call)["data"])
}

/*
written starts a conversation a customer wrote, and returns its id.
*/
func written(d tests.Desk, email string) string {
	return d.Owner.PostJSON("/api/v1/conversations", testkit.JSON{
		"inbox_id": d.InboxID(), "author": "contact", "subject": "Refund", "body": "I want a refund.",
		"contact": testkit.JSON{"email": email, "name": "Ana Lima"},
	}).AssertCreated().String("data.id")
}

/*
made saves something with a tool and returns its id.
*/
func made(t *testing.T, c *mcp.Client, tool string, args map[string]any) any {
	t.Helper()

	return record(t, run(t, c, tool, args))["id"]
}

func TestEverydayRecords(t *testing.T) {
	t.Parallel()

	t.Run("keeps notes on customers and companies", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		c := everyday(t, d)

		contact := made(t, c, "dimmi_save_contact", map[string]any{"name": "Ana", "email": "ana@acme.com"})
		company := made(t, c, "dimmi_save_workspace_item",
			map[string]any{"kind": "company", "name": "Acme", "domain": "acme.com"})
		run(t, c, "dimmi_save_contact", map[string]any{"contact": contact, "company_id": company})

		run(t, c, "dimmi_save_workspace_item",
			map[string]any{"kind": "customer_note", "contact": contact, "body": "Prefers email."})
		run(t, c, "dimmi_save_workspace_item",
			map[string]any{"kind": "company_note", "company": company, "body": "Renews in May."})

		about, team := map[string]any{"contact": contact}, map[string]any{"company": company}
		assert.Contains(t, items(t, c, "customer_notes", about)[0]["body"], "Prefers email.")
		assert.Contains(t, items(t, c, "company_notes", team)[0]["body"], "Renews in May.")
		assert.Equal(t, contact, items(t, c, "company_people", team)[0]["id"])
	})

	t.Run("merges customers and conversations once the person agrees", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		c := everyday(t, d)
		first, second := written(d, "ana@acme.com"), written(d, "ana@acme.com")

		approve(t, c, "dimmi_merge_records", map[string]any{"conversation": first, "source_ids": []any{second}})
		res, err := c.CallTool(t.Context(), "dimmi_list_conversation_messages", map[string]any{"conversation": first})
		require.NoError(t, err)
		require.False(t, res.IsError, res.Text)

		stays := made(t, c, "dimmi_save_contact", map[string]any{"name": "Bea", "email": "bea@acme.com"})
		double := made(t, c, "dimmi_save_contact", map[string]any{"name": "Bea", "phone": "+15551230000"})
		approve(t, c, "dimmi_merge_records", map[string]any{"contact": stays, "source_id": double})
		merged := record(t, run(t, c, "dimmi_get_record", map[string]any{"id": stays}))
		assert.Equal(t, "+15551230000", merged["phone"])
	})

	t.Run("sets a conversation's attributes, or its status and tags", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		c := everyday(t, d)
		id := written(d, "ana@acme.com")
		key := d.Owner.PostJSON("/api/v1/conversation-attributes", testkit.JSON{
			"key": "order_number", "label": "Order number", "data_type": "text",
		}).AssertCreated().String("data.key")

		assert.Equal(t, key, items(t, c, "conversation_attributes", nil)[0]["key"])
		run(t, c, "dimmi_update_conversation", map[string]any{"conversation": id, "values": map[string]any{key: "A-1"}})
		set := d.Owner.GetJSON("/api/v1/conversations/" + id + "/attributes").AssertOK()
		assert.Contains(t, set.String("data"), "A-1")

		changed := record(t, run(t, c, "dimmi_update_conversation",
			map[string]any{"conversation": id, "status": "closed", "add_tags": []any{"refund"}}))
		assert.Equal(t, "closed", changed["status"])
	})

	t.Run("opens a ticket for a conversation, notes on it and links it", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		c := everyday(t, d)
		id := written(d, "ana@acme.com")
		kind := items(t, c, "ticket_types", nil)[0]["id"]

		ticket := made(t, c, "dimmi_save_ticket", map[string]any{
			"type_id": kind, "title": "Refund Ana", "conversation_id": id,
		})
		other := made(t, c, "dimmi_save_ticket", map[string]any{
			"type_id": kind, "title": "Refund Bea", "conversation_id": written(d, "bea@acme.com"),
		})
		opened := run(t, c, "dimmi_list_workspace_items",
			map[string]any{"kind": "conversation_tickets", "conversation": id})
		shown, _ := record(t, opened)["ticket"].(map[string]any)
		assert.Equal(t, ticket, shown["id"])

		run(t, c, "dimmi_save_ticket", map[string]any{"ticket": ticket, "body": "Waiting on the bank."})
		run(t, c, "dimmi_save_ticket", map[string]any{"ticket": ticket, "kind": "related", "ticket_id": other})
		items(t, c, "ticket_links", map[string]any{"ticket": ticket})
		items(t, c, "ticket_history", map[string]any{"ticket": ticket})
	})

	t.Run("comments, votes and records a request from a conversation", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		c := everyday(t, d)
		center := items(t, c, "help_centers", nil)[0]["id"]
		id := written(d, "ana@acme.com")
		contact := made(t, c, "dimmi_save_contact", map[string]any{"name": "Bea", "email": "bea@acme.com"})
		post := record(t, approve(t, c, "dimmi_save_feature_request",
			map[string]any{"help_center": center, "title": "Dark mode"}))["id"]

		approve(t, c, "dimmi_save_feature_request", map[string]any{"post": post, "body": "Coming soon."})
		approve(t, c, "dimmi_save_feature_request", map[string]any{"post": post, "contact_id": contact})
		approve(t, c, "dimmi_save_feature_request", map[string]any{"conversation": id, "post_id": post})

		assert.NotEmpty(t, items(t, c, "feature_request_comments", map[string]any{"post": post}))
		assert.Len(t, items(t, c, "feature_request_voters", map[string]any{"post": post}), 2)
		assert.NotEmpty(t, items(t, c, "feature_request_statuses", nil))
	})

	t.Run("reads how each kind of thing does", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		c := everyday(t, d)

		broadcast := made(t, c, "dimmi_save_broadcast", map[string]any{"name": "News", "channel": "chat"})
		workflow := made(t, c, "dimmi_save_workflow",
			map[string]any{"name": "Route", "trigger": "conversation.first_message"})
		procedure := made(t, c, "dimmi_save_procedure", map[string]any{"name": "Refunds"})
		series := made(t, c, "dimmi_save_series", map[string]any{"name": "Hi", "subject": "contact"})

		for name, id := range map[string]any{
			"broadcast": broadcast, "workflow": workflow, "procedure": procedure, "series": series,
			"help_center": items(t, c, "help_centers", nil)[0]["id"],
		} {
			run(t, c, "dimmi_get_results", map[string]any{name: id})
		}
	})
}
