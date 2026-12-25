/*
|--------------------------------------------------------------------------
| Second Look
|--------------------------------------------------------------------------
|
| A checker that goes through twenty statements likes to improve the ones
| that are true: it says the same in other words and calls the first
| version wrong. A teammate who accepts the one real fix then accepts
| those too. So each statement called wrong is read once more on its own,
| by a model that does not know who called it that. A fix that changes a
| number needs no second look: its proof was held against the number. The
| other way round, a statement called right whose proof gives another
| number is read again too, since a checker may not turn 900 seconds into
| 15 minutes.
|
*/

package operator

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/dimmihq/dimmi/app/models"
)

/*
What a second look says first: the statement is wrong, it is true after
all, or the proof does not show that it is wrong. A statement called
wrong stays so unless the look says otherwise, and one called right is
wrong only when the look says so.
*/
const (
	lookMisleads = "MISLEADS"
	lookFine     = "FINE"
	lookUnproven = "UNPROVEN"
)

/*
lookAgain reads each mistake of a verdict once more, and takes out those
that are none.
*/
func (e *Engine) lookAgain(ctx context.Context, s *session, a models.Article, v verdict) verdict {
	if s.outside || s.llm == nil {
		return v
	}
	said := e.looks(ctx, s, a, v.wrong)
	var wrong []mistake
	for i, m := range v.wrong {
		fact := truncate(m.statement, factKept)
		switch {
		case strings.HasPrefix(said[i], lookFine):
			v.holds = append(v.holds, checkedFact{Fact: fact, Proof: m.proof[0]})
		case strings.HasPrefix(said[i], lookUnproven):
			v.notShown = append(v.notShown, fact)
		default:
			wrong = append(wrong, m)
		}
	}
	for i, look := range e.looks(ctx, s, a, v.doubted) {
		if strings.HasPrefix(look, lookMisleads) {
			wrong = append(wrong, v.doubted[i])
			v.notShown = slices.DeleteFunc(v.notShown, func(fact string) bool {
				return fact == truncate(v.doubted[i].statement, factKept)
			})
		}
	}
	v.wrong = wrong
	return v
}

/*
looks asks about each mistake that needs a look, all at the same time;
the answer for one that needs none is empty.
*/
func (e *Engine) looks(ctx context.Context, s *session, a models.Article, list []mistake) []string {
	said := make([]string, len(list))
	var wg sync.WaitGroup
	for i, m := range list {
		if m.needsLook() {
			wg.Go(func() { said[i], _ = e.readOnce(ctx, s, taskSecondLook, m.question(a)) })
		}
	}
	wg.Wait()
	return said
}

/*
needsLook reports whether a statement is read again: when its checker
called it right without its number, or when it keeps its numbers as it
is put right, so that only its words are said to be wrong.
*/
func (m mistake) needsLook() bool {
	if m.doubted || m.shouldSay == readTheProof {
		return m.doubted
	}
	return slices.Equal(figurePattern.FindAllString(m.statement, -1), figurePattern.FindAllString(m.shouldSay, -1))
}

/*
question is what the second look reads about a mistake.
*/
func (m mistake) question(a models.Article) string {
	other := m.shouldSay
	if m.doubted {
		other = "(none given: compare the sentence with the quoted lines)"
	}
	var lines strings.Builder
	for _, p := range m.proof {
		fmt.Fprintf(&lines, "%s: %s\n", p.Source, p.Quote)
	}
	return fmt.Sprintf("The sentence in the article:\n%s\n\nThe other version:\n%s\n\nThe quoted lines:\n%s\n"+
		"The article “%s”:\n\n%s", m.statement, other, lines.String(), a.Title, truncate(a.BodyMarkdown, 20000))
}
