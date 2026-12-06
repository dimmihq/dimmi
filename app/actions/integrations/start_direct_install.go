/*
|--------------------------------------------------------------------------
| Start Direct Install
|--------------------------------------------------------------------------
|
| A tool's own site, such as the Slack Marketplace's install button,
| sends anyone to one address here, signed in or not, which sends them
| straight on to the provider's consent page. The attempt asks for every
| scope the product's features need, as an install from the app does,
| and for the scopes acting as the person approving, so they are linked
| to their own account at the provider once the install lands. It
| belongs to the browser that opened the address, named by the token of
| its install cookie, and comes back as a pending installation.
|
*/

package integrations

import (
	"context"

	"github.com/dimmihq/dimmi/framework/oauthclient"

	"github.com/dimmihq/dimmi/app/exceptions"
)

/*
kindDirect is an install started from the provider's site.
*/
const kindDirect = "direct"

/*
StartDirectInstall begins an install started from the provider's site
and returns the URL to send the browser to.

Errors: [exceptions.ErrIntegrationUnavailable] when this server has no
app for the provider, or a wrapped error.
*/
type StartDirectInstall struct {
	*Services
}

/*
Handle starts the attempt for the provider, bound to the browser the
token names.
*/
func (a *StartDirectInstall) Handle(ctx context.Context, provider, token string) (string, error) {
	p, ok := a.Registry.Provider(provider)
	if !ok || p.Approver == nil || !a.Installable(provider) {
		return "", exceptions.ErrIntegrationUnavailable
	}

	authURL, _, err := a.OAuth.Redirect(ctx, provider, oauthclient.Request{
		Scopes: a.Registry.BotScopes(provider, nil), UserScopes: a.Registry.UserScopes(provider),
		Binding: DirectBinding(token), Extra: authParams(p, ""),
		Payload: oauthclient.Payload{"kind": kindDirect, "return_to": FinishPage(provider)},
	})

	return authURL, err
}
