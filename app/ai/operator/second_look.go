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
| number needs no second look: its proof was held against the number.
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
What a second look says first: the statement is true after all, or the
proof does not show that it is wrong. Anything else leaves it wrong.
*/
const (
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
	said := make([]string, len(v.wrong))
	var wg sync.WaitGroup
	for i, m := range v.wrong {
		if m.shouldSay == readTheProof || !m.sameNumbers() {
			continue
		}
		wg.Go(func() { said[i], _ = e.readOnce(ctx, s, taskSecondLook, m.question(a)) })
	}
	wg.Wait()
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
	v.wrong = wrong
	return v
}

/*
sameNumbers reports whether the statement keeps its numbers when it is
put right, so that only its words are said to be wrong.
*/
func (m mistake) sameNumbers() bool {
	return slices.Equal(figurePattern.FindAllString(m.statement, -1), figurePattern.FindAllString(m.shouldSay, -1))
}

/*
question is what the second look reads about a mistake.
*/
func (m mistake) question(a models.Article) string {
	var lines strings.Builder
	for _, p := range m.proof {
		fmt.Fprintf(&lines, "%s: %s\n", p.Source, p.Quote)
	}
	return fmt.Sprintf("The sentence in the article:\n%s\n\nThe other version:\n%s\n\nThe quoted lines:\n%s\n"+
		"The article “%s”:\n\n%s", m.statement, m.shouldSay, lines.String(), a.Title, truncate(a.BodyMarkdown, 20000))
}
