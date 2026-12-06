/*
|--------------------------------------------------------------------------
| Schema Texts: Pending Installs
|--------------------------------------------------------------------------
|
| The fields of an install started from a provider's own site while it
| waits for a workspace, and of the workspaces it can go to.
|
*/

package mcpserver

/*
schemaTextsFromPendingIntegration returns the texts from
PendingIntegration on.
*/
func schemaTextsFromPendingIntegration() map[string]map[string]string {
	return map[string]map[string]string{
		"PendingIntegration": {
			"account_name": "The installed account's name at the tool, such as the Slack workspace's name.",
			"email":        "The approver's email at the tool; empty when the tool did not share it.",
			"expires_at":   "When the pending install stops waiting and must be started again.",
			"name":         "The approver's name at the tool; empty when the tool did not share it.",
			"provider":     "The tool installed, such as slack.",
			"taken":        "Whether a dimmi workspace already holds this account.",
		},
		"PendingIntegrationWorkspace": {
			"name": "The workspace's name.",
			"slug": "The workspace's short name in dashboard addresses.",
		},
	}
}
