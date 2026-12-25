/*
|--------------------------------------------------------------------------
| Reading A Page As Text
|--------------------------------------------------------------------------
|
| Chrome already describes every page for screen readers: what is a
| button, what it is called, whether it is open. That description, with
| the layout that says nothing left out, is what a model reads instead of
| a picture. Every line carries a number that names the element in the
| next step, and an element keeps its number while the page lives.
|
*/

package browser

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

/*
maxOutline is the longest text one look at a page returns, in bytes, and
maxName the longest name of one element.
*/
const (
	maxOutline = 24 << 10
	maxName    = 160
)

/*
View is a page as text: its title, its address, what is on it, and what
happened since the last look that the page itself does not show.
*/
type View struct {
	Title   string
	URL     string
	Status  int
	Outline string
	Notes   []string
}

/*
Target names an element so that it can be found again on another day:
its role, its name, and which of the elements with both it is.
*/
type Target struct {
	Role  string `json:"role"`
	Name  string `json:"name"`
	Index int    `json:"index,omitempty"`
}

/*
Any is the target without its place among those that read the same.
*/
func (t Target) Any() Target { return Target{Role: t.Role, Name: t.Name} }

/*
Toggles reports whether clicking the element flips a setting.
*/
func (t Target) Toggles() bool {
	return slices.Contains([]string{"switch", "checkbox"}, t.Role)
}

/*
axValue is a value in Chrome's description, of any type.
*/
type axValue struct {
	Value any `json:"value"`
}

/*
text is the value as text, without line breaks.
*/
func (v axValue) text() string {
	if v.Value == nil {
		return ""
	}

	return strings.Join(strings.Fields(fmt.Sprint(v.Value)), " ")
}

/*
axNode is one element in Chrome's description of a page.
*/
type axNode struct {
	ID         string   `json:"nodeId"` //nolint:tagliatelle // Chrome's own field name.
	Ignored    bool     `json:"ignored"`
	Role       axValue  `json:"role"`
	Name       axValue  `json:"name"`
	Value      axValue  `json:"value"`
	Children   []string `json:"childIds"`         //nolint:tagliatelle // Chrome's own field name.
	Backend    int64    `json:"backendDOMNodeId"` //nolint:tagliatelle // Chrome's own field name.
	Properties []struct {
		Name  string  `json:"name"`
		Value axValue `json:"value"`
	} `json:"properties"`
}

/*
property is one of the element's properties as text.
*/
func (n axNode) property(name string) string {
	for _, p := range n.Properties {
		if p.Name == name {
			return p.Value.text()
		}
	}

	return ""
}

/*
references keeps the number each element was given.
*/
type references struct {
	next    int
	numbers map[int64]int
	nodes   map[int]int64
	targets map[int]Target
}

/*
newReferences starts counting at one.
*/
func newReferences() *references {
	return &references{numbers: map[int64]int{}, nodes: map[int]int64{}, targets: map[int]Target{}}
}

/*
of is an element's number, a new one when it has none yet.
*/
func (r *references) of(backend int64) int {
	if n, ok := r.numbers[backend]; ok {
		return n
	}

	r.next++
	r.numbers[backend], r.nodes[r.next] = r.next, backend

	return r.next
}

/*
outline writes the description: the elements by id, the lines so far,
and how many elements with each role and name came before.
*/
type outline struct {
	nodes map[string]axNode
	refs  *references
	lines []line
	seen  map[Target]int
}

/*
Read looks at the page and returns it as text. Under limits it to one
element and what is in it; zero reads the whole page.
*/
func (s *Session) Read(ctx context.Context, under int) (View, error) {
	var tree struct {
		Nodes []axNode `json:"nodes"`
	}

	if err := s.do(ctx, "Accessibility.getFullAXTree", params{}, &tree); err != nil {
		return View{}, err
	}

	o := &outline{nodes: map[string]axNode{}, refs: s.refs, seen: map[Target]int{}}
	for _, n := range tree.Nodes {
		o.nodes[n.ID] = n
	}

	if len(tree.Nodes) > 0 {
		o.write(tree.Nodes[0], place{shown: under == 0, under: under})
	}

	view := fitted(o.lines)

	var where struct {
		Title string `json:"title"`
		URL   string `json:"url"`
	}

	if err := s.evaluate(ctx, `({title: document.title, url: location.href})`, &where); err != nil {
		return View{}, err
	}

	view.Title, view.URL = where.Title, where.URL
	s.notes(&view)

	return view, nil
}

/*
notes adds what the page does not say itself: how it was answered, a
dialog that was dismissed and the changes that were refused.
*/
func (s *Session) notes(v *View) {
	s.mu.Lock()
	v.Status = s.status

	if s.dialog != "" {
		v.Notes = append(v.Notes, fmt.Sprintf("The page asked %q and was answered no.", s.dialog))
		s.dialog = ""
	}
	s.mu.Unlock()

	if v.Status >= 400 {
		v.Notes = append(v.Notes, "The page was answered with status "+strconv.Itoa(v.Status)+".")
	}

	if refused := s.guard.takeRefused(); len(refused) > 0 {
		v.Notes = append(v.Notes, "Refused, because this session only looks: "+strings.Join(refused, ", ")+".")
	}
}

