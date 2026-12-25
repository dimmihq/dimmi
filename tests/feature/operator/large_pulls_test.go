package operator_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/httpclient"
	"github.com/dimmihq/dimmi/framework/httpclient/httpclienttest"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/testkit"

	"github.com/dimmihq/dimmi/app/ai/operator"
	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/drivers/llm/fake"
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/managers"
	"github.com/dimmihq/dimmi/app/models"
)

/*
manyFiles is a pull request of that many source files and tests, whose
last source file changes a limit customers meet.
*/
func manyFiles(count int) []operator.PullFile {
	var out []operator.PullFile
	for i := range count {
		out = append(out,
			operator.PullFile{
				Name: fmt.Sprintf("src/part%03d/code.ts", i), Status: "modified", Additions: 40, Deletions: 40,
				Patch: strings.Repeat("-const before = work()\n+const after = work()\n", 80),
			},
			operator.PullFile{
				Name: fmt.Sprintf("src/part%03d/code.test.ts", i), Status: "modified", Additions: 1,
				Patch: "+never read",
			})
	}
	return append(out, operator.PullFile{
		Name: "src/zz/exports.ts", Status: "modified", Additions: 1, Deletions: 1,
		Patch: "-export const LIMIT = 10_000\n+export const LIMIT = 50_000",
	}, operator.PullFile{Name: "src/zz/words.json", Status: "modified", Additions: 9000, Deletions: 1})
}

/*
partReader answers the model that reads one part of a large pull
request, and leaves every other call to the script.
*/
type partReader struct {
	*fake.LLM
	answer func(changes string) fake.Step
	/* Answers whoever reads one article against the changes. */
	match func(article string) fake.Step

	mu    sync.Mutex
	parts []string
}

func (p *partReader) Stream(ctx context.Context, req contracts.ChatRequest) (contracts.ChatStream, error) {
	system, changes := req.System[0].Text, req.Messages[0].Parts[0].Text
	if strings.HasPrefix(system, "You compare one help article") {
		return fake.New(p.Provider()).Script(p.match(changes)).Stream(ctx, req)
	}
	if !strings.HasPrefix(system, "You read part of a large change") {
		return p.LLM.Stream(ctx, req)
	}
	p.mu.Lock()
	p.parts = append(p.parts, changes)
	p.mu.Unlock()
	return fake.New(p.Provider()).Script(p.answer(changes)).Stream(ctx, req)
}

/*
readLarge runs the routine that keeps the docs in step over one large
pull request, and returns its readers and what the run read of it.
*/
func readLarge(t *testing.T, answer func(changes string) fake.Step) (*partReader, string, *testkit.Response) {
	t.Helper()
	k, reader, routine := largeDesk(t, answer)
	k.llm.Script(largeDiff(), reply("Nothing to change."))
	run := k.runRoutine(routine, true)
	return reader, k.lastResult(1), run
}

/*
largeDiff is the call that reads the large pull request.
*/
func largeDiff() fake.Step {
	return tools(call("github_get_pull_request_diff", map[string]any{
		"repository": "acme/app", "pull_request_number": 412,
	}))
}

/*
largeDesk is a workspace whose routine watches a repository with one
large pull request, and what answers for its readers.
*/
func largeDesk(t *testing.T, answer func(changes string) fake.Step) (*desk, *partReader, string) {
	t.Helper()
	k := newDesk(t)
	reader := &partReader{LLM: k.llm, answer: answer}
	k.d.TC.App.LLM.Extend(enums.AIProvider("fake"), func(
		context.Context, *managers.LLMManager, models.AiProviderKey, managers.Credentials, *httpclient.Client,
	) (contracts.LLM, error) {
		return reader, nil
	})
	gh := &fakeGitHub{pulls: []operator.Pull{exportLimit()}, files: manyFiles(120)}
	routine := k.docsRoutine(k.github(gh), nil, nil)
	return k, reader, routine
}

