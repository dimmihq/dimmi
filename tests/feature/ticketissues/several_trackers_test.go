package ticketissues_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/testkit"

	"github.com/dimmihq/dimmi/app/integrations/trackers"
	githubfixtures "github.com/dimmihq/dimmi/tests/fixtures/github"
)

func TestSeveralTrackers(t *testing.T) {
	t.Parallel()

	t.Run("linear and github run side by side, each on its own address and secret", func(t *testing.T) {
		t.Parallel()

		d := newDesk(t)
		linearTicket := linkLinear(t, d)

		github := d.connect(t, "github", "gho_"+"k123456789012345678901234567890123456")
		githubTicket := d.tracker(t, "Invoices show the wrong tax", "cat")
		d.Owner.PostJSON("/api/v1/tickets/"+githubTicket+"/issues", testkit.JSON{
			"url": "https://github.com/acme/app/issues/88",
		}).AssertCreated().AssertJSONPath("data.provider", "github")

		settings := d.Owner.GetJSON("/api/v1/integration-installations/" + github + "/issue-settings").AssertOK()
		assert.Contains(t, settings.String("data.webhook_url"), "/webhooks/github-issues?installation="+github)

		d.linearDelivery(t, "webhook_issue_started.json").AssertOK()
		d.githubDelivery(t, github, "webhook_issue_closed.json").AssertOK()

		d.Owner.GetJSON("/api/v1/tickets/"+linearTicket).AssertOK().
			AssertJSONPath("data.state.name", "Being worked on")
		d.Owner.GetJSON("/api/v1/tickets/"+githubTicket).AssertOK().
			AssertJSONPath("data.state.name", "Close the loop")

		body := fixture(t, githubfixtures.Files, "webhook_issue_closed.json")
		d.TC.Client().WithHeader("X-Hub-Signature-256", "sha256="+trackers.Sign(linearSecret, body)).
			Send(fhttp.MethodPost, "/webhooks/github-issues?installation="+github, body).AssertStatus(401)
	})

	t.Run("each app-wide tracker answers on its own address at once", func(t *testing.T) {
		t.Parallel()

		d := newDesk(t)

		for _, path := range []string{"/webhooks/linear", "/webhooks/jira", "/webhooks/github-issues"} {
			d.TC.Client().Send(fhttp.MethodPost, path, []byte(`{}`)).AssertStatus(fhttp.StatusUnauthorized)
		}
	})
}