/*
place is where in the outline an element is written: how deep, whether
it is inside the part asked for, the number of that part, and the name
of the element around it, which its own text would only repeat.
*/
type place struct {
	depth  int
	shown  bool
	under  int
	around string
}

/*
layoutRoles say how a page is laid out and nothing about what is on it.
*/
func layoutRoles() []string {
	return []string{
		"none", "generic", "presentation", "InlineTextBox", "LineBreak", "Section", "paragraph", "ListMarker",
		"LayoutTable", "LayoutTableRow", "LayoutTableCell", "rowgroup", "strong", "emphasis", "RootWebArea", "group",
		"SvgRoot", "Abbr", "time", "code", "DescriptionList", "Iframe", "LabelText", "list", "image", "status",
	}
}

/*
write adds an element and what is in it.
*/
func (o *outline) write(n axNode, at place) {
	role, name := n.Role.text(), n.Name.text()
	if role == "StaticText" {
		role = "text"
	}

	if n.Backend != 0 && says(n, at.around) {
		ref := o.refs.of(n.Backend)
		o.number(ref, role, name)

		at.shown = at.shown || ref == at.under
		if at.shown {
			o.add(n, role, at.depth, ref)
			at.depth++
		}

		if around := strings.TrimSpace(name + " " + n.Value.text()); around != "" {
			at.around = around
		}
	}

	if role == "text" {
		return
	}

	for _, id := range n.Children {
		if child, ok := o.nodes[id]; ok {
			o.write(child, at)
		}
	}
}

/*
says reports whether an element tells the reader anything: text the
element around it does not already carry as its name, anything with a
role that is not layout, or layout somebody gave a name.
*/
func says(n axNode, around string) bool {
	role, name := n.Role.text(), n.Name.text()

	switch role {
	case "", "RootWebArea", "ListMarker", "InlineTextBox", "LineBreak":
		return false
	case "StaticText":
		return !n.Ignored && name != "" && !strings.Contains(around, name)
	default:
		return !n.Ignored && (name != "" || !slices.Contains(layoutRoles(), role))
	}
}

/*
number remembers how to find the element again.
*/
func (o *outline) number(ref int, role, name string) {
	t := Target{Role: role, Name: name}
	index := o.seen[t]
	o.seen[t]++
	t.Index = index
	o.refs.targets[ref] = t
}

/*
add writes one element: what it is, its name, its number and the state
that matters.
*/
func (o *outline) add(n axNode, role string, depth, ref int) {
	var b strings.Builder

	b.WriteString("[" + strconv.Itoa(ref) + "] " + role)

	if name := n.Name.text(); name != "" {
		b.WriteString(" " + strconv.Quote(shorten(name, maxName)))
	}

	if value := n.Value.text(); value != "" && value != n.Name.text() {
		b.WriteString(" value " + strconv.Quote(shorten(value, maxName)))
	}

	for _, p := range states() {
		if p == "level" && role != "heading" {
			continue
		}

		if v := n.property(p); v != "" && v != "false" || (p == "expanded" && v == "false") {
			b.WriteString(" " + p + "=" + v)
		}
	}

	o.lines = append(o.lines, line{depth: depth, role: role, text: b.String()})
}

/*
states are the properties worth telling.
*/
func states() []string {
	return []string{"expanded", "checked", "selected", "pressed", "disabled", "required", "invalid", "level"}
}

/*
shorten cuts a long text at the limit.
*/
func shorten(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}

	return string(runes[:limit-1]) + "…"
}

/*
TargetOf names an element so that a later session can find it.
*/
func (s *Session) TargetOf(ref int) (Target, bool) {
	t, ok := s.refs.targets[ref]

	return t, ok
}

/*
Find returns the number of the element a target names on the page as it
is now, zero when the page has none. The name of a button that says its
value, such as "Due date in 3 days", changes with it, so one that starts
the same is taken when it is the only one.
*/
func (s *Session) Find(ctx context.Context, t Target) (int, error) {
	if _, err := s.Read(ctx, 0); err != nil {
		return 0, err
	}

	near := make([]int, 0, 1)

	for ref, known := range s.refs.targets {
		if !known.starts(t) || !s.present(ctx, ref) {
			continue
		}

		if known == t {
			return ref, nil
		}

		near = append(near, ref)
	}

	if len(near) == 1 {
		return near[0], nil
	}

	return 0, nil
}

/*
starts reports whether an element is the one meant, or a control whose
name starts with the same two words.
*/
func (t Target) starts(meant Target) bool {
	if t == meant {
		return true
	}

	a, b := strings.Fields(t.Name), strings.Fields(meant.Name)

	return (Target{Role: t.Role}) == (Target{Role: meant.Role}) &&
		slices.Contains([]string{"button", "combobox"}, t.Role) &&
		len(a) > 2 && len(b) > 2 && slices.Equal(a[:2], b[:2])
}

/*
present reports whether an element is still in the page.
*/
func (s *Session) present(ctx context.Context, ref int) bool {
	raw, err := s.on(ctx, ref, `function () { return this.isConnected }`)

	return err == nil && string(raw) == "true"
}

/*
raw is a value read from the page, not decoded yet.
*/
type raw = json.RawMessage
