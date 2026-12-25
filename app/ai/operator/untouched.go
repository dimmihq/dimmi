/*
|--------------------------------------------------------------------------
| Articles Left As They Are
|--------------------------------------------------------------------------
|
| A large pull request leaves a long list, and a run that has worked
| through most of it forgets the rest. So after each suggestion it is
| shown again what is still open, word for word, until every article the
| changes affect has a fix or a reason. It cannot mark the pull request as
| done or give its answer over an open one without being asked, and what
| it still leaves out is named under its message: the next run will not
| look at the same pull request again.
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
openTurnsMost is how many more turns a run gets to close, at most, one
for each affected article it has not come to.
*/
const openTurnsMost = 6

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
	suggested, left := s.fixed(), s.openArticles()
	v.mu.Lock()
	defer v.mu.Unlock()
	if !v.large {
		return ""
	}
	if open := v.open(left); open != "" {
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
openArticles are the articles a large pull request affects that have no
suggestion yet. Only the run itself closes them, never its helpers.
*/
func (s *session) openArticles() []marked {
	v := s.evidence
	if v == nil || s.sub != nil || s.browse != nil {
		return nil
	}
	suggested := s.fixed()
	v.mu.Lock()
	defer v.mu.Unlock()
	return slices.DeleteFunc(slices.Clone(v.marked), func(m marked) bool { return suggested[m.article] })
}

/*
open repeats what is wrong in the affected articles nothing was suggested
for.
*/
func (v *evidence) open(left []marked) string {
	if len(left) == 0 || v.recalls == recallsMost {
		return ""
	}
	v.recalls++
	return "\nStill open: the changes affect these articles too, and they have no suggestion yet. Read the article " +
		"again before you say that it is right already. Send one more call with every fix they need, or say in " +
		"your message why they need none.\n" + wrongIn(left)
}

/*
wrongIn says what is wrong in each article.
*/
func wrongIn(left []marked) string {
	var b strings.Builder
	for _, m := range left {
		fmt.Fprintf(&b, "\n“%s” (id %s):\n%s\n", m.title, m.article, untrusted(m.lines))
	}
	return b.String()
}

/*
keepOpen sends a run that wants to close back to the affected articles
without a suggestion: once, and again each time it got further.
*/
func (s *session) keepOpen(tool string) (result, bool) {
	left := s.openArticles()
	if len(left) == 0 {
		return result{}, false
	}
	v := s.evidence
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.heldAt == len(left) {
		return result{}, false
	}
	v.heldAt = len(left)
	return result{
		text: fmt.Sprintf("NOT done yet. The next run skips this pull request, and it also affects %d article(s) "+
			"without a suggestion. Send propose_article_edits with every fix they need first. When one needs none, "+
			"name it in your message with the reason. Then call %s again.\n%s", len(left), tool, wrongIn(left)),
		step: Step{Tool: tool, Summary: fmt.Sprintf("Went back to %d articles without a suggestion", len(left))},
	}, true
}

/*
unnamed are the open articles a message says nothing about.
*/
func (s *session) unnamed(text string) []marked {
	return slices.DeleteFunc(s.openArticles(), func(m marked) bool { return strings.Contains(text, m.title) })
}

/*
holdAnswer is what a run is told, once, whose answer leaves out articles
the changes affect. Empty when the answer may stand.
*/
func (s *session) holdAnswer(text string) string {
	left := s.unnamed(text)
	if len(left) == 0 || s.evidence.heldAnswer {
		return ""
	}
	s.evidence.heldAnswer = true
	return "Your message says nothing about these articles, which the pull request affects too. Send " +
		"propose_article_edits with every fix they need, then write your whole message again. When one needs no " +
		"fix, name it in the message with the reason.\n" + wrongIn(left)
}

/*
leftOut is the line under a run's message that names the affected
articles it neither changed nor mentioned.
*/
func (s *session) leftOut(text string) string {
	left := s.unnamed(text)
	if len(left) == 0 {
		return ""
	}
	names := make([]string, len(left))
	for i, m := range left {
		names[i] = "**" + m.title + "**"
	}
	return "\n\nI did not get to these articles, and the changes affect them too. Someone should check them: " +
		strings.Join(names, ", ") + "."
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
