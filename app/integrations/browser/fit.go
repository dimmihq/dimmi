/*
|--------------------------------------------------------------------------
| Fitting A Page
|--------------------------------------------------------------------------
|
| A board with a hundred cards says the same thing a hundred times, and
| what a click just opened often comes after them. So a page too long to
| read is made shorter where it repeats itself first: of things alike in
| a row, a few stay and the rest are counted. Only what is still too long
| after that is cut at the end.
|
*/

package browser

import (
	"fmt"
	"strings"
)

/*
line is one element of the outline, with how deep it is in the page.
*/
type line struct {
	depth int
	role  string
	text  string
}

/*
fitted is the outline within its limit, and a note when some is left out.
*/
func fitted(lines []line) View {
	text, whole := joined(lines)

	for _, keep := range []int{12, 6, 3} {
		if whole {
			break
		}

		text, whole = joined(thinned(lines, keep))
	}

	view := View{Outline: text}
	if !whole {
		view.Notes = append(view.Notes, "The page is longer than this. Read one part of it by its number.")
	}

	return view
}

/*
joined is the lines as text, up to the limit, and whether all fit.
*/
func joined(lines []line) (string, bool) {
	var b strings.Builder

	for _, l := range lines {
		if b.Len() > maxOutline {
			return b.String(), false
		}

		if b.Len() > 0 {
			b.WriteByte('\n')
		}

		b.WriteString(strings.Repeat("  ", min(l.depth, 12)) + l.text)
	}

	return b.String(), true
}

/*
run counts, by depth, how many things alike have followed each other.
*/
type run struct {
	roles  map[int]string
	counts map[int]int
}

/*
count adds a thing with so many lines in it and returns how many alike
there are now, zero for one with nothing in it. It ends every run inside
of what came before.
*/
func (r run) count(l line, inner int) int {
	for depth := range r.roles {
		if depth > l.depth {
			delete(r.roles, depth)
			delete(r.counts, depth)
		}
	}

	if inner == 0 || r.roles[l.depth] != l.role {
		r.counts[l.depth] = 0
	}

	r.roles[l.depth] = l.role
	if inner > 0 {
		r.counts[l.depth]++
	}

	return r.counts[l.depth]
}

/*
thinned keeps the first few of the things alike that follow each other:
the same role at the same depth, each with something in it. What a menu
or a list of choices offers has nothing in it, and stays.
*/
func thinned(lines []line, keep int) []line {
	var out []line

	alike := run{roles: map[int]string{}, counts: map[int]int{}}

	for i := 0; i < len(lines); i++ {
		end := i + 1
		for end < len(lines) && lines[end].depth > lines[i].depth {
			end++
		}

		n := alike.count(lines[i], end-i-1)
		if n <= keep {
			out = append(out, lines[i])

			continue
		}

		if n == keep+1 {
			out = append(out, line{depth: lines[i].depth})
		}

		out[len(out)-1].text = fmt.Sprintf("(%d more like these)", n-keep)
		i = end - 1
	}

	return out
}
