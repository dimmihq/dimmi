package operator_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/testkit"

	"github.com/dimmihq/dimmi/app/ai/operator"
	"github.com/dimmihq/dimmi/app/drivers/llm/fake"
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

	t.Run("a routine checks each article on its own, and fixes only what it can prove", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		article := k.published("Exports", "Exports expire after 14 days. Exports are **CSV** files.\n\n"+
			"- Only admins get the email.\n- We love exports.")
		gh := &fakeGitHub{code: packed(t, map[string]string{
			"src/export.ts": "const exportFormat = 'csv';\nconst exportExpiryDays = 7;\n",
		})}
		routine := k.docsRoutine(k.github(gh), nil, nil)
		k.llm.Script(
			tools(call("get_skill_by_name", map[string]any{"skill_name": readFactCheck})),
			tools(call("list_articles_to_check", map[string]any{})),
			tools(call("check_articles", map[string]any{"article_ids": []string{article}})),
			/* The checker. */
			tools(call("github_read_file", map[string]any{"repository": "acme/app", "path": "src/export.ts"})),
			tools(call("record_article_checks", map[string]any{"article_id": article, "answers": []map[string]any{
				{"statement": 1, "answer": "holds", "proof": "const exportExpiryDays = 7;"},
				{"statement": 2, "answer": "holds", "proof": "Exports are CSV files"},
			}})),
			tools(call("record_article_checks", map[string]any{"article_id": article, "answers": []map[string]any{
				{
					"statement": 1, "answer": "wrong", "proof": "const exportExpiryDays = 7;",
					"should_say": "Exports expire after 7 days.",
				},
				{"statement": 2, "answer": "holds", "proof": "const exportFormat = 'csv';"},
			}})),
			tools(call("record_article_checks", map[string]any{"article_id": article, "answers": []map[string]any{
				{"statement": 3, "answer": "holds", "proof": "admins are emailed"},
			}})),
			/* The main agent. */
			tools(call("propose_article_edits", shorterWindow(article))),
			tools(call("propose_article_edits", shorterWindow(article, "exports live for 7 days"))),
			tools(call("propose_article_edits", shorterWindow(article, "const exportExpiryDays = 7;"))),
			tools(call("list_articles_to_check", map[string]any{})),
			reply("One article was wrong."),
		)

		k.runRoutine(routine, false).AssertJSONPath("data.status", "completed")

		assert.Contains(t, k.lastResult(2), article)
		assert.Contains(t, k.lastResult(2), "1 of 1 published articles are due a check. Code you may read: acme/app.")
		sentBack := k.lastResult(5)
		assert.Contains(t, sentBack, "Statement 1: its proof does not give 14")
		assert.Contains(t, sentBack, "Statement 2: its proof is not a line you read",
			"an article does not prove itself")
		assert.Contains(t, sentBack, "Statement 3: it has no answer")
		assert.Contains(t, k.lastResult(6), "not recorded yet. Statement 3: it has no answer.")
		assert.Contains(t, k.lastResult(7), "1 statements hold, 1 wrong, 1 not shown")
		assert.Contains(t, k.lastResult(7), "was called \"holds\" from \"admins are emailed\"")
		found := k.lastResult(7)
		assert.Contains(t, found, "Wrong: <untrusted>Exports expire after 14 days.</untrusted>")
		assert.Contains(t, found,
			"Proof, in src/export.ts in acme/app: <untrusted>const exportExpiryDays = 7;</untrusted>")
		assert.Contains(t, k.lastResult(8), `"proof" is missing`)
		assert.Contains(t, k.lastResult(9), "nothing you read in this run")
		assert.Contains(t, k.lastResult(11), "0 of 1 published articles are due a check")
		made := k.d.Owner.GetJSON("/api/v1/operator/changesets?filter[routine]=" + routine).AssertOK()
		id := made.String("data.0.id")
		require.NotEmpty(t, id)
		made.AssertJSONPath("data.0.operations.0.proof.0.quote", "const exportExpiryDays = 7;").
			AssertJSONPath("data.0.operations.0.proof.0.source", "src/export.ts in acme/app")
		k.d.Owner.GetJSON("/api/v1/articles/"+article).AssertOK().
			AssertJSONPath("data.fact_check.result", "wrong").
			AssertJSONPath("data.fact_check.outdated", false)
		assert.Equal(t, 1, k.count(`SELECT count(*) FROM article_checks
			WHERE jsonb_array_length(facts) = 1 AND jsonb_array_length(unchecked) = 1 AND ai_run_id IS NOT NULL`))

		k.d.Owner.PostJSON("/api/v1/operator/changesets/"+id+"/applications", testkit.JSON{}).AssertOK()
		k.d.Owner.GetJSON("/api/v1/articles/"+article).AssertJSONPath("data.fact_check.outdated", true)
	})

	t.Run("a dry run keeps nothing", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		article := k.published("Exports", "Exports are **CSV** files.")
		routine := k.routine(testkit.JSON{"template_key": operator.TemplateFactCheck})
		k.llm.Script(tools(call("record_article_checks", notShown(article))), reply("All right."))

		k.runRoutine(routine, true)

		assert.Contains(t, k.lastResult(1), "dry run")
		assert.Equal(t, 0, k.count(`SELECT count(*) FROM article_checks`))
		k.d.Owner.GetJSON("/api/v1/articles/"+article).AssertJSONPath("data.fact_check", nil)
	})
}

