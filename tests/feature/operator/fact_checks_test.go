package operator_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/testkit"

	"github.com/dimmihq/dimmi/app/ai/operator"
)

/*
published writes an article and publishes it.
*/
func (k *desk) published(title, body string) string {
	hc := k.d.Owner.GetJSON("/api/v1/help-centers").AssertOK().String("data.0.id")
	article := k.d.Owner.PostJSON("/api/v1/help-centers/"+hc+"/articles", testkit.JSON{
		"title": title, "body_markdown": body,
	}).AssertCreated().String("data.id")
	k.d.Owner.PostJSON("/api/v1/articles/"+article+"/publications", testkit.JSON{}).AssertOK()
	return article
}

/*
shorterWindow is a fix from 14 days to 7, with the lines that prove it.
*/
func shorterWindow(article string, proof ...string) map[string]any {
	return map[string]any{"fixes": []map[string]any{{
		"article_id": article, "edits": []map[string]any{{"find": "14 days", "replace": "7 days"}}, "proof": proof,
		"suggestion_title": "Correct the export window", "reason": "The product keeps exports for 7 days.",
	}}}
}

const readFactCheck = "fact_check_articles"

func TestOperatorFactChecks(t *testing.T) {
	t.Parallel()

	t.Run("a routine fixes only what it can prove, and records the check", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		article := k.published("Exports", "Exports expire after 14 days. Exports are CSV files.")
		gh := &fakeGitHub{code: packed(t, map[string]string{
			"src/export.ts": "const exportFormat = 'csv';\nconst exportExpiryDays = 7;\n",
		})}
		routine := k.docsRoutine(k.github(gh), nil, nil)
		k.llm.Script(
			tools(call("get_skill_by_name", map[string]any{"skill_name": readFactCheck})),
			tools(call("list_articles_to_check", map[string]any{})),
			tools(call("get_article_by_id", map[string]any{"article_id": article})),
			tools(call("github_read_file", map[string]any{"repository": "acme/app", "path": "src/export.ts"})),
			tools(call("propose_article_edits", shorterWindow(article))),
			tools(call("propose_article_edits", shorterWindow(article, "exports live for 7 days"))),
			tools(call("propose_article_edits", shorterWindow(article, "Exports expire after 14 days"))),
			tools(call("propose_article_edits", shorterWindow(article, "const exportExpiryDays = 7;"))),
			tools(call("record_article_checks", map[string]any{"checks": []map[string]any{{
				"article_id": article, "result": "wrong",
				"facts": []map[string]any{
					{"fact": "exports are CSV", "quote": "const exportFormat = 'csv';"},
					{"fact": "exports hold every contact", "quote": "all contacts are exported"},
				},
				"could_not_check": []string{"who gets the email"},
			}}})),
			tools(call("list_articles_to_check", map[string]any{})),
			reply("One article was wrong."),
		)

		k.runRoutine(routine, false).AssertJSONPath("data.status", "completed")

		assert.Contains(t, k.lastResult(2), article)
		assert.Contains(t, k.lastResult(2), "1 of 1 published articles are due a check. Code you may read: acme/app.")
		assert.Contains(t, k.lastResult(5), `"proof" is missing`)
		assert.Contains(t, k.lastResult(6), "nothing you read in this run")
		assert.Contains(t, k.lastResult(7), "nothing you read in this run", "an article does not prove itself")
		assert.Contains(t, k.lastResult(9), "“exports hold every contact” in “Exports” counts as not checked")
		assert.Contains(t, k.lastResult(10), "0 of 1 published articles are due a check")
		made := k.d.Owner.GetJSON("/api/v1/operator/changesets?filter[routine]=" + routine).AssertOK()
		id := made.String("data.0.id")
		require.NotEmpty(t, id)
		made.AssertJSONPath("data.0.operations.0.proof.0.quote", "const exportExpiryDays = 7;").
			AssertJSONPath("data.0.operations.0.proof.0.source", "src/export.ts in acme/app")
		k.d.Owner.GetJSON("/api/v1/articles/"+article).AssertOK().
			AssertJSONPath("data.fact_check.result", "wrong").
			AssertJSONPath("data.fact_check.outdated", false)
		assert.Equal(t, 1, k.count(`SELECT count(*) FROM article_checks
			WHERE jsonb_array_length(facts) = 1 AND jsonb_array_length(unchecked) = 2 AND ai_run_id IS NOT NULL`))

		k.d.Owner.PostJSON("/api/v1/operator/changesets/"+id+"/applications", testkit.JSON{}).AssertOK()
		k.d.Owner.GetJSON("/api/v1/articles/"+article).AssertJSONPath("data.fact_check.outdated", true)
	})

	t.Run("a dry run keeps nothing", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		article := k.published("Exports", "Exports are CSV files.")
		routine := k.routine(testkit.JSON{"template_key": operator.TemplateFactCheck})
		k.llm.Script(
			tools(call("record_article_checks", map[string]any{"checks": []map[string]any{{
				"article_id": article, "result": "right",
			}}})),
			reply("All right."),
		)

		k.runRoutine(routine, true)

		assert.Contains(t, k.lastResult(1), "dry run")
		assert.Equal(t, 0, k.count(`SELECT count(*) FROM article_checks`))
		k.d.Owner.GetJSON("/api/v1/articles/"+article).AssertJSONPath("data.fact_check", nil)
	})

	t.Run("a check that proves nothing is unsure, whatever it is called", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		article := k.published("Exports", "Exports are CSV files.")
		k.llm.Script(
			tools(call("record_article_checks", map[string]any{"checks": []map[string]any{{
				"article_id": article, "result": "right", "facts": []map[string]any{
					{"fact": "exports are CSV", "quote": "Exports are CSV files."},
				},
			}}})),
			reply("Could not tell."),
		)

		k.ask(k.thread(""), "Fact-check the exports article").AssertOK()

		k.d.Owner.GetJSON("/api/v1/articles/"+article).AssertJSONPath("data.fact_check.result", "unsure")
	})
}

func TestOperatorCodeInAChat(t *testing.T) {
	t.Parallel()
	read := func(repo string) []any {
		return []any{map[string]any{"repository": repo, "path": "src/export.ts"}}
	}
	code := func(t *testing.T) *fakeGitHub {
		t.Helper()
		return &fakeGitHub{code: packed(t, map[string]string{"src/export.ts": "const exportExpiryDays = 7;\n"})}
	}

	t.Run("reads the repositories an admin picked for a routine, and no other", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		k.docsRoutine(k.github(code(t)), nil, nil)
		k.llm.Script(
			tools(call("github_read_file", read("acme/app")[0])),
			tools(call("github_read_file", read("acme/secret")[0])),
			reply("Exports last 7 days."),
		)

		k.ask(k.thread(""), "How long do exports last?").AssertOK()

		assert.Contains(t, k.lastResult(1), "const exportExpiryDays = 7;")
		assert.Contains(t, k.lastResult(2), "not a repository you may read here, which are acme/app")
	})

	t.Run("has no code to read without such a routine", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		k.github(code(t))
		k.llm.Script(tools(call("github_read_file", read("acme/app")[0])), reply("I cannot read code."))

		k.ask(k.thread(""), "How long do exports last?").AssertOK()

		assert.NotContains(t, k.lastResult(1), "exportExpiryDays")
	})
}
