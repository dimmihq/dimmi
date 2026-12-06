/*
|--------------------------------------------------------------------------
| Pending Integration Controller
|--------------------------------------------------------------------------
|
| The page that finishes an install started from a provider's own site
| reads the browser's pending installation, signed in or not, lists the
| workspaces the signed-in user could put it in, and attaches it to one.
| Only the browser holding the install cookie of the install sees it.
|
*/

package v1

import (
	"context"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/http/pagination"

	"github.com/dimmihq/dimmi/app/actions/integrations"
	appauth "github.com/dimmihq/dimmi/app/auth"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/http/requests"
	"github.com/dimmihq/dimmi/app/http/resources"
)

/*
PendingIntegrationController serves the browser's pending installation.
*/
type PendingIntegrationController struct {
	Pending *integrations.PendingInstallations
	List    *integrations.ListInstallations
	Cookies appauth.Cookies
}

/*
PendingIntegrationOutput is the pending installation.
*/
type PendingIntegrationOutput struct {
	Body fhttp.Resource[resources.PendingIntegration]
}

/*
PendingIntegrationWorkspacesOutput is the workspaces it can join.
*/
type PendingIntegrationWorkspacesOutput struct {
	Body fhttp.Collection[resources.PendingIntegrationWorkspace]
}

/*
AttachedIntegrationOutput is the installation it became, dropping the
install cookie.
*/
type AttachedIntegrationOutput struct {
	SetCookie []fhttp.Cookie `header:"Set-Cookie"`
	Body      fhttp.Resource[resources.Integration]
}

/*
Show answers the browser's pending installation of the provider.
*/
func (c *PendingIntegrationController) Show(ctx context.Context, in *requests.PendingIntegrationRequest,
) (*PendingIntegrationOutput, error) {
	view, err := c.Pending.Show(ctx, in.Provider, c.browser(ctx))
	if err != nil {
		return nil, err
	}

	return &PendingIntegrationOutput{Body: fhttp.NewResource(resources.NewPendingIntegration(view))}, nil
}

/*
Workspaces lists the workspaces the signed-in user could attach it to.
*/
func (c *PendingIntegrationController) Workspaces(ctx context.Context, in *requests.PendingIntegrationRequest,
) (*PendingIntegrationWorkspacesOutput, error) {
	principal, ok := appauth.CurrentPrincipal(ctx)
	if !ok {
		return nil, exceptions.ErrForbidden
	}

	rows, err := c.Pending.Targets(ctx, principal, in.Provider, c.browser(ctx))
	if err != nil {
		return nil, err
	}

	items := resources.NewPendingIntegrationWorkspaces(rows)

	return &PendingIntegrationWorkspacesOutput{Body: fhttp.NewCollection(
		pagination.Page[resources.PendingIntegrationWorkspace]{Items: items, Limit: len(items)},
	)}, nil
}

/*
Attach makes it the installation of the workspace the request names
and answers that installation.
*/
func (c *PendingIntegrationController) Attach(ctx context.Context, in *requests.PendingIntegrationRequest,
) (*AttachedIntegrationOutput, error) {
	m := membership(ctx)

	id, err := c.Pending.Attach(ctx, m, in.Provider, c.browser(ctx))
	if err != nil {
		return nil, err
	}

	view, err := c.List.Show(ctx, m, id)
	if err != nil {
		return nil, err
	}

	return &AttachedIntegrationOutput{
		SetCookie: []fhttp.Cookie{c.Cookies.InstallCookie("", 0)},
		Body:      fhttp.NewResource(resources.NewIntegration(view)),
	}, nil
}

/*
browser is the token of the request's install cookie, empty without
one.
*/
func (c *PendingIntegrationController) browser(ctx context.Context) string {
	r, ok := fhttp.RequestFrom(ctx)
	if !ok {
		return ""
	}

	return c.Cookies.InstallToken(r)
}