/*
TestOperatorLargePullRequests is that a pull request of hundreds of files
is read to its last file, and that what nobody read is named.
*/
func TestOperatorLargePullRequests(t *testing.T) {
	t.Parallel()

	t.Run("reads every file in parts and works from what they found", func(t *testing.T) {
		t.Parallel()
		reader, read, run := readLarge(t, func(changes string) fake.Step {
			if strings.Contains(changes, "src/zz/exports.ts") {
				return reply("- exports hold \"50,000\" rows, it was \"10,000\", on 777 plans (src/zz/exports.ts)")
			}
			return reply("Nothing customers would notice.")
		})

		all := strings.Join(reader.parts, "\n")
		assert.Greater(t, len(reader.parts), 5)
		for i := range 120 {
			assert.Equal(t, 1, strings.Count(all, fmt.Sprintf("src/part%03d/code.ts", i)))
		}
		assert.NotContains(t, all, "never read", "tests are left out")
		assert.Contains(t, read, "121 of its 242 files were read")
		assert.Contains(t, read, `exports hold "50,000" rows, it was "10,000"`)
		assert.Contains(t, read, "on (a number to look up) plans", "a number the part does not hold is not passed on")
		assert.Contains(t, read, "src/zz/words.json (too large for GitHub to show)")
		assert.NotContains(t, read, "FAILED")
		run.AssertJSONPath("data.status", "completed")
	})

	t.Run("asks once about the articles it read and suggested nothing for", func(t *testing.T) {
		t.Parallel()
		k, _, routine := largeDesk(t, func(string) fake.Step { return reply("Nothing customers would notice.") })
		exports, plans := k.published("Exports", "Exports expire after 14 days."), k.published("Plans", "Pro costs 10.")
		reads := func(article string) contracts.ToolCall {
			return call("get_article_by_id", map[string]any{"article_id": article})
		}
		rename := map[string]any{"fixes": []map[string]any{{
			"article_id": plans, "edits": []map[string]any{{"find": "Pro costs 10.", "replace": "Pro is 10."}},
			"suggestion_title": "Fix the Pro plan", "reason": "It changed.",
		}}}
		k.llm.Script(
			largeDiff(), tools(reads(exports), reads(plans)),
			tools(call("propose_article_edits", rename)), tools(call("propose_article_edits", rename)),
			reply("One suggestion."),
		)

		k.runRoutine(routine, true)

		assert.Contains(t, k.lastResult(3), "suggested nothing for them: the article “Exports”.")
		assert.NotContains(t, k.lastResult(4), "suggested nothing for them")
	})

	t.Run("a part that could not be read is named, to be read again", func(t *testing.T) {
		t.Parallel()
		_, read, _ := readLarge(t, func(changes string) fake.Step {
			if strings.Contains(changes, "src/part000/") {
				return fake.Step{Err: errors.New("the provider is down")}
			}
			return reply("Nothing customers would notice.")
		})

		assert.Contains(t, read, "FAILED")
		assert.Contains(t, read, "src/part000/code.ts")
		assert.Contains(t, read, "last_merged_at before it")
	})

	t.Run("a part with more to say than fits is read again in halves", func(t *testing.T) {
		t.Parallel()
		_, read, _ := readLarge(t, func(changes string) fake.Step {
			switch files := strings.Count(changes, "/code.ts ("); {
			case !strings.Contains(changes, "src/part000/"):
				return reply("Nothing customers would notice.")
			case files > 1:
				return fake.Step{Text: "- the first line\n- cut in the mid", Stop: contracts.StopReasonMaxTokens}
			}
			return fake.Step{Text: "- one whole line\n- cut again in the mid", Stop: contracts.StopReasonMaxTokens}
		})

		assert.Contains(t, read, "- one whole line")
		assert.NotContains(t, read, "in the mid")
		assert.NotContains(t, read, "the first line")
		assert.NotContains(t, read, "FAILED")
	})
}

