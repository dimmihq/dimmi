/*
|--------------------------------------------------------------------------
| Fact Checks
|--------------------------------------------------------------------------
|
| Checking every article in one run would cost a lot and rush each one,
| so a run asks which are due and checks a few. An article is due when
| it was never checked, when its last check is a month old, or a day
| after its text changed. Each statement of an article is answered on its
| own: it holds, it is wrong, or nothing shows it. An answer counts only
| with the words that prove it, looked up here, and the numbers in those
| words must be the article's. What nobody could check is kept too, so a
| person knows where to look themselves.
|
*/

package operator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/models"
)

/*
When an article is due a check, how many a run is given, and how much of
a statement is kept.
*/
const (
	checkEvery        = 30 * 24 * time.Hour
	checkChangedAfter = 24 * time.Hour
	checksListed      = 10
	checksMost        = 20
	factKept          = 300
)

/*
What came of a check: at least one statement is wrong, what could be
checked is right and is at least half of it, or too little could be.
*/
const (
	CheckRight  = "right"
	CheckWrong  = "wrong"
	CheckUnsure = "unsure"
)

/*
What a statement turned out to be.
*/
const (
	statementHolds    = "holds"
	statementWrong    = "wrong"
	statementNotShown = "not_shown"
)

const recordChecksSchema = `{"type":"object","required":["article_id","answers"],"properties":{
"article_id":{"type":"string","description":"The article's id (art_...)."},
"answers":{"type":"array","minItems":1,"maxItems":40,"description":"One answer for every numbered statement.",
"items":{"type":"object","required":["statement","answer"],"properties":{
"statement":{"type":"integer","description":"The statement's number."},
"answer":{"type":"string","enum":["holds","wrong","not_shown"]},
"proof":{"type":"array","maxItems":5,"items":{"type":"string"},"description":"For holds and wrong: the lines ` +
	`that show it, each copied letter for letter from something you read in this run other than this article. ` +
	`They give every number of a statement that holds."},
"should_say":{"type":"string","description":"For wrong: the statement as it should be, with the fewest words ` +
	`changed."}}}}}}`

/*
checkedFact is a fact that holds, and the words that show it.
*/
type checkedFact struct {
	Fact string `json:"fact"`
	Proof
}

/*
answer is what the model found about one statement.
*/
type answer struct {
	Statement int    `json:"statement"`
	Answer    string `json:"answer"`
	Proof     quotes `json:"proof"`
	ShouldSay string `json:"should_say"`
}

/*
toolRecordChecks is the tool a checker closes its work with.
*/
const toolRecordChecks = "record_article_checks"

/*
factCheckTools are the tools that say which articles are due a check and
keep what came of one.
*/
func (e *Engine) factCheckTools() []tool {
	return []tool{
		{
			spec: contracts.ToolSpec{
				Name: "check_articles",
				Description: "Check every fact of up to 10 help articles. One checker works on each article " +
					"at the same time, records what it found, and you get what is wrong, with its proof.",
				Schema: schema(`{"type":"object","required":["article_ids"],"properties":{"article_ids":{` +
					`"type":"array","minItems":1,"maxItems":10,"items":{"type":"string"},` +
					`"description":"The articles' ids (art_...)."}}}`),
			}, handle: e.checkArticles, mainOnly: true, alone: true, group: RoutineGroupKnowledge,
		},
		{
			spec: contracts.ToolSpec{
				Name: "list_articles_to_check",
				Description: "List the published help articles whose facts are due a check, the one checked longest " +
					"ago first. An article is due when it was never checked, a month after its last check, or a day " +
					"after its text changed.",
				Schema: schema(`{"type":"object","properties":{"limit":{"type":"integer","minimum":1,"maximum":20,` +
					`"description":"How many to list; 10 by default."}}}`),
			}, handle: e.listArticlesToCheck, mainOnly: true, group: RoutineGroupKnowledge,
		},
		{
			spec: contracts.ToolSpec{
				Name: toolRecordChecks,
				Description: "Record what you found for one article: an answer for every statement check_articles " +
					"numbered. The article is then not due again for a month. Each proof is looked up in what you " +
					"read; one that is not there counts as not checked.",
				Schema: schema(recordChecksSchema),
			}, handle: e.recordArticleChecks, alone: true, group: RoutineGroupKnowledge,
		},
	}
}

/*
listArticlesToCheck lists the articles due a check.
*/
func (e *Engine) listArticlesToCheck(ctx context.Context, s *session, args json.RawMessage) (result, error) {
	var in struct {
		Limit int32 `json:"limit"`
	}
	if err := decode(args, &in); err != nil {
		return result{}, err
	}
	if !s.m.Can("articles:read") {
		return result{}, exceptions.ErrForbidden
	}
	if in.Limit <= 0 {
		in.Limit = checksListed
	}
	rows, counts, err := e.dueChecks(ctx, s, min(in.Limit, checksMost))
	if err != nil {
		return result{}, err
	}
	var b strings.Builder
	for _, a := range rows {
		checked := "never checked"
		if a.FactCheckedAt != nil {
			checked = "last checked " + a.FactCheckedAt.UTC().Format(time.DateOnly)
		}
		fmt.Fprintf(&b, "- %s · %d words · %s (id %s)\n", a.Title, a.WordCount, checked,
			models.PublicID(models.PrefixArticle, a.ID))
	}
	fmt.Fprintf(&b, "%d of %d published articles are due a check.", counts.Due, counts.Published)
	if repos := s.repoNames(); len(repos) > 0 {
		fmt.Fprintf(&b, " Code you may read: %s.", strings.Join(repos, ", "))
	} else {
		b.WriteString(" You have no code to read here.")
	}
	summary := fmt.Sprintf("Found %d articles due a fact check", counts.Due)
	return result{text: b.String(), step: Step{Tool: "list_articles_to_check", Summary: summary}}, nil
}

