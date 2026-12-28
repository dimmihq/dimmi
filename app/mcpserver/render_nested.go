/*
|--------------------------------------------------------------------------
| Records Inside Records
|--------------------------------------------------------------------------
|
| How a list inside a record reads: one line for each entry with its
| name and its numbers, and the lists inside it one step further in. A
| client that hands its model only the text still sees every number of a
| report and every change a suggestion makes.
|
*/

package mcpserver

import (
	"fmt"
	"slices"
	"strings"
)

/*
quietFields are left out of a nested record's line: what the interface
uses to link and draw, and a chart's points, which only add up to the
numbers beside them.
*/
func quietFields() []string {
	return []string{"object", "drill", "filter", "series", "axis", "position", "avatar_url", "body"}
}

/*
why writes the reason a suggestion gives and the changes it makes.
*/
func why(record map[string]any) string {
	var text strings.Builder

	if reason, ok := record["reason"].(string); ok && reason != "" {
		text.WriteString("\n  Why: " + clipLong(reason, maxValue))
	}

	for _, change := range slices.Concat(asList(record["changes"]), asList(record["operations"])) {
		said, ok := change.(string)
		if !ok {
			said = label(asMap(change))
		}

		if said != "" {
			text.WriteString("\n  - " + clip(said))
		}
	}

	return text.String()
}

/*
writeItems writes a list field: short values on one line, records one
line each. A thread's messages come oldest first, so its latest are the
ones shown.
*/
func writeItems(b *strings.Builder, f field, items []any, from source) {
	if len(items) == 0 {
		return
	}

	indent := strings.Repeat("  ", f.depth)
	if _, records := items[0].(map[string]any); !records {
		values := make([]string, 0, len(items))
		for _, item := range items {
			values = append(values, fmt.Sprint(item))
		}

		fmt.Fprintf(b, "%s%s: %s\n", indent, f.key, clip(strings.Join(values, ", ")))

		return
	}

	fmt.Fprintf(b, "%s%s (%d):\n", indent, f.key, len(items))

	if older := len(items) - maxNested; f.key == "messages" && older > 0 {
		fmt.Fprintf(b, "%s  [%d earlier]\n", indent, older)
		items = items[older:]
	}

	for i, item := range items {
		if i == maxNested {
			fmt.Fprintf(b, "%s  [%d more]\n", indent, len(items)-maxNested)

			break
		}

		writeItem(b, f, item, from)
	}
}

/*
writeItem writes one record of a list field, with the lists inside it
and what it says below its line.
*/
func writeItem(b *strings.Builder, f field, item any, from source) {
	indent, record := strings.Repeat("  ", f.depth), asMap(item)
	if from == fromOutside || sourceOf(record) == fromOutside {
		fmt.Fprintf(b, "%s  - %s\n", indent, untrustedLine(record))

		return
	}

	fmt.Fprintf(b, "%s  - %s\n", indent, nestedLine(record, item))
	writeInner(b, f.depth+2, record)

	if said, ok := record["body"].(string); ok && strings.TrimSpace(said) != "" {
		fmt.Fprintf(b, "%s    %s\n", indent, clipLong(said, maxValue))
	}
}

/*
nestedLine describes a record inside another: its name and facts, then
its other short values. One with neither, such as a day of a chart, is
only its values.
*/
func nestedLine(record map[string]any, item any) string {
	head, more := line(record, item), rest(record)
	if record != nil && head == clip(compact(record)) {
		return strings.TrimPrefix(more, " - ")
	}

	return head + more
}

/*
rest writes the short values of a nested record that its line leaves
out, such as a report number's value and the one before it.
*/
func rest(record map[string]any) string {
	var facts []string
	for _, key := range restKeys(record) {
		var value string

		switch v := record[key].(type) {
		case string:
			value = clip(v)
		case float64:
			value = fmt.Sprint(v)
		case bool:
			if v {
				value = "true"
			}
		case []any:
			value = shortList(v)
		}

		if value == "" {
			continue
		}

		if fieldSource(fromTeam, key) == fromOutside {
			value = envelope(value)
		}

		facts = append(facts, key+": "+value)
	}

	if len(facts) == 0 {
		return ""
	}

	return " - " + strings.Join(facts, ", ")
}

/*
restKeys are the fields of a record its line does not show.
*/
func restKeys(record map[string]any) []string {
	shown := append(append(quietFields(), factFields()...), "id")

	named := false
	for _, field := range labelFields() {
		if named || label(map[string]any{field: record[field]}) != "" {
			shown = append(shown, field)
			named = true
		}
	}

	var keys []string
	for key := range record {
		if !slices.Contains(shown, key) {
			keys = append(keys, key)
		}
	}

	slices.Sort(keys)

	return keys
}

/*
shortList writes a list of plain values on one line, an empty text for
one that holds records. An empty place keeps its position, because a
table's values are read by their column.
*/
func shortList(items []any) string {
	values := make([]string, 0, len(items))
	for _, item := range items {
		switch item.(type) {
		case map[string]any, []any:
			return ""
		case nil:
			values = append(values, "none")
		default:
			values = append(values, fmt.Sprint(item))
		}
	}

	return clip(strings.Join(values, ", "))
}

/*
writeInner writes the lists of records inside a nested record, such as
the rows of a report's table.
*/
func writeInner(b *strings.Builder, depth int, record map[string]any) {
	if depth > maxDepth {
		return
	}

	for _, key := range restKeys(record) {
		items := asList(record[key])
		if len(items) == 0 {
			continue
		}

		if _, records := items[0].(map[string]any); records {
			writeItems(b, field{key: key, depth: depth}, items, sourceOf(record))
		}
	}
}

/*
untrustedLine describes a record whose text came from outside the team,
its text wrapped.
*/
func untrustedLine(record map[string]any) string {
	head := line(record, record)
	for _, field := range untrustedFields() {
		if text, ok := record[field].(string); ok && text != "" {
			return head + " " + envelope(clipLong(text, maxValue))
		}
	}

	return head
}
