/*
|--------------------------------------------------------------------------
| A Server For One Kind Of Work
|--------------------------------------------------------------------------
|
| Every operation of the API as a tool is more than an assistant can
| choose from well, and more than a plugin store can review. A selection
| is a smaller server over the same API: the tools one kind of work
| needs, run by the same handlers, permissions and approvals. Its texts
| never send an agent to a tool it does not offer.
|
*/

package mcpserver

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/dimmihq/dimmi/framework/mcp"
)

/*
ErrUnknownTool marks a selection naming a tool the API does not have.
*/
var ErrUnknownTool = errors.New("mcpserver: selection names an unknown tool")

/*
Selection is part of the API as a server of its own: the names of its
tools, the scopes that open all of them, and what agents are told about
it besides the rules every server gives. Jobs is its guide's chapter on
common jobs. A nil Selection is the whole API.
*/
type Selection struct {
	Tools  []string
	Scopes []string
	About  string
	Jobs   string
}

/*
sentence finds the sentences of a text. A period inside a word, such as
the one in a file name, does not end one.
*/
var sentence = regexp.MustCompile(`(?:[^.]|\.\S)+(?:\.\s+|\.?$)`)

/*
keep returns the operations whose tools the selection names.
*/
func (s *Selection) keep(ops []mcp.Operation, docs map[string]Doc) ([]mcp.Operation, error) {
	if s == nil {
		return ops, nil
	}

	missing := map[string]bool{}
	for _, name := range s.Tools {
		missing[name] = true
	}

	var out []mcp.Operation

	for _, op := range ops {
		name := toolName(op, docs[op.ID])
		if missing[name] {
			out = append(out, op)
		}

		delete(missing, name)
	}

	if len(missing) > 0 {
		return nil, fmt.Errorf("%w: %s", ErrUnknownTool, strings.Join(slices.Sorted(maps.Keys(missing)), ", "))
	}

	return out, nil
}

/*
instructions are what agents are told when they connect.
*/
func (s *Selection) instructions() string {
	if s == nil {
		return instructions
	}

	return instructions + "\n\n" + s.About
}

/*
jobs is the guide's chapter on common jobs.
*/
func (s *Selection) jobs() string {
	if s == nil {
		return jobsGuide()
	}

	return s.Jobs
}

/*
offers reports whether every tool a text names is one of the server's.
*/
func (s *Selection) offers(text string) bool {
	for _, name := range toolReference.FindAllString(text, -1) {
		if name != toolPrefix+"guide" && !slices.Contains(s.Tools, name) {
			return false
		}
	}

	return true
}

/*
words leaves out the sentences that name a tool the server lacks.
*/
func (s *Selection) words(text string) string {
	if s == nil || s.offers(text) {
		return text
	}

	var kept strings.Builder

	for _, part := range sentence.FindAllString(text, -1) {
		if s.offers(part) {
			kept.WriteString(part)
		}
	}

	return strings.TrimSpace(kept.String())
}

/*
trimDoc returns the catalog entry in words that fit the server.
*/
func (s *Selection) trimDoc(doc Doc) Doc {
	if s == nil {
		return doc
	}

	doc.Use, doc.Returns, doc.Hint = s.words(doc.Use), s.words(doc.Returns), s.words(doc.Hint)
	doc.Next = slices.DeleteFunc(slices.Clone(doc.Next), func(next string) bool { return !s.offers(next) })

	return doc
}

/*
trim returns the tool with its arguments explained in words that fit
the server.
*/
func (s *Selection) trim(b built) built {
	if s != nil {
		b.schema = s.trimSchema(b.schema)
		b.offer = s
	}

	return b
}

/*
trimSchema copies a schema, trimming every description in it.
*/
func (s *Selection) trimSchema(schema map[string]any) map[string]any {
	out := maps.Clone(schema)
	if text, ok := out["description"].(string); ok {
		out["description"] = s.words(text)
	}

	if fields := asMap(out["properties"]); fields != nil {
		trimmed := make(map[string]any, len(fields))
		for name, field := range fields {
			trimmed[name] = field
			if inner := asMap(field); inner != nil {
				trimmed[name] = s.trimSchema(inner)
			}
		}

		out["properties"] = trimmed
	}

	if items := asMap(out["items"]); items != nil {
		out["items"] = s.trimSchema(items)
	}

	return out
}
