/*
|--------------------------------------------------------------------------
| Verdicts
|--------------------------------------------------------------------------
|
| What a check says about an article is worked out here from the answers,
| never taken from the model: a quote that stands nowhere proves nothing,
| and neither does one about another number.
|
*/

package operator

import (
	"fmt"
	"strings"

	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/models"
)

/*
mistake is a statement that is wrong, what it should say, and the words
that show it.
*/
type mistake struct {
	statement, shouldSay string
	proof                []Proof
}

/*
verdict is what came of one article's check.
*/
type verdict struct {
	holds    []checkedFact
	wrong    []mistake
	notShown []string
	/* What the checker said without carrying it, for the main agent to look at. */
	open []string
}

/*
result is the verdict in a word.
*/
func (v verdict) result() string {
	switch {
	case len(v.wrong) > 0:
		return CheckWrong
	case len(v.holds) >= len(v.notShown):
		return CheckRight
	}
	return CheckUnsure
}

/*
told says what is wrong with an article and what could not be checked,
for whoever suggests the fixes and writes to the team.
*/
func (v verdict) told(a models.Article) string {
	var b strings.Builder
	fmt.Fprintf(&b, "“%s” (id %s): %d statements hold, %d wrong, %d not shown.\n", a.Title,
		models.PublicID(models.PrefixArticle, a.ID), len(v.holds), len(v.wrong), len(v.notShown))
	for _, m := range v.wrong {
		fmt.Fprintf(&b, "Wrong: %s\nShould say: %s\n", untrusted(m.statement), untrusted(m.shouldSay))
		for _, p := range m.proof {
			fmt.Fprintf(&b, "Proof, in %s: %s\n", p.Source, untrusted(p.Quote))
		}
	}
	for _, o := range v.open {
		fmt.Fprintf(&b, "Not settled, so read the lines yourself if it matters: %s\n", untrusted(o))
	}
	for _, n := range v.notShown {
		fmt.Fprintf(&b, "Not shown: %s\n", untrusted(n))
	}
	return b.String()
}

/*
verdictOn weighs the answers about an article's statements, and says
what is missing from them.
*/
func (s *session) verdictOn(a models.Article, answers []answer) (verdict, []string) {
	v := verdict{holds: []checkedFact{}, notShown: []string{}}
	given := map[int]answer{}
	for _, in := range answers {
		given[in.Statement] = in
	}
	var problems []string
	for i, statement := range statementsOf(a.BodyMarkdown) {
		in, answered := given[i+1]
		short := truncate(statement, factKept)
		proof, problem := s.weigh(a.ID, statement, in)
		switch {
		case !answered:
			problem = "it has no answer"
		case problem != "" || in.Answer == statementNotShown:
		case in.Answer == statementHolds:
			v.holds = append(v.holds, checkedFact{Fact: short, Proof: proof[0]})
			continue
		default:
			v.wrong = append(v.wrong, mistake{statement: statement, shouldSay: in.ShouldSay, proof: proof})
			continue
		}
		v.notShown = append(v.notShown, short)
		if problem != "" && in.Answer != "" {
			v.open = append(v.open, strings.TrimSpace(fmt.Sprintf("%q was called %q from %q. %s", short, in.Answer,
				truncate(strings.Join(in.Proof, " / "), factKept), in.ShouldSay)))
		}
		if problem != "" {
			problems = append(problems, fmt.Sprintf("Statement %d: %s.", i+1, problem))
		}
	}
	return v, problems
}

/*
weigh looks an answer's proof up, and says why it does not carry the
answer when it does not.
*/
func (s *session) weigh(article ids.UUID, statement string, in answer) ([]Proof, string) {
	switch in.Answer {
	case statementNotShown:
		return nil, ""
	case statementHolds, statementWrong:
	default:
		return nil, "the answer is holds, wrong or not_shown"
	}
	if len(in.Proof) == 0 {
		return nil, "it has no proof; quote the line that shows it"
	}
	var proof []Proof
	var found []string
	for _, quote := range in.Proof[:min(len(in.Proof), proofMost)] {
		if p, err := s.provenBy([]string{quote}, article); err == nil {
			proof, found = append(proof, p...), append(found, quote)
		}
	}
	if len(proof) == 0 {
		return nil, "its proof is not a line you read in this run outside the article, or is too short"
	}
	if in.Answer == statementWrong && strings.TrimSpace(in.ShouldSay) == "" {
		return nil, "should_say is missing"
	}
	if missing := unbacked(statement, found); in.Answer == statementHolds && len(missing) > 0 {
		return nil, fmt.Sprintf("its proof does not give %s. If the lines you read give another number, the "+
			"statement is wrong", strings.Join(missing, ", "))
	}
	return proof, ""
}

/*
sendBack reports whether an article's answers may be sent back, which
happens once.
*/
func (v *evidence) sendBack(article ids.UUID) bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.sentBack[article] {
		return false
	}
	if v.sentBack == nil {
		v.sentBack = map[ids.UUID]bool{}
	}
	v.sentBack[article] = true
	return true
}

/*
checked remembers what came of an article's check in this run.
*/
func (v *evidence) checked(article ids.UUID, was verdict) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.verdicts == nil {
		v.verdicts = map[ids.UUID]verdict{}
	}
	v.verdicts[article] = was
}

/*
verdictOf is what came of an article's check in this run.
*/
func (v *evidence) verdictOf(article ids.UUID) (verdict, bool) {
	v.mu.Lock()
	defer v.mu.Unlock()
	was, ok := v.verdicts[article]
	return was, ok
}
