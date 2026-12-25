package ticketissues_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/httpclient"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/testkit"

	"github.com/dimmihq/dimmi/app/ai/operator"
	"github.com/dimmihq/dimmi/app/models"
)

/*
hooksAddress is where GitHub takes a new webhook of acme/app.
*/
const hooksAddress = "https://api.github.com/repos/acme/app/hooks"

/*
docsRoutine creates a routine that keeps the docs in step with acme/app,
runs the jobs that saving it queued, and returns its id.
*/
func (d desk) docsRoutine(t *testing.T, installation string, onMerge bool) string {
	t.Helper()

	id := d.Owner.PostJSON("/api/v1/operator/routines", testkit.JSON{
		"template_key": operator.TemplateGitHubDocsSync,
		"scope": testkit.JSON{"github": testkit.JSON{
			"installation_id": installation, "repositories": []string{"acme/app"}, "run_on_merge": onMerge,
		}},
	}).AssertCreated().AssertJSONPath("data.scope.github.run_on_merge", onMerge).String("data.id")
	d.TC.Drain()

	return id
}

/*
mergeRunSet reports whether a merge set a time for the routine to run.
*/
func (d desk) mergeRunSet(t *testing.T, routine string) bool {
	t.Helper()

	id, err := d.TC.App.IDs.Decode(string(models.PrefixOperatorRoutine), routine)
	require.NoError(t, err)

	var set bool
	require.NoError(t, d.TC.Operator().QueryRow(t.Context(),
		"SELECT merge_run_at IS NOT NULL FROM operator_routines WHERE id = $1", id).Scan(&set))

	return set
}

func TestGitHubMerges(t *testing.T) {
	t.Parallel()

	const token = "gho_" + "k123456789012345678901234567890123456"

	t.Run("a merged pull request sets the routine to run, one closed without merging does not", func(t *testing.T) {
		t.Parallel()

		d := newDesk(t)
		installation := d.connect(t, "github", token)
		routine := d.docsRoutine(t, installation, true)
		quiet := d.docsRoutine(t, installation, false)

		hooks := d.sentTo("POST", hooksAddress)
		require.Len(t, hooks, 1, "only a routine that runs on a merge asks for the webhook")

		var sent struct {
			Events []string `json:"events"`
		}
		require.NoError(t, json.Unmarshal(hooks[0].Body, &sent))
		assert.Contains(t, sent.Events, "pull_request")

		d.githubDelivery(t, installation, "webhook_pull_request_closed.json").AssertOK()
		assert.False(t, d.mergeRunSet(t, routine))

		d.githubDelivery(t, installation, "webhook_pull_request_merged.json").AssertOK()
		assert.True(t, d.mergeRunSet(t, routine))
		assert.False(t, d.mergeRunSet(t, quiet))
	})

	t.Run("a repository that already has the webhook gets pull requests added to it", func(t *testing.T) {
		t.Parallel()

		d := newDesk(t)
		installation := d.connect(t, "github", token)
		tracker := d.tracker(t, "Invoices show the wrong tax", "cat")
		d.Owner.PostJSON("/api/v1/tickets/"+tracker+"/issues", testkit.JSON{
			"url": "https://github.com/acme/app/issues/88",
		}).AssertCreated()
		d.TC.Drain()

		linked := d.sentTo("POST", hooksAddress)
		require.Len(t, linked, 1)

		var hook struct {
			Config struct {
				URL string `json:"url"`
			} `json:"config"`
		}
		require.NoError(t, json.Unmarshal(linked[0].Body, &hook))

		there, err := json.Marshal([]any{
			map[string]any{"id": 6, "config": map[string]any{"url": "https://ci.example.com/hook"}},
			map[string]any{"id": 7, "config": map[string]any{"url": hook.Config.URL}},
		})
		require.NoError(t, err)

		d.fake.Stub("POST "+hooksAddress, httpclient.Response{Status: 422, Body: []byte(`{"message":"exists"}`)})
		d.fake.Stub("GET "+hooksAddress+"?per_page=100", reply(there))
		d.fake.Stub("PATCH "+hooksAddress+"/7", reply([]byte(`{"id": 7}`)))

		routine := d.docsRoutine(t, installation, true)

		widened := d.sentTo("PATCH", hooksAddress+"/7")
		require.Len(t, widened, 1)
		assert.Contains(t, string(widened[0].Body), `"pull_request"`)
		d.Owner.GetJSON("/api/v1/operator/routines/"+routine).AssertOK().
			AssertJSONPath("data.scope.github.unwatched_repositories.#", 0)
	})

	t.Run("a repository the account is no admin of is named until a scheduled run finds it mended", func(t *testing.T) {
		t.Parallel()

		d := newDesk(t)
		installation := d.connect(t, "github", token)
		d.fake.Stub("POST "+hooksAddress, httpclient.Response{Status: 404, Body: []byte(`{"message":"Not Found"}`)})
		routine := d.docsRoutine(t, installation, true)

		d.Owner.GetJSON("/api/v1/operator/routines/"+routine).AssertOK().
			AssertJSONPath("data.scope.github.unwatched_repositories.0", "acme/app")

		d.fake.Stub("POST "+hooksAddress, reply([]byte(`{"id": 1}`)))
		d.TC.Clock.Travel(25 * time.Hour)
		require.NoError(t, d.TC.App.Actions.OperatorAgent.Engine.QueueDueRoutines(t.Context(),
			func(context.Context, *database.Tx, ids.UUID, ids.UUID) error { return nil }))
		d.TC.Drain()
		d.Owner.GetJSON("/api/v1/operator/routines/"+routine).AssertOK().
			AssertJSONPath("data.scope.github.unwatched_repositories.#", 0)
	})
}
