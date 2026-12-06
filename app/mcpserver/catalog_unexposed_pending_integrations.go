/*
|--------------------------------------------------------------------------
| Tool Catalog: Installs Started From A Provider's Site
|--------------------------------------------------------------------------
|
| The page that finishes an install started from Slack's own site reads
| the browser's pending installation, lists where it can go and attaches
| it to a workspace. Only the browser that approved the install can.
|
*/

package mcpserver

/*
unexposedDocsFromIntegrationsPendingShow returns the entries of the
pending installation's operations.
*/
func unexposedDocsFromIntegrationsPendingShow() map[string]Doc {
	provider := "The tool installed from its own site: slack."

	return map[string]Doc{
		"integrations.pending.show": {
			Title: "Show the pending install",
			Use: "Shows the install this browser started from the tool's own site, such as the Slack " +
				"Marketplace, while it waits for a workspace, signed in or not: the account installed, " +
				"who approved it, and whether a dimmi workspace already holds that account. Another " +
				"browser, or an install that expired or was attached already, is not found.",
			Returns: "the pending install.",
			Params:  map[string]string{"provider": provider},
		},
		"integrations.pending.workspaces.index": {
			Title: "List where a pending install can go",
			Use: "Lists the signed-in person's workspaces where they manage integrations, which the " +
				"pending install can be attached to. When a workspace already holds the account, only " +
				"that one is listed, if they manage integrations there.",
			Returns: "the workspaces.",
			Params:  map[string]string{"provider": provider},
		},
		"integrations.pending.attachments.store": {
			Title: "Attach a pending install",
			Use: "Makes the pending install the workspace's installation, as installing from the app " +
				"would, and links the person who approved it to their account at the tool. It works once, " +
				"and refuses an account another workspace already holds.",
			Returns: "the installation.",
			Params:  map[string]string{"provider": provider},
		},
	}
}