/*
TestOperatorLargePullRequestArticles is that every article is held
against the whole list of changes, and that the run hears which are
affected, which are not and which could not be read.
*/
func TestOperatorLargePullRequestArticles(t *testing.T) {
	t.Parallel()
	k, reader, routine := largeDesk(t, func(changes string) fake.Step {
		if strings.Contains(changes, "src/zz/exports.ts") {
			return reply("- exports hold \"50,000\" rows (src/zz/exports.ts)")
		}
		return reply("Nothing customers would notice.")
	})
	exports := k.published("Exports", "Exports hold 10,000 rows.")
	plans := k.published("Plans", "Pro costs 10.")
	k.published("Seats", "Pro has 5 seats.")
	reader.match = func(text string) fake.Step {
		assert.Contains(t, text, `exports hold "50,000" rows`)
		switch {
		case strings.Contains(text, "“Exports”"):
			return reply("- \"Exports hold 10,000 rows.\" · now \"50,000\" (src/zz/exports.ts)")
		case strings.Contains(text, "“Seats”"):
			return fake.Step{Err: errors.New("the provider is down")}
		}
		return reply("Nothing in this article is affected.")
	}
	fix := func(article, find, replace string) fake.Step {
		return tools(call("propose_article_edits", map[string]any{"fixes": []map[string]any{{
			"article_id": article, "edits": []map[string]any{{"find": find, "replace": replace}},
			"suggestion_title": "Fix it", "reason": "It changed.",
		}}}))
	}
	k.llm.Script(
		largeDiff(), tools(call("get_article_by_id", map[string]any{"article_id": plans}),
			call("get_article_by_id", map[string]any{"article_id": exports})),
		fix(plans, "Pro costs 10.", "Pro is 10."), fix(exports, "Exports hold", "An export holds"),
		reply("Two suggestions."),
	)

	k.runRoutine(routine, true)

	read := k.lastResult(1)
	assert.Contains(t, k.lastResult(3), "Still open")
	assert.Contains(t, k.lastResult(3), "Exports hold 10,000 rows.")
	assert.NotContains(t, k.lastResult(4), "Still open")
	assert.Contains(t, read, "“Exports” (id "+exports+"):\n<untrusted>"+
		"- \"Exports hold 10,000 rows.\" · now \"50,000\"")
	assert.Contains(t, read, "not affected: “Plans”.")
	assert.Contains(t, read, "look at them yourself: “Seats”.")
}

/*
TestOperatorLargePullRequestCloses is that a run cannot mark a large pull
request as done, or answer, over an affected article without being asked,
and that what it still leaves out is named under its message.
*/
func TestOperatorLargePullRequestCloses(t *testing.T) {
	t.Parallel()
	k, reader, routine := largeDesk(t, func(string) fake.Step {
		return reply("- exports hold more (src/zz/exports.ts)")
	})
	exports := k.published("Exports", "Exports hold 10,000 rows.")
	k.published("Plans", "Pro exports 10,000 rows.")
	k.published("Seats", "A seat exports 10,000 rows.")
	reader.match = func(string) fake.Step { return reply("- \"10,000 rows\" · now more (src/zz/exports.ts)") }
	save := tools(call("save_routine_state", map[string]any{"state": map[string]any{"processed_prs": []int{412}}}))
	k.llm.Script(
		largeDiff(), save,
		tools(call("propose_article_edits", map[string]any{"fixes": []map[string]any{{
			"article_id": exports, "edits": []map[string]any{{"find": "Exports hold", "replace": "An export holds"}},
			"suggestion_title": "Fix it", "reason": "It changed.",
		}}})),
		save, save, reply("I fixed **Exports**."), reply("I fixed **Exports**. **Seats** needs nothing."),
	)

	run := k.runRoutine(routine, true)

	assert.Contains(t, k.lastResult(2), "also affects 3 article(s)")
	assert.Contains(t, k.lastResult(4), "also affects 2 article(s)", "it got further, so it is asked again")
	assert.Contains(t, k.lastResult(5), "Saved", "asked and unchanged, it may save")
	assert.Contains(t, k.lastResult(6), "Your message says nothing about these articles")
	message := k.d.Owner.GetJSON("/api/v1/operator/threads/" + run.String("data.thread_id")).AssertOK().String("data")
	assert.Contains(t, message, "Someone should check them: **Plans**.")
}

