package requests

/*
PendingIntegrationRequest names the provider of the browser's pending
installation, started from the provider's site.
*/
type PendingIntegrationRequest struct {
	Provider string `path:"provider"`
}
