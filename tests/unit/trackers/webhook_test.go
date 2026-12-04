package trackers_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/dimmihq/dimmi/app/integrations/trackers"
)

/*
wrapped stands in for a tracker the way a canned one does.
*/
type wrapped struct {
	trackers.Tracker
}

func (w wrapped) Unwrap() trackers.Tracker { return w.Tracker }

func all() []trackers.Tracker {
	return []trackers.Tracker{
		trackers.NewLinear(nil, "linear-secret"), trackers.NewJira(nil, "jira-secret"),
		trackers.NewGitHub(nil, "github-secret"), trackers.NewIncidentIO(nil), trackers.NewRootly(nil),
		trackers.NewPagerDuty(nil),
	}
}

func TestWebhookAddresses(t *testing.T) {
	t.Parallel()

	want := map[string]string{
		"linear":      "https://app.test/webhooks/linear",
		"jira":        "https://app.test/webhooks/jira",
		"github":      "https://app.test/webhooks/github-issues?installation=ii_1",
		"incident_io": "https://app.test/webhooks/incident-io/ii_1",
		"rootly":      "https://app.test/webhooks/rootly/ii_1",
		"pagerduty":   "https://app.test/webhooks/pagerduty/ii_1",
	}

	for _, tr := range all() {
		assert.Equal(t, want[tr.Provider()], tr.Webhook().Address("https://app.test", "ii_1"), tr.Provider())
	}
}

func TestWebhookSecrets(t *testing.T) {
	t.Parallel()

	want := map[string]string{"linear": "linear-secret", "jira": "jira-secret", "github": "github-secret"}

	for _, tr := range all() {
		assert.Equal(t, want[tr.Provider()], tr.Webhook().Secret, tr.Provider())
	}
}

func TestOwns(t *testing.T) {
	t.Parallel()

	links := map[string]string{
		"linear":      "https://linear.app/acme/issue/ENG-1",
		"jira":        "https://acme.atlassian.net/browse/ENG-1",
		"github":      "https://github.com/acme/app/issues/1",
		"incident_io": "https://app.incident.io/acme/incidents/1",
		"rootly":      "https://rootly.com/account/incidents/1",
		"pagerduty":   "https://acme.pagerduty.com/incidents/P1",
	}

	for _, tr := range all() {
		for provider, link := range links {
			assert.Equal(t, provider == tr.Provider(), trackers.Owns(tr, link), tr.Provider()+" "+link)
		}
	}
}

func TestTraitsThroughWrappers(t *testing.T) {
	t.Parallel()

	linear := wrapped{trackers.NewLinear(nil, "")}
	assert.Equal(t, "dimmi cannot see ENG-1 any more: the Linear app has no access to Web. "+
		"Add the app to the team in Linear, or unlink the issue.", trackers.HiddenWarning(linear, "ENG-1", "Web"))
	assert.Contains(t, trackers.HiddenWarning(linear, "ENG-1", ""), "no access to its team.")
	assert.Equal(t, "Jira no longer shows ENG-1 to dimmi. It may have been deleted or moved where the "+
		"connection cannot see it.", trackers.HiddenWarning(trackers.NewJira(nil, ""), "ENG-1", "Web"))

	assert.True(t, trackers.RequiresService(wrapped{trackers.NewPagerDuty(nil)}))
	assert.False(t, trackers.RequiresService(trackers.NewRootly(nil)))
}