/*
TestOperatorLargePullRequestOnce is that a run which asks for the same
large pull request again gets the first answer, without any reader,
unless some of it could not be read.
*/
func TestOperatorLargePullRequestOnce(t *testing.T) {
	t.Parallel()
	again := func(t *testing.T, exports fake.Step) (*partReader, string) {
		t.Helper()
		k, reader, routine := largeDesk(t, func(changes string) fake.Step {
			if strings.Contains(changes, "src/zz/exports.ts") {
				return exports
			}
			return reply("Nothing customers would notice.")
		})
		k.llm.Script(largeDiff(), largeDiff(), reply("Nothing to change."))
		k.runRoutine(routine, true)
		return reader, k.lastResult(2)
	}

	t.Run("gives the first answer back", func(t *testing.T) {
		t.Parallel()
		reader, second := again(t, reply("- exports hold more (src/zz/exports.ts)"))

		assert.Equal(t, 1, strings.Count(strings.Join(reader.parts, "\n"), "src/part000/code.ts"))
		assert.Contains(t, second, "You read this pull request before in this run.")
		assert.Contains(t, second, "exports hold more")
	})

	t.Run("reads again what failed", func(t *testing.T) {
		t.Parallel()
		reader, second := again(t, fake.Step{Err: errors.New("the provider is down")})

		assert.Equal(t, 2, strings.Count(strings.Join(reader.parts, "\n"), "src/part000/code.ts"))
		assert.NotContains(t, second, "You read this pull request before")
	})
}

/*
TestOperatorCountsSuggestions is that the message says as many
suggestions as the run made, whatever the model counted.
*/
func TestOperatorCountsSuggestions(t *testing.T) {
	t.Parallel()
	k, _, routine := largeDesk(t, func(string) fake.Step { return reply("Nothing customers would notice.") })
	fix := func(title string) map[string]any {
		return map[string]any{
			"article_id": k.published(title, title+" hold 10 rows."),
			"edits":      []map[string]any{{"find": title + " hold", "replace": "The " + title + " hold"}},
			"reason":     "It changed.", "suggestion_title": "Fix " + title,
		}
	}
	k.llm.Script(
		tools(call("propose_article_edits", map[string]any{"fixes": []map[string]any{fix("Exports"), fix("Imports")}})),
		reply("I read 7 articles. I suggested edits to four help articles."),
	)

	run := k.runRoutine(routine, true)

	message := k.d.Owner.GetJSON("/api/v1/operator/threads/" + run.String("data.thread_id")).AssertOK().String("data")
	assert.Contains(t, message, "I read 7 articles. I suggested edits to two help articles")
}

/*
TestGitHubFilePages is that every page of a pull request's files is read.
*/
func TestGitHubFilePages(t *testing.T) {
	t.Parallel()

	client, err := httpclient.New(httpclient.Config{AllowFakes: true})
	require.NoError(t, err)
	fakes := httpclienttest.New(client).PreventStrayRequests()
	address := "GET https://api.github.com/repos/acme/app/pulls/412"
	page := func(from, count int) httpclient.Response {
		files := []map[string]any{}
		for i := range count {
			files = append(files, map[string]any{"filename": fmt.Sprintf("src/%d.ts", from+i), "status": "modified"})
		}
		body, _ := json.Marshal(files)
		return httpclient.Response{Status: 200, Body: body}
	}
	fakes.Stub(address, httpclient.Response{Status: 200, Body: []byte(`{"number":412,"changed_files":230}`)})
	fakes.Stub(address+"/files?page=1&per_page=100", page(0, 100))
	fakes.Stub(address+"/files?page=2&per_page=100", page(100, 100))
	fakes.Stub(address+"/files?page=3&per_page=100", page(200, 30))

	pull, err := (&operator.GitHubAPI{HTTP: client, Tokens: tokens{}}).
		PullDetail(t.Context(), ids.UUID{}, "acme/app", 412)

	require.NoError(t, err)
	assert.Len(t, pull.Files, 230)
	assert.Equal(t, "src/229.ts", pull.Files[229].Name)
	assert.False(t, pull.More)
}
