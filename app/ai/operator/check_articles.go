/*
|--------------------------------------------------------------------------
| Check Articles
|--------------------------------------------------------------------------
|
| One model checking eight articles in one go rushes every one of them.
| So each article gets a checker of its own: a subagent with nothing to
| do but answer that article's statements, one by one. The checkers work
| side by side and record what they found themselves, so a run that ends
| early keeps what was checked. The main agent gets what is wrong, with
| its proof, and makes the suggestions.
|
*/

package operator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/dimmihq/dimmi/app/models"
	"github.com/dimmihq/dimmi/app/support/prompts"
)

/*
checkersAtOnce is how many articles are checked at the same time.
*/
const checkersAtOnce = 5

/*
checkArticles checks articles, each by a checker of its own. An agent
from outside gets the first one's statements to check itself.
*/
func (e *Engine) checkArticles(ctx context.Context, s *session, args json.RawMessage) (result, error) {
	var in struct {
		IDs []string `json:"article_ids"`
	}
	if err := decode(args, &in); err != nil {
		return result{}, err
	}
	if len(in.IDs) == 0 || len(in.IDs) > checksListed {
		return result{}, fmt.Errorf("%w: \"article_ids\" holds 1 to %d ids", errBadArguments, checksListed)
	}
	s.evidence.check()
	articles := make([]models.Article, 0, len(in.IDs))
	for _, id := range in.IDs {
		a, err := e.articleToCheck(ctx, s, id)
		if err != nil {
			return result{}, err
		}
		articles = append(articles, a)
	}
	if s.outside {
		text := checkTask(s, articles[0])
		if len(articles) > 1 {
			text += "\n\nWhen this one is recorded, call check_articles with the next article."
		}
		step := Step{Tool: "check_articles", Summary: "Read what to check in " + articles[0].Title}
		return result{text: text, step: step}, nil
	}
	return e.runCheckers(ctx, s, articles)
}

/*
checkerTools are what checking an article takes. Anything else on offer
costs every call of the checker and leads it astray.
*/
func checkerTools() []string {
	return []string{"github_search_code", "github_read_file", "search_knowledge", toolRecordChecks}
}

/*
recorded reports whether the session is a checker that recorded its
article, which is all it has to do.
*/
func (s *session) recorded() bool {
	if s.sub == nil || s.sub.checks == nil {
		return false
	}
	_, ok := s.evidence.verdictOf(*s.sub.checks)
	return ok
}

/*
checkTask is what a checker is asked about one article.
*/
func checkTask(s *session, a models.Article) string {
	code := "You have no code to read here, so use what search_knowledge finds."
	if repos := s.repoNames(); len(repos) > 0 {
		code = "The code to read: " + strings.Join(repos, ", ") + "."
	}
	return prompts.Task(taskCheckArticle, prompts.Vars{
		"title": a.Title, "id": models.PublicID(models.PrefixArticle, a.ID), "code": code,
		"statements": numbered(statementsOf(a.BodyMarkdown)), "body": truncate(a.BodyMarkdown, 20000),
	})
}

/*
runCheckers starts a checker for each article and waits for them all.
*/
func (e *Engine) runCheckers(ctx context.Context, s *session, articles []models.Article) (result, error) {
	checkers := make([]*session, 0, len(articles))
	for _, a := range articles {
		task := subagentTask{Title: "Check " + a.Title, Task: checkTask(s, a), checks: &a.ID}
		sub, err := e.openSubagent(ctx, s, task)
		if err != nil {
			return result{}, err
		}
		checkers = append(checkers, sub)
	}
	var wg sync.WaitGroup
	places := make(chan struct{}, checkersAtOnce)
	for _, sub := range checkers {
		wg.Go(func() {
			places <- struct{}{}
			defer func() { <-places }()
			e.workSubagent(ctx, sub)
			e.settle(ctx, sub)
		})
	}
	wg.Wait()
	for _, sub := range checkers {
		s.tainted = s.tainted || sub.tainted
		s.routine.addCost(sub.tally.cost)
	}
	text, checked := s.checkersFound(articles)
	if checked == 0 && ctx.Err() != nil {
		return result{}, errors.Join(errBadArguments, ctx.Err())
	}
	summary := fmt.Sprintf("Checked %d of %d articles", checked, len(articles))
	return result{text: text, step: Step{Tool: "check_articles", Summary: summary}}, nil
}

/*
settle records what a checker answered when it stopped before its
answers were complete, so they are not lost.
*/
func (e *Engine) settle(ctx context.Context, sub *session) {
	if sub.recorded() || !sub.evidence.settling(*sub.sub.checks) {
		return
	}
	args, err := json.Marshal(map[string]any{
		"article_id": models.PublicID(models.PrefixArticle, *sub.sub.checks), "answers": []answer{},
	})
	if err == nil {
		_, err = e.recordArticleChecks(ctx, sub, args)
	}
	unsaved(ctx, "article_check_settle_failed", err)
}

/*
checkersFound is what the checkers recorded, and how many articles they
finished.
*/
func (s *session) checkersFound(articles []models.Article) (string, int) {
	var b strings.Builder
	checked := 0
	for _, a := range articles {
		v, ok := s.evidence.verdictOf(a.ID)
		if !ok {
			fmt.Fprintf(&b, "“%s” was not finished. Say so in your message: it is still due.\n\n", a.Title)
			continue
		}
		checked++
		b.WriteString(v.told(a) + "\n")
	}
	b.WriteString("Everything is recorded. Now suggest a fix for every statement that is wrong, all in one call of " +
		"propose_article_edits, with the proof above.")
	if len(s.repoNames()) == 0 {
		b.WriteString("\nThere was no code to check against. Tell the teammate that Operator can compare articles " +
			"with their code once an admin picks the repository in a routine, such as “Fact-check articles”.")
	}
	return b.String(), checked
}
