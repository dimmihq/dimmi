/*
|--------------------------------------------------------------------------
| Pending Integration Resources
|--------------------------------------------------------------------------
|
| An install started from a provider's own site, waiting for the browser
| that approved it to pick a workspace: the provider account, the person
| who approved it, as the provider names them, so signing up can start
| from their name and email, and whether a dimmi workspace already holds
| the account. Never a token.
|
*/

package resources

import (
	"time"

	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/actions/integrations"
	"github.com/dimmihq/dimmi/app/models"
)

/*
PendingIntegration is a pending installation. AccountName is the
provider account's name, such as the Slack workspace's; Name and Email
are the approver's, empty when the provider did not tell. Taken says a
dimmi workspace already holds the account.
*/
type PendingIntegration struct {
	Object      string    `json:"object"`
	Provider    string    `json:"provider"`
	AccountName string    `json:"account_name"`
	Name        string    `json:"name"`
	Email       string    `json:"email"`
	Taken       bool      `json:"taken"`
	ExpiresAt   time.Time `json:"expires_at"`
}

/*
NewPendingIntegration builds the resource.
*/
func NewPendingIntegration(v integrations.PendingView) PendingIntegration {
	return PendingIntegration{
		Object: "pending_integration", Provider: v.Provider, AccountName: v.AccountName,
		Name: v.Approver.Name, Email: v.Approver.Email, Taken: v.TakenBy != ids.Nil(), ExpiresAt: v.ExpiresAt,
	}
}

/*
PendingIntegrationWorkspace is a workspace a pending installation can
join.
*/
type PendingIntegrationWorkspace struct {
	ID     string `json:"id"`
	Object string `json:"object"`
	Name   string `json:"name"`
	Slug   string `json:"slug"`
}

/*
NewPendingIntegrationWorkspaces builds the resources.
*/
func NewPendingIntegrationWorkspaces(rows []models.Workspace) []PendingIntegrationWorkspace {
	out := make([]PendingIntegrationWorkspace, 0, len(rows))

	for _, w := range rows {
		out = append(out, PendingIntegrationWorkspace{
			ID: models.PublicID(models.PrefixWorkspace, w.ID), Object: "workspace", Name: w.Name, Slug: w.Slug,
		})
	}

	return out
}
