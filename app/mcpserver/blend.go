/*
|--------------------------------------------------------------------------
| One Tool For Several Operations
|--------------------------------------------------------------------------
|
| The API has an operation for every small step: one to create an
| article, one to change it, one for each kind of list. An assistant
| works better with one tool for the whole job. A blend is such a tool:
| it stands for a few operations of the same nature, and a call's own
| arguments decide which one runs, so nothing is hidden from the person
| reading the call. The operation still runs through the API, with its
| own checks, and a blend never mixes reading with changing.
|
*/

package mcpserver

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/mcp"
)

/*
ErrMixedBlend marks a blend that both reads and changes data.
*/
var ErrMixedBlend = errors.New("mcpserver: blend mixes reads and writes")

/*
Blend is one tool over several operations. Doc describes it. By names
the argument that picks the operation, and Params explains arguments in
words that fit every pick. Without By, the first pick whose own argument
was sent is the one. Later marks work that may take minutes, and tells an
assistant that stopped waiting where to read what came of it. Replaces
marks work that changes what was there though its operation only adds.
*/
type Blend struct {
	Doc
	By       string
	Later    string
	Picks    []Pick
	Replaces bool
}

/*
Pick is one operation of a blend, by the name its own tool has. Kind is
the value of the blend's By argument that picks it, Prefix the start of
one, and With and And the arguments that must have been sent for it; a
pick with none of them is the one left. As is the operation's argument
that By's value fills. Keep lists the arguments offered, all of them when
empty, and Fixed the ones always sent. First is run before it. Risk
replaces the operation's own when the arguments that make it risky are
not offered.
*/
type Pick struct {
	Tool   string
	Kind   string
	Prefix string
	With   string
	And    string
	As     string
	Keep   []string
	Fixed  map[string]any
	First  *First
	Risk   *Risk
}

/*
First is an operation run before a pick's own, with the arguments in
Keep. The id of the record it returns becomes the pick's Into argument.
*/
type First struct {
	Tool string
	Keep []string
	Into string
}

/*
blended is a blend as a tool.
*/
type blended struct {
	built
	by    string
	later string
	picks []picked
}

/*
picked is one pick of a blend, ready to be read and run.
*/
type picked struct {
	Pick
	built
	first *built
}

/*
blend makes the tool of a blend from the API's own tools, by name.
*/
func (s *Selection) blend(b Blend, tools map[string]built) (blended, error) {
	out := blended{by: b.By, later: b.Later}
	name := toolPrefix + b.Name

	for _, pick := range b.Picks {
		p, err := pickOf(pick, tools)
		if err != nil {
			return blended{}, fmt.Errorf("%s: %w", name, err)
		}

		p.def.Name = name
		out.picks = append(out.picks, p)
	}

	risk, reads := out.risk()
	if reads && risk != RiskRead {
		return blended{}, fmt.Errorf("%w: %s", ErrMixedBlend, name)
	}

	if b.Use == "" {
		b.Doc = b.over(out.picks[0].doc)
		out.picks[0].doc = b.Doc
	} else if s.AsStated && len(out.picks) == 1 {
		out.picks[0].doc.Title = b.Title
		if b.Hint != "" {
			out.picks[0].doc.Hint = b.Hint
		}
	}

	out.doc = b.Doc
	out.names = out.naming()
	out.schema = out.union(b.Params)
	out.def = mcp.ToolDef{
		Name: name, Title: b.Title, Description: describe(b.Doc, risk), AnyAbilities: out.abilities(),
		Confirm: risk.confirms(), ReadOnly: reads, Idempotent: reads, OpenWorld: risk == RiskReach,
		Destructive: b.Replaces ||
			slices.ContainsFunc(out.picks, func(p picked) bool { return overwrites(p.op, risk) }),
	}
	out.def.Arguments, out.def.Invalid = out.read, out.invalid

	return out, nil
}

/*
over is the operation's own entry under the blend's name, with the hint
the blend has in its place.
*/
func (b Blend) over(doc Doc) Doc {
	doc.Name = b.Name
	if b.Hint != "" {
		doc.Hint = b.Hint
	}

	return doc
}

/*
pickOf prepares a pick: its own tool with only the arguments it offers.
*/
func pickOf(pick Pick, tools map[string]built) (picked, error) {
	b, ok := tools[toolPrefix+pick.Tool]
	if !ok {
		return picked{}, fmt.Errorf("%w: %s", ErrUnknownTool, pick.Tool)
	}

	if pick.Risk != nil {
		b.doc.Risk = pick.Risk
	}

	p := picked{Pick: pick, built: b}
	hidden := slices.Collect(maps.Keys(pick.Fixed))

	if pick.First != nil {
		first, ok := tools[toolPrefix+pick.First.Tool]
		if !ok {
			return picked{}, fmt.Errorf("%w: %s", ErrUnknownTool, pick.First.Tool)
		}

		p.first = &first
		hidden = append(hidden, pick.First.Into)
	}

	return p.narrow(func(name string) bool {
		return name != confirmArgument && !slices.Contains(hidden, name) &&
			(len(pick.Keep) == 0 || slices.Contains(append([]string{pick.As, pick.With, pick.And}, pick.Keep...), name))
	}), nil
}

