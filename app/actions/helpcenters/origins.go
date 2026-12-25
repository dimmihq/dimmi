/*
|--------------------------------------------------------------------------
| Help Center Origins
|--------------------------------------------------------------------------
|
| A help center on its own host of the help domain loads the workspace's
| messenger from the app. A messenger kept to a list of sites still
| answers its own workspace's help center, so the team never has to list
| an address it did not choose; any other help center stays refused.
|
*/

package helpcenters

import (
	"context"
	"net/url"
	"strings"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/tenancy"

	"github.com/dimmihq/dimmi/app/models"
)

/*
HelpOrigins recognizes the sites of a workspace's own help centers.
*/
type HelpOrigins struct {
	DB        *database.DB
	Addresses Addresses
}

/*
Owns reports whether the origin is the host of one of the workspace's
help centers on the help domain, on its verified custom domain, or the
site whose folder one verified in.
*/
func (o HelpOrigins) Owns(ctx context.Context, workspaceID ids.UUID, origin string) bool {
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Scheme != "https" {
		return false
	}
	sub := o.Addresses.Subdomain(parsed.Host)
	if sub == "" {
		return parsed.Port() == "" && o.ownsSite(ctx, workspaceID, strings.ToLower(parsed.Hostname()))
	}
	row, err := models.New(o.DB).ResolveHelpCenter(ctx, sub)
	return err == nil && row.WorkspaceID == workspaceID
}

/*
ownsSite reports whether one of the workspace's help centers answers on
the host, as its custom domain or in a folder of it.
*/
func (o HelpOrigins) ownsSite(ctx context.Context, workspaceID ids.UUID, host string) bool {
	row, err := models.New(o.DB).ResolveHelpCenterDomain(ctx, host)
	if err == nil && row.WorkspaceID == workspaceID {
		return true
	}
	owns := false
	scoped := tenancy.With(ctx, workspaceID.String())
	err = o.DB.Transaction(scoped, func(ctx context.Context, tx *database.Tx) error {
		var err error
		owns, err = models.New(tx).OwnsHelpCenterSubfolderHost(ctx, models.OwnsHelpCenterSubfolderHostParams{
			WorkspaceID: workspaceID, Hostname: host,
		})
		return err
	})
	return err == nil && owns
}