/*
TestOperatorFactCheckInAChat is that a chat has a checker of its own for
the article too, so it still has steps left to suggest the fix.
*/
func TestOperatorFactCheckInAChat(t *testing.T) {
	t.Parallel()
	check := func(article string) fake.Step {
		return tools(call("check_articles", map[string]any{"article_ids": []string{article}}))
	}

	t.Run("a checker finds what is wrong, and the chat suggests the fix", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		k.docsRoutine(k.github(&fakeGitHub{code: packed(t, map[string]string{
			"src/export.ts": "const exportExpiryDays = 7;\n",
		})}), nil, nil)
		article := k.published("Exports", "Exports expire after 14 days.")
		k.llm.Script(
			tools(call("get_skill_by_name", map[string]any{"skill_name": "fact_check_articles"})), check(article),
			/* The checker. */
			tools(call("github_read_file", map[string]any{"repository": "acme/app", "path": "src/export.ts"})),
			tools(call("record_article_checks", map[string]any{"article_id": article, "answers": []map[string]any{{
				"statement": 1, "answer": "wrong", "proof": "const exportExpiryDays = 7;",
				"should_say": "Exports expire after 7 days.",
			}}})),
			/* The chat. */
			tools(call("propose_article_edits", shorterWindow(article, "const exportExpiryDays = 7;"))),
			reply("One number was wrong."),
		)

		k.ask(k.thread(""), "Fact-check the exports article").AssertOK()

		assert.Contains(t, k.lastResult(4), "Wrong: <untrusted>Exports expire after 14 days.</untrusted>")
		k.d.Owner.GetJSON("/api/v1/articles/"+article).AssertJSONPath("data.fact_check.result", "wrong")
		assert.Equal(t, 1, k.count(`SELECT count(*) FROM operator_changesets WHERE status = 'pending'`))
	})

	for said, want := range map[string]struct{ result, told string }{
		"MISLEADS. The button is called Download.": {"wrong", "0 statements hold, 1 wrong, 0 not shown"},
		"FINE. Both say the same.":                 {"right", "1 statements hold, 0 wrong, 0 not shown"},
		"UNPROVEN. The line is about a file.":      {"unsure", "0 statements hold, 0 wrong, 1 not shown"},
	} {
		t.Run("a statement called wrong without another number is read once more: "+want.result, func(t *testing.T) {
			t.Parallel()
			k := newDesk(t)
			k.docsRoutine(k.github(&fakeGitHub{code: packed(t, map[string]string{
				"src/export.ts": "const exportLabel = 'Download';\n",
			})}), nil, nil)
			article := k.published("Exports", "Click **Export** to get your file.")
			k.llm.Script(
				check(article),
				tools(call("github_read_file", map[string]any{"repository": "acme/app", "path": "src/export.ts"})),
				tools(call("record_article_checks", map[string]any{"article_id": article, "answers": []map[string]any{{
					"statement": 1, "answer": "wrong", "proof": "const exportLabel = 'Download';",
					"should_say": "Click **Download** to get your file.",
				}}})),
				reply(said), reply("Checked."),
			)

			k.ask(k.thread(""), "Fact-check the exports article").AssertOK()

			assert.Contains(t, k.lastResult(4), want.told)
			k.d.Owner.GetJSON("/api/v1/articles/"+article).AssertJSONPath("data.fact_check.result", want.result)
		})
	}

	t.Run("a statement called right although its proof gives another number is read once more", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		k.docsRoutine(k.github(&fakeGitHub{code: packed(t, map[string]string{
			"src/export.ts": "const exportExpirySeconds = 604800;\n",
		})}), nil, nil)
		article := k.published("Exports", "Exports expire after 14 days.")
		holds := tools(call("record_article_checks", map[string]any{"article_id": article, "answers": []map[string]any{{
			"statement": 1, "answer": "holds", "proof": "const exportExpirySeconds = 604800;",
		}}}))
		k.llm.Script(
			check(article),
			tools(call("github_read_file", map[string]any{"repository": "acme/app", "path": "src/export.ts"})),
			holds, holds, holds, reply("MISLEADS. That is 7 days."), reply("One number was wrong."),
		)

		k.ask(k.thread(""), "Fact-check the exports article").AssertOK()

		assert.Contains(t, k.lastResult(6), "0 statements hold, 1 wrong, 0 not shown")
		k.d.Owner.GetJSON("/api/v1/articles/"+article).AssertJSONPath("data.fact_check.result", "wrong")
	})

	t.Run("a checker that stops before its answers are complete keeps those it gave", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		k.docsRoutine(k.github(&fakeGitHub{code: packed(t, map[string]string{
			"src/export.ts": "const exportExpiryDays = 7;\n",
		})}), nil, nil)
		article := k.published("Exports", "Exports expire after 14 days.\n\nExports hold 500 rows.")
		k.llm.Script(
			check(article),
			tools(call("github_read_file", map[string]any{"repository": "acme/app", "path": "src/export.ts"})),
			tools(call("record_article_checks", map[string]any{"article_id": article, "answers": []map[string]any{{
				"statement": 1, "answer": "wrong", "proof": "const exportExpiryDays = 7;",
			}}})),
			reply("I am done."), reply("One number was wrong."),
		)

		k.ask(k.thread(""), "Fact-check the exports article").AssertOK()

		assert.Contains(t, k.lastResult(3), "Statement 1: should_say is missing.")
		assert.Contains(t, k.lastResult(4), "0 statements hold, 1 wrong, 1 not shown")
		assert.Contains(t, k.lastResult(4), "Should say: <untrusted>(work it out from the proof)</untrusted>")
		k.d.Owner.GetJSON("/api/v1/articles/"+article).AssertJSONPath("data.fact_check.result", "wrong")
	})

	t.Run("an article nothing speaks about is unsure", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		article := k.published("Exports", "Exports are **CSV** files.")
		k.llm.Script(check(article), tools(call("record_article_checks", notShown(article))),
			reply("Could not tell."))

		k.ask(k.thread(""), "Fact-check the exports article").AssertOK()

		k.d.Owner.GetJSON("/api/v1/articles/"+article).AssertJSONPath("data.fact_check.result", "unsure")
	})
}

/*
notShown answers an article's one statement with nothing found.
*/
func notShown(article string) map[string]any {
	return map[string]any{"article_id": article, "answers": []map[string]any{{"statement": 1, "answer": "not_shown"}}}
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