/*
dueChecks finds the articles due a check, and counts them all.
*/
func (e *Engine) dueChecks(
	ctx context.Context, s *session, limit int32,
) ([]models.Article, models.CountArticlesToCheckRow, error) {
	var rows []models.Article
	var counts models.CountArticlesToCheckRow
	monthAgo, dayAgo := e.Clock.Now().Add(-checkEvery), e.Clock.Now().Add(-checkChangedAfter)
	err := e.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		var err error
		counts, err = models.New(tx).CountArticlesToCheck(ctx, models.CountArticlesToCheckParams{
			WorkspaceID: s.m.Workspace.ID, CheckedBefore: monthAgo, ChangedBefore: dayAgo,
		})
		if err != nil {
			return err
		}
		rows, err = models.New(tx).ListArticlesToCheck(ctx, models.ListArticlesToCheckParams{
			WorkspaceID: s.m.Workspace.ID, CheckedBefore: monthAgo, ChangedBefore: dayAgo, RowLimit: limit,
		})
		return err
	})
	if err != nil {
		return nil, counts, fmt.Errorf("list articles to check: %w", err)
	}
	return rows, counts, nil
}

/*
recordArticleChecks keeps what came of one article's check. Answers that
are missing or that their proof does not carry are sent back.
*/
func (e *Engine) recordArticleChecks(ctx context.Context, s *session, args json.RawMessage) (result, error) {
	var in struct {
		ArticleID string   `json:"article_id"`
		Answers   []answer `json:"answers"`
	}
	if err := decode(args, &in); err != nil {
		return result{}, err
	}
	a, err := e.articleToCheck(ctx, s, in.ArticleID)
	if err != nil {
		return result{}, err
	}
	if _, done := s.evidence.verdictOf(a.ID); done {
		return result{
			text: "This article's check is recorded already. End with one sentence.",
			step: Step{Tool: "record_article_checks", Summary: "Checked the article " + a.Title},
		}, nil
	}
	v, problems := s.verdictOn(a, s.evidence.answered(a.ID, in.Answers))
	if len(problems) > 0 && s.evidence.sendBack(a.ID) {
		return result{}, fmt.Errorf("%w: not recorded yet. %s\nLook again where you can, then send the answers "+
			"for these statements. The others are kept. What stays open counts as not checked", errBadArguments,
			strings.Join(problems, "\n"))
	}
	v = e.lookAgain(ctx, s, a, v)
	step := Step{Tool: "record_article_checks", Summary: "Checked the article " + a.Title}
	text := "Recorded."
	switch {
	case s.routine != nil && s.routine.dryRun:
		text, step.Summary = "Noted for this dry run only, which keeps nothing. Carry on as if it was recorded.",
			step.Summary+" (dry run)"
	case !s.m.Can("articles:write"):
		text, step.Summary = "Not recorded: this teammate may read articles and not change them. Tell them what you "+
			"found.", "Checked without recording"
	default:
		if err := e.keepCheck(ctx, s, a.ID, v); err != nil {
			return result{}, err
		}
	}
	s.evidence.checked(a.ID, v)
	return result{text: text + "\n" + v.told(a), step: step}, nil
}

/*
articleToCheck is the article an id names.
*/
func (e *Engine) articleToCheck(ctx context.Context, s *session, public string) (models.Article, error) {
	none := fmt.Errorf("%w: there is no article %q", errBadArguments, public)
	id, err := e.publicID(public, models.PrefixArticle)
	if err != nil {
		return models.Article{}, none
	}
	a, err := e.Services.Articles.Show(ctx, s.m, id)
	if errors.Is(err, exceptions.ErrNotFound) {
		return a, none
	}
	return a, err
}

/*
runOf is the run a session records on, nil when it has none.
*/
func runOf(s *session) *ids.UUID {
	if s.run.ID == (ids.UUID{}) {
		return nil
	}
	return &s.run.ID
}

/*
keepCheck stores a check and notes it on its article.
*/
func (e *Engine) keepCheck(ctx context.Context, s *session, article ids.UUID, v verdict) error {
	facts, err := json.Marshal(v.holds)
	if err != nil {
		return fmt.Errorf("encode facts: %w", err)
	}
	unchecked, err := json.Marshal(v.notShown)
	if err != nil {
		return fmt.Errorf("encode unchecked facts: %w", err)
	}
	now := e.Clock.Now()
	err = e.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		q := models.New(tx)
		err := q.CreateArticleCheck(ctx, models.CreateArticleCheckParams{
			WorkspaceID: s.m.Workspace.ID, ArticleID: article, AiRunID: runOf(s), Result: v.result(),
			Facts: facts, Unchecked: unchecked, Now: now,
		})
		if err != nil {
			return err
		}
		return q.SetArticleFactCheck(ctx, models.SetArticleFactCheckParams{
			WorkspaceID: s.m.Workspace.ID, ID: article, Now: now, Result: v.result(),
		})
	})
	if err != nil {
		return fmt.Errorf("keep article check: %w", err)
	}
	return nil
}
