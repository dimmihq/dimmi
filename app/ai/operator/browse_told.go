/*
|--------------------------------------------------------------------------
| What The Writer Is Told
|--------------------------------------------------------------------------
|
| The model that writes the article never sees the pages. It reads what
| each picture shows, the clicks that led there and what is marked, with
| the words people see on screen and not the names a screen reader gets.
|
*/

package operator

import (
	"context"
	"fmt"
	"strings"

	"github.com/dimmihq/dimmi/app/actions/products"
	"github.com/dimmihq/dimmi/app/integrations/browser"
	"github.com/dimmihq/dimmi/app/support/markup"
)

/*
stepOn is a step on an element, with the text people see on it now: the
click may change it.
*/
func (b *browsing) stepOn(ctx context.Context, do string, ref int, target browser.Target) (products.Step, error) {
	facts, err := b.window.Facts(ctx, ref)
	return products.Step{Do: do, Target: &target, Label: facts.Reads}, err
}

/*
seen is an element as a reader would find it: the text on it, or, for an
icon, that it has none and what it is called.
*/
func seen(t browser.Target, label string) string {
	if label != "" {
		return t.Role + " " + untrusted(fmt.Sprintf("%q", label))
	}
	return t.Role + " without text, for " + untrusted(named(t))
}

/*
named is an element in words.
*/
func named(t browser.Target) string {
	if t.Name == "" {
		return "a " + t.Role
	}
	return fmt.Sprintf("%q", truncate(t.Name, 60))
}

/*
told is what the writer reads of a picture: what it shows, the clicks
that led there and what is marked on it.
*/
func (b *browsing) told(in capturing, taken products.Taken) string {
	var out strings.Builder
	out.WriteString("Shows: " + untrusted(strings.TrimSpace(in.Shows)) + "\nSteps to it: ")
	for i, st := range taken.Recipe.Steps {
		if i > 0 {
			out.WriteString(", then ")
		}
		switch st.Do {
		case "open":
			out.WriteString("open " + st.Address)
		case "type":
			out.WriteString("type " + untrusted(fmt.Sprintf("%q", st.Text)) + " into " + seen(*st.Target, st.Label))
		case "press":
			out.WriteString("press " + st.Key)
		default:
			out.WriteString(st.Do + " " + seen(*st.Target, st.Label))
		}
	}
	for i, m := range taken.Recipe.Marks {
		if i == 0 {
			out.WriteString("\nMarked on it:")
		}
		what := m.Kind
		if m.Kind == markup.KindNumber {
			what = fmt.Sprintf("number %d", m.Number)
		}
		out.WriteString(" " + what + " on " + seen(m.Target, m.Label) + ";")
	}
	return strings.TrimSuffix(out.String(), ";")
}
