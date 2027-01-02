/*
|--------------------------------------------------------------------------
| Choosing The Tools
|--------------------------------------------------------------------------
|
| Every operation of the API as a tool is more than an assistant can
| choose from well, and more than a plugin store can review. A selection
| is a small server over the same API: the tools people's work needs,
| run by the same handlers, permissions and approvals. Its texts never
| send an agent to a tool it does not offer.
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

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/mcp"
)

/*
ErrUnknownTool marks a selection naming a tool the API does not have.
*/
var ErrUnknownTool = errors.New("mcpserver: selection names an unknown tool")

/*
ErrMissingScope marks a selection offering a tool that the scopes it
asks for do not open.
*/
var ErrMissingScope = errors.New("mcpserver: selection does not ask for a scope its tools need")

/*
Selection is a server of its own over part of the API: the names of the
tools it takes as they are, the blends that stand for several, the
scopes that open all of them, and what agents are told about it besides
the rules every server gives. Jobs is its guide's chapter on common
jobs. Cards names the tools whose results show as a card. A nil
Selection is the whole API, one tool for each operation. With
AsStated, a tool does no more than it says: a suggestion to run an AI
action is not applied, and a read makes no defaults.
*/
type Selection struct {
	Tools  []string
	Blends []Blend
	Cards  []string
	Scopes []string
	About  string
	Jobs   string

	AsStated bool
}

/*
sentence finds the sentences of a text. A period inside a word, such as
the one in a file name, does not end one.
*/
var sentence = regexp.MustCompile(`(?:[^.]|\.\S)+(?:\.\s+|\.?$)`)

/*
list returns the tools the server offers, by name: the ones the
selection takes from the API's own, and its blends.
*/
func (s *Selection) list(tools map[string]built) ([]offered, error) {
	var out []offered

	if s == nil {
		for _, name := range slices.Sorted(maps.Keys(tools)) {
			out = append(out, tools[name])
		}

		return out, nil
	}

	for _, name := range s.Tools {
		b, ok := tools[name]
		if !ok {
			return nil, fmt.Errorf("%w: %s", ErrUnknownTool, name)
		}

		if err := s.covers(name, b.op.Abilities); err != nil {
			return nil, err
		}

		b.def.Destructive = b.def.Destructive || overwrites(b.op, riskOf(b.op, b.doc))
		b.def.View = s.view(name)
		out = append(out, b)
	}

	for _, blend := range s.Blends {
		b, err := s.blend(blend, tools)
		if err != nil {
			return nil, err
		}

		if err := s.covers(b.def.Name, slices.Concat(b.def.AnyAbilities...)); err != nil {
			return nil, err
		}

		b.def.View = s.view(b.def.Name)
		out = append(out, b)
	}

	return out, nil
}

/*
covers checks that the selection's scopes grant the abilities a tool
needs. Writing to something implies reading it.
*/
func (s *Selection) covers(tool string, abilities []string) error {
	for _, ability := range abilities {
		area, reads := strings.CutSuffix(ability, ":read")
		if !slices.Contains(s.Scopes, ability) && (!reads || !slices.Contains(s.Scopes, area+":write")) {
			return fmt.Errorf("%w: %s needs %s", ErrMissingScope, tool, ability)
		}
	}

	return nil
}

/*
overwrites reports whether an operation does more than add: it replaces
or removes what was there, or sends something that cannot be taken back.
Plugin stores ask for these to be marked.
*/
func overwrites(op mcp.Operation, risk Risk) bool {
	return risk >= RiskReach || (op.Method != fhttp.MethodGet && op.Method != fhttp.MethodPost)
}

/*
Names lists the names of the tools the selection offers.
*/
func (s *Selection) Names() []string {
	out := slices.Clone(s.Tools)
	for _, b := range s.Blends {
		out = append(out, toolPrefix+b.Name)
	}

	return out
}

/*
stand is the tool to name instead of one the server does not offer: the
blend it is part of, with the kind that picks it.
*/
func (s *Selection) stand(name string) string {
	for _, b := range s.Blends {
		for _, p := range b.Picks {
			if toolPrefix+p.Tool != name || slices.Contains(s.Tools, name) {
				continue
			}

			if p.Kind != "" {
				return toolPrefix + b.Name + " (" + b.By + " " + p.Kind + ")"
			}

			return toolPrefix + b.Name
		}
	}

	return name
}

/*
instructions are what agents are told when they connect.
*/
func (s *Selection) instructions() string {
	if s == nil {
		return instructions
	}

	return toolReference.ReplaceAllStringFunc(instructions, s.stand) + "\n\n" + s.About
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
	names := s.Names()

	for _, name := range toolReference.FindAllString(text, -1) {
		if name != toolPrefix+"guide" && !slices.Contains(names, name) {
			return false
		}
	}

	return true
}

/*
words names the server's own tools in a text written about the API's,
and leaves out the sentences that name a tool it lacks.
*/
func (s *Selection) words(text string) string {
	if s == nil {
		return text
	}

	text = toolReference.ReplaceAllStringFunc(text, s.stand)
	if s.offers(text) {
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

	var next []string
	for _, text := range doc.Next {
		if text = s.words(text); text != "" {
			next = append(next, text)
		}
	}

	doc.Next = slices.Compact(next)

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
