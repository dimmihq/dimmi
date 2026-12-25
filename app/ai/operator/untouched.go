/*
|--------------------------------------------------------------------------
| Articles Left As They Are
|--------------------------------------------------------------------------
|
| A large pull request leaves a long list, and a run that has worked
| through most of it forgets the rest. So after each suggestion it is
| shown again what is still open, word for word, until every article the
| changes affect has a fix or a reason.
|
*/

package operator

import (
	"fmt"
	"slices"
	"strings"

	"github.com/dimmihq/dimmi/app/models"
)

/*
recallsMost is how often a run is reminded of the articles still open.
*/
const recallsMost = 3

/*
marked is one article a large pull request affects, and what a reader
found wrong in it.
*/
type marked struct{ article, title, lines string }

/*
mark keeps what the readers found, for untouched to bring up again.
*/
func (v *evidence) mark(articles []models.Article, said []string) {
	if v == nil {
		return
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	for i, a := range articles {
		if said[i] != "" && !strings.HasPrefix(said[i], nothingAffected) {
			v.marked = append(v.marked, marked{models.PublicID(models.PrefixArticle, a.ID), a.Title, said[i]})
		}
	}
}

/*
untouched asks about the articles a large pull request affects, or that
the run read, and that have no suggestion yet. Empty when there is
nothing to ask.
*/
func (s *session) untouched() string {
	v := s.evidence
	if v == nil {
		return ""
	}
	suggested := s.fixed()
	v.mu.Lock()
	defer v.mu.Unlock()
	if !v.large {
		return ""
	}
	if open := v.open(suggested); open != "" {
		return open
	}
	return v.unchanged(suggested)
}

/*
fixed are the articles the run already has a suggestion for.
*/
func (s *session) fixed() map[string]bool {
	out := map[string]bool{}
	for _, c := range s.proposed {
		for _, op := range Operations(c.Operations) {
			if op.Article != nil {
				out[models.PublicID(models.PrefixArticle, *op.Article)] = true
			}
		}
	}
	return out
}

/*
open repeats what is wrong in the affected articles nothing was suggested
for.
*/
func (v *evidence) open(suggested map[string]bool) string {
	var b strings.Builder
	for _, m := range v.marked {
		if !suggested[m.article] {
			fmt.Fprintf(&b, "\n“%s” (id %s):\n%s\n", m.title, m.article, untrusted(m.lines))
		}
	}
	if b.Len() == 0 || v.recalls == recallsMost {
		return ""
	}
	v.recalls++
	return "\nStill open: the changes affect these articles too, and they have no suggestion yet. Read the article " +
		"again before you say that it is right already. Send one more call with every fix they need, or say in " +
		"your message why they need none.\n" + b.String()
}

/*
unchanged asks once about the articles that were read and left as they
are.
*/
func (v *evidence) unchanged(suggested map[string]bool) string {
	if v.asked {
		return ""
	}
	v.asked = true
	var left []string
	for _, r := range v.readings {
		known := slices.ContainsFunc(v.marked, func(m marked) bool { return m.article == r.article })
		if r.whole && !known && !suggested[r.article] && !slices.Contains(left, r.name) {
			left = append(left, r.name)
		}
	}
	if len(left) == 0 {
		return ""
	}
	return "\nYou read these too and suggested nothing for them: " + strings.Join(left, ", ") +
		". The list of changes is long, so go through it once more for each of them. An article also needs " +
		"a fix when it lists choices, such as providers, plans, settings or limits, and the list lacks a new one. " +
		"Send one more call with every fix they need, or say in your message why they need none."
}
