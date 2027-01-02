package mcp_test

import (
	"encoding/json"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/tests"
)

/*
readable is what an assistant takes as an argument's name. Claude leaves
out every tool that has one it does not.
*/
var readable = regexp.MustCompile(`^[a-zA-Z0-9_.-]{1,64}$`)

/*
unreadable lists the names in a schema, and in the schemas inside it,
that an assistant does not take.
*/
func unreadable(value any) []string {
	var out []string

	switch v := value.(type) {
	case []any:
		for _, item := range v {
			out = append(out, unreadable(item)...)
		}
	case map[string]any:
		fields, _ := v["properties"].(map[string]any)
		for name := range fields {
			if !readable.MatchString(name) {
				out = append(out, name)
			}
		}

		for _, inner := range v {
			out = append(out, unreadable(inner)...)
		}
	}

	return out
}

func TestSchemasLoadInAssistants(t *testing.T) {
	t.Parallel()
	d := tests.NewDesk(t)
	_, token := d.TC.MintToken(d.TC.Workspace.Owner, "*")

	for _, path := range []string{"/mcp", "/mcp/openai", "/mcp/all"} {
		client := agentAt(t, d, path, token)
		cursor, seen := "", 0

		for {
			tools, next, err := client.ListTools(t.Context(), cursor)
			require.NoError(t, err)

			for _, tool := range tools {
				seen++

				var schema map[string]any
				require.NoError(t, json.Unmarshal(tool.InputSchema, &schema))

				assert.Regexp(t, readable, tool.Name)
				assert.Empty(t, unreadable(schema), tool.Name)
				assert.Equal(t, "object", schema["type"], tool.Name)
				assert.NotContains(t, tool.Description+string(tool.InputSchema), "filter[status]", tool.Name)

				for _, union := range []string{"oneOf", "anyOf", "allOf"} {
					assert.NotContains(t, schema, union, tool.Name)
				}
			}

			if cursor = next; cursor == "" {
				break
			}
		}

		assert.Greater(t, seen, 60, path)
	}
}