/*
narrow keeps only some of a pick's arguments, and adds the ones the
operation run first takes.
*/
func (p picked) narrow(keep func(name string) bool) picked {
	properties := maps.Clone(asMap(p.schema["properties"]))
	maps.DeleteFunc(properties, func(name string, _ any) bool { return !keep(name) })

	if p.first != nil {
		for _, name := range p.First.Keep {
			properties[name] = asMap(p.first.schema["properties"])[name]
		}
	}

	p.schema = maps.Clone(p.schema)
	p.schema["properties"] = properties
	p.schema["required"] = slices.DeleteFunc(slices.Clone(asList(p.schema["required"])), func(name any) bool {
		_, kept := properties[fmt.Sprint(name)]

		return !kept
	})

	names := naming{api: map[string]string{}, aliases: map[string]string{}}
	for name := range properties {
		names.api[name] = name
		if own, ok := p.names.api[name]; ok {
			names.api[name] = own
		}
	}

	for alias, name := range p.names.aliases {
		if _, kept := properties[name]; kept {
			names.aliases[alias] = name
		}
	}

	p.names = names

	return p
}

/*
risk is the highest risk of the picks, and whether they all only read.
*/
func (b blended) risk() (Risk, bool) {
	highest, reads := RiskRead, true

	for _, p := range b.picks {
		highest = max(highest, riskOf(p.op, p.doc))
		reads = reads && p.op.Method == fhttp.MethodGet
	}

	if b.unpublishes() {
		highest = max(highest, RiskReach)
	}

	return highest, reads
}

/*
unpublishes reports whether a pick always sends a status, which
takes a published record away from readers whatever the operation's own
risk says.
*/
func (b blended) unpublishes() bool {
	return slices.ContainsFunc(b.picks, func(p picked) bool { return p.Fixed["status"] != nil })
}

/*
abilities are the sets of abilities that each open a pick.
*/
func (b blended) abilities() [][]string {
	var out [][]string

	for _, p := range b.picks {
		set := slices.Clone(p.op.Abilities)
		if p.first != nil {
			set = append(set, p.first.op.Abilities...)
		}

		out = append(out, set)
	}

	return out
}

/*
naming is every pick's arguments and other names, the first pick that
knows a name deciding what it means.
*/
func (b blended) naming() naming {
	n := naming{api: map[string]string{}, aliases: map[string]string{}}

	for _, p := range b.picks {
		for name, own := range p.names.api {
			if name != p.As {
				n.api[name] = own
			}
		}
	}

	if b.by != "" {
		n.api[b.by] = b.by
	}

	for _, p := range b.picks {
		for alias, name := range p.names.aliases {
			if name == p.As {
				name = b.by
			}

			n.alias(alias, name)
		}
	}

	return n
}

/*
alias reads an argument under one more name, unless that name already
means something.
*/
func (n naming) alias(alias, name string) {
	_, named := n.api[alias]
	if _, taken := n.aliases[alias]; !named && !taken {
		n.aliases[alias] = name
	}
}

/*
union is the schema of the blend: every argument of its picks, in the
blend's words when it has some, saying which picks take it when not all
do.
*/
func (b blended) union(params map[string]string) map[string]any {
	properties := map[string]any{}
	needs := map[string]int{}

	for _, p := range b.picks {
		for name, raw := range asMap(p.schema["properties"]) {
			if name == p.As {
				continue
			}

			properties[name] = merge(asMap(properties[name]), asMap(raw))
		}

		for _, name := range p.required() {
			needs[name]++
		}
	}

	required := []any{}

	for name, raw := range properties {
		schema := maps.Clone(asMap(raw))
		if text, ok := params[name]; ok {
			schema["description"] = text
		}

		schema["description"] = strings.TrimSpace(fmt.Sprint(schema["description"]) + b.takers(name))
		properties[name] = schema

		if needs[name] == len(b.picks) {
			required = append(required, name)
		}
	}

	if b.by != "" {
		properties[b.by] = b.chooser(params[b.by])
		required = append(required, b.by)
	}

	risk, _ := b.risk()
	if risk.confirms() {
		properties[confirmArgument] = confirmSchema()
	}

	slices.SortFunc(required, func(x, y any) int { return strings.Compare(fmt.Sprint(x), fmt.Sprint(y)) })

	return map[string]any{
		"type": "object", "properties": properties, "required": required, "additionalProperties": false,
	}
}

/*
chooser is the schema of the argument that picks the operation.
*/
func (b blended) chooser(text string) map[string]any {
	schema := map[string]any{"type": "string", "description": text}

	kinds := []any{}
	for _, p := range b.picks {
		if p.Kind != "" && !slices.Contains(kinds, any(p.Kind)) {
			kinds = append(kinds, p.Kind)
		}
	}

	if len(kinds) > 0 {
		schema["enum"] = kinds
	}

	return schema
}

