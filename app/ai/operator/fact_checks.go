/*
|--------------------------------------------------------------------------
| Fact Checks
|--------------------------------------------------------------------------
|
| Checking every article in one run would cost a lot and rush each one,
| so a run asks which are due and checks a few. An article is due when
| it was never checked, when its last check is a month old, or a day
| after its text changed. What came of each check is kept with the
| article: every fact with the words that prove it, looked up here, and
| what nobody could check, so a person knows where to look themselves.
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
When an article is due a check, and how many a run is given and may
record.
*/
const (
	checkEvery        = 30 * 24 * time.Hour
	checkChangedAfter = 24 * time.Hour
	checksListed      = 10
	checksMost        = 20
	factsMost         = 40
	factKept          = 300
)

/*
What came of a check: every fact checked is right, at least one is
wrong, or nothing the run read could tell.
*/
const (
	CheckRight  = "right"
	CheckWrong  = "wrong"
	CheckUnsure = "unsure"
)

const recordChecksSchema = `{"type":"object","required":["checks"],"properties":{"checks":{"type":"array",
"minItems":1,"maxItems":20,"items":{"type":"object","required":["article_id","result"],"properties":{
"article_id":{"type":"string","description":"The article's id (art_...)."},
"result":{"type":"string","enum":["right","wrong","unsure"],"description":"right when every fact you could ` +
	`check holds, wrong when at least one does not, unsure when you could check none."},
"facts":{"type":"array","maxItems":40,"description":"The facts that hold.","items":{"type":"object",
"required":["fact","quote"],"properties":{"fact":{"type":"string","description":"The fact in a few words, ` +
	`like 'exports expire after 7 days'."},"quote":{"type":"string","description":"The line that shows it, copied ` +
	`letter for letter from something you read in this run other than this article."}}}},
"could_not_check":{"type":"array","maxItems":40,"items":{"type":"string"},"description":"Facts nothing you ` +
	`read could show, each in a few words."}}}}}}`

/*
checkedFact is a fact that holds, and the words that show it.
*/
type checkedFact struct {
	Fact string `json:"fact"`
	Proof
}

/*
articleCheck is one check as the model sends it.
*/
type articleCheck struct {
	ArticleID string `json:"article_id"`
	Result    string `json:"result"`
	Facts     []struct {
		Fact  string `json:"fact"`
		Quote string `json:"quote"`
	} `json:"facts"`
	Unchecked []string `json:"could_not_check"`
}

