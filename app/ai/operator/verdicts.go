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
	"maps"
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
	/* Its checker called it right, though its proof does not give its number. */
	doubted bool
}

/*
readTheProof stands for what a statement should say when its checker
proved it wrong and never wrote the right version.
*/
const readTheProof = "(work it out from the proof)"

/*
verdict is what came of one article's check.
*/
type verdict struct {
	holds    []checkedFact
	wrong    []mistake
	notShown []string
	/* Statements said to hold whose proof gives another number, or none. They are among those not shown. */
	doubted []mistake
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
doubts are the statement when it is said to hold and its proof stands but
does not give its number, for a second look.
*/
func (a answer) doubts(statement string, proof []Proof) []mistake {
	if a.Answer != statementHolds || len(proof) == 0 {
		return nil
	}
	return []mistake{{statement: statement, shouldSay: readTheProof, proof: proof, doubted: true}}
}

/*
verdictOn weighs the answers about an article's statements, and says
what is missing from them.
*/
func (s *session) verdictOn(a models.Article, given map[int]answer) (verdict, []string) {
	v := verdict{holds: []checkedFact{}, notShown: []string{}}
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
			if strings.TrimSpace(in.ShouldSay) == "" {
				problems = append(problems, fmt.Sprintf("Statement %d: should_say is missing.", i+1))
				in.ShouldSay = readTheProof
			}
			v.wrong = append(v.wrong, mistake{statement: statement, shouldSay: in.ShouldSay, proof: proof})
			continue
		}
		v.notShown = append(v.notShown, short)
		v.doubted = append(v.doubted, in.doubts(statement, proof)...)
		if problem != "" && in.Answer != "" {
			v.open = append(v.open, strings.TrimSpace(fmt.Sprintf("%q was called %q from %q. %s", short, in.Answer,
				truncate(strings.Join(in.Proof, " / "), factKept), in.ShouldSay)))
		}
		if problem != "" {
			problems = append(problems, fmt.Sprintf("Statement %d: %s.", i+1, problem))
		}
	}
	if few := s.hasty(v); few != "" {
		problems = append(problems, few)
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
	if missing := unbacked(statement, found); in.Answer == statementHolds && len(missing) > 0 {
		return proof, fmt.Sprintf("its proof does not give %s. Put the lines you read into the statement's unit, as "+
			"900 seconds are 15 minutes. If they give another number, the statement is wrong",
			strings.Join(missing, ", "))
	}
	return proof, ""
}

/*
sentBackMost is how often the answers about one article are sent back.
*/
const sentBackMost = 2

/*
sendBack reports whether an article's answers may be sent back again.
*/
func (v *evidence) sendBack(article ids.UUID) bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.sentBack == nil {
		v.sentBack = map[ids.UUID]int{}
	}
	v.sentBack[article]++
	return v.sentBack[article] <= sentBackMost
}

/*
settling reports whether an article has answers to record as they are,
and sends them back no more.
*/
func (v *evidence) settling(article ids.UUID) bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	if len(v.answers[article]) == 0 || v.sentBack == nil {
		return false
	}
	v.sentBack[article] = sentBackMost
	return true
}

/*
answered adds answers to those given about an article before, and
returns them all: a model asked to look again often sends only part of
them.
*/
func (v *evidence) answered(article ids.UUID, answers []answer) map[int]answer {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.answers == nil {
		v.answers = map[ids.UUID]map[int]answer{}
	}
	if v.answers[article] == nil {
		v.answers[article] = map[int]answer{}
	}
	all := v.answers[article]
	for _, in := range answers {
		all[in.Statement] = in.over(all[in.Statement])
	}
	return maps.Clone(all)
}

/*
over is the answer with what it leaves out taken from the one before it.
*/
func (a answer) over(before answer) answer {
	if a.Answer == "" {
		return before
	}
	if a.Answer != before.Answer {
		return a
	}
	if len(a.Proof) == 0 {
		a.Proof = before.Proof
	}
	if strings.TrimSpace(a.ShouldSay) == "" {
		a.ShouldSay = before.ShouldSay
	}
	return a
}

/*
hasty says that too little of an article was looked for, when a checker
that has code to read, and may still read, leaves most of it open.
*/
func (s *session) hasty(v verdict) string {
	open, all := len(v.notShown), len(v.notShown)+len(v.holds)+len(v.wrong)
	if s.closing || len(s.repoNames()) == 0 || 2*open <= all {
		return ""
	}
	return fmt.Sprintf("%d of %d statements are not shown, so you looked at too little. Read the files your searches "+
		"named from the top, and search for other words, before you call one not_shown.", open, all)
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