/*
takers says which kinds take an argument that not every kind does.
*/
func (b blended) takers(name string) string {
	var kinds, all []string

	for _, p := range b.picks {
		if p.Kind == "" {
			continue
		}

		all = append(all, p.Kind)
		if _, ok := p.names.api[name]; ok {
			kinds = append(kinds, p.Kind)
		}
	}

	kinds, all = slices.Compact(kinds), slices.Compact(all)
	if len(kinds) == len(all) {
		return ""
	}

	return " Only for " + b.by + " " + strings.Join(kinds, ", ") + "."
}

/*
merge joins what two picks say of one argument: the same type, and the
values either allows.
*/
func merge(have, more map[string]any) map[string]any {
	if have == nil {
		return maps.Clone(more)
	}

	one, two := asList(have["enum"]), asList(more["enum"])
	if len(one) == 0 || len(two) == 0 {
		delete(have, "enum")

		return have
	}

	for _, value := range two {
		if !slices.Contains(one, value) {
			one = append(slices.Clone(one), value)
		}
	}

	have["enum"] = one

	return have
}

/*
choose finds the pick a call's arguments ask for.
*/
func (b blended) choose(args map[string]any) (picked, bool) {
	value, _ := args[b.by].(string)

	for _, p := range b.picks {
		if (p.Kind == "" || p.Kind == value) && strings.HasPrefix(value, p.Prefix) &&
			given(args, p.With) && given(args, p.And) {
			return p, true
		}
	}

	return picked{}, false
}

/*
given reports whether a call has the argument, true when none is asked
for.
*/
func given(args map[string]any, name string) bool {
	return name == "" || (args[name] != nil && args[name] != "")
}

/*
read turns the arguments a model sent into the ones the picked operation
takes, or says what to fix.
*/
func (b blended) read(args map[string]any) (map[string]any, error) {
	sent := map[string]any{}

	for name, value := range args {
		if value == nil {
			continue
		}

		if target, ok := b.target(name, args); ok && target != "" {
			name = target
		}

		sent[name] = value
	}

	p, ok := b.choose(sent)
	if !ok {
		return nil, b.unpicked(sent)
	}

	inner, err := p.read(b.inner(p, sent))
	if err != nil {
		return nil, err
	}

	out := maps.Clone(inner)
	delete(out, p.As)

	for _, name := range []string{b.by, confirmArgument} {
		if value, ok := sent[name]; ok && name != "" {
			out[name] = value
		}
	}

	return out, nil
}

/*
inner are a call's arguments as its pick names them.
*/
func (b blended) inner(p picked, args map[string]any) map[string]any {
	out := maps.Clone(args)
	delete(out, confirmArgument)

	if b.by != "" {
		delete(out, b.by)
	}

	if p.As != "" {
		out[p.As] = args[b.by]
	}

	return out
}

/*
unpicked says that nothing in the call says which operation to run.
*/
func (b blended) unpicked(sent map[string]any) error {
	problem := &argumentError{tool: b.built}

	if b.by == "" {
		var names []string
		for _, p := range b.picks {
			if !slices.Contains(names, p.With) {
				names = append(names, p.With)
			}
		}

		problem.reason = "Send one of " + strings.Join(names, ", ") + "."

		return problem
	}

	value, ok := sent[b.by]
	if !ok {
		problem.missing = []string{b.by}

		return problem
	}

	problem.wrong = refuseAll(b.by, value, asMap(asMap(b.schema["properties"])[b.by]))
	if len(problem.wrong) == 0 {
		problem.reason = fmt.Sprintf("%q is not an id this tool reads. %s", fmt.Sprint(value),
			fmt.Sprint(asMap(asMap(b.schema["properties"])[b.by])["description"]))
	}

	return problem
}

/*
run makes the picked operation's request, after the one it needs first.
*/
func (b blended) run(ctx context.Context, api fhttp.Handler, args map[string]any) (any, error) {
	p, ok := b.choose(args)
	if !ok {
		return nil, b.unpicked(args)
	}

	inner := b.inner(p, args)
	maps.Copy(inner, p.Fixed)

	if p.first != nil {
		id, err := p.start(ctx, api, inner)
		if err != nil {
			return nil, err
		}

		inner[p.First.Into] = id
	}

	if b.later == "" {
		return p.run(ctx, api, inner)
	}

	return patiently(ctx, working(b.later, inner), func(ctx context.Context) (any, error) {
		return p.run(ctx, api, inner)
	})
}

/*
start runs the operation a pick needs first, taking its arguments out of
the call's, and returns the id of the record it answered with.
*/
func (p picked) start(ctx context.Context, api fhttp.Handler, args map[string]any) (string, error) {
	own := map[string]any{}

	for _, name := range p.First.Keep {
		if value, ok := args[name]; ok {
			own[name] = value
		}

		delete(args, name)
	}

	a, err := call(ctx, api, p.first.op, p.first.names.request(own))
	if err != nil {
		return "", err
	}

	if a.Status >= fhttp.StatusBadRequest {
		return "", refusal(p.built, own, a)
	}

	id, _ := asMap(asMap(a.Decoded())["data"])["id"].(string)

	return id, nil
}