/*
factCheckTools are the tools that say which articles are due a check and
keep what came of one.
*/
func (e *Engine) factCheckTools() []tool {
	return []tool{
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
				Name: "record_article_checks",
				Description: "Record that you checked articles' facts, so they are not due again for a month. Call " +
					"it once, with every article you checked, right or wrong. Each fact's quote is looked up in what " +
					"you read; one that is not there counts as not checked.",
				Schema: schema(recordChecksSchema),
			}, handle: e.recordArticleChecks, mainOnly: true, alone: true, group: RoutineGroupKnowledge,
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
recordArticleChecks keeps what came of each check.
*/
func (e *Engine) recordArticleChecks(ctx context.Context, s *session, args json.RawMessage) (result, error) {
	var in struct {
		Checks []articleCheck `json:"checks"`
	}
	if err := decode(args, &in); err != nil {
		return result{}, err
	}
	if len(in.Checks) == 0 || len(in.Checks) > checksMost {
		return result{}, fmt.Errorf("%w: \"checks\" holds 1 to %d entries", errBadArguments, checksMost)
	}
	kept := make([]models.CreateArticleCheckParams, 0, len(in.Checks))
	var notes []string
	for _, c := range in.Checks {
		row, note, err := e.checkRow(ctx, s, c)
		if err != nil {
			return result{}, err
		}
		kept = append(kept, row)
		notes = append(notes, note...)
	}
	step := Step{Tool: "record_article_checks", Summary: fmt.Sprintf("Recorded the check of %d articles", len(kept))}
	text := "Recorded."
	switch {
	case s.routine != nil && s.routine.dryRun:
		text, step.Summary = "Noted for this dry run only, which keeps nothing. Carry on as if it was recorded.",
			fmt.Sprintf("Would record the check of %d articles (dry run)", len(kept))
	case !s.m.Can("articles:write"):
		text, step.Summary = "Not recorded: this teammate may read articles and not change them. Tell them what you "+
			"found.", "Checked without recording"
	default:
		if err := e.keepChecks(ctx, kept); err != nil {
			return result{}, err
		}
	}
	return result{text: strings.Join(append([]string{text}, notes...), "\n"), step: step}, nil
}

/*
checkRow is a check as it is kept. A fact whose quote stands nowhere is
moved to what could not be checked, and a check left with nothing proven
is unsure, whatever the model called it.
*/
func (e *Engine) checkRow(
	ctx context.Context, s *session, c articleCheck,
) (models.CreateArticleCheckParams, []string, error) {
	var row models.CreateArticleCheckParams
	id, err := e.publicID(c.ArticleID, models.PrefixArticle)
	if err != nil {
		return row, nil, fmt.Errorf("%w: there is no article %q", errBadArguments, c.ArticleID)
	}
	a, err := e.Services.Articles.Show(ctx, s.m, id)
	if errors.Is(err, exceptions.ErrNotFound) {
		return row, nil, fmt.Errorf("%w: there is no article %q", errBadArguments, c.ArticleID)
	}
	if err != nil {
		return row, nil, err
	}
	facts, unchecked, notes := []checkedFact{}, []string{}, []string(nil)
	for _, u := range c.Unchecked[:min(len(c.Unchecked), factsMost)] {
		unchecked = append(unchecked, truncate(strings.TrimSpace(u), factKept))
	}
	for _, f := range c.Facts[:min(len(c.Facts), factsMost)] {
		fact := truncate(strings.TrimSpace(f.Fact), factKept)
		proof, err := s.provenBy([]string{f.Quote}, id)
		if err != nil {
			unchecked = append(unchecked, fact)
			notes = append(notes, fmt.Sprintf("“%s” in “%s” counts as not checked: its quote is not in anything "+
				"you read.", fact, a.Title))
			continue
		}
		facts = append(facts, checkedFact{Fact: fact, Proof: proof[0]})
	}
	if c.Result != CheckWrong && len(facts) == 0 {
		c.Result = CheckUnsure
	}
	if c.Result != CheckRight && c.Result != CheckWrong && c.Result != CheckUnsure {
		return row, nil, fmt.Errorf("%w: \"result\" is right, wrong or unsure", errBadArguments)
	}
	row = models.CreateArticleCheckParams{
		WorkspaceID: s.m.Workspace.ID, ArticleID: id, AiRunID: runOf(s), Result: c.Result, Now: e.Clock.Now(),
	}
	if row.Facts, err = json.Marshal(facts); err != nil {
		return row, nil, fmt.Errorf("encode facts: %w", err)
	}
	if row.Unchecked, err = json.Marshal(unchecked); err != nil {
		return row, nil, fmt.Errorf("encode unchecked facts: %w", err)
	}
	return row, notes, nil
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
keepChecks stores the checks and notes each on its article.
*/
func (e *Engine) keepChecks(ctx context.Context, rows []models.CreateArticleCheckParams) error {
	err := e.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		q := models.New(tx)
		for _, r := range rows {
			if err := q.CreateArticleCheck(ctx, r); err != nil {
				return err
			}
			err := q.SetArticleFactCheck(ctx, models.SetArticleFactCheckParams{
				WorkspaceID: r.WorkspaceID, ID: r.ArticleID, Now: r.Now, Result: r.Result,
			})
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("keep article checks: %w", err)
	}
	return nil
}
