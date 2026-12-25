/*
|--------------------------------------------------------------------------
| Product Connection Controller
|--------------------------------------------------------------------------
|
| The products Operator may visit to take screenshots: listed, created,
| changed, deleted and tested by signing in. Passwords come in and never
| go out.
|
*/

package v1

import (
	"context"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/http/pagination"
	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/actions/products"
	"github.com/dimmihq/dimmi/app/ai/operator"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/http/requests"
	"github.com/dimmihq/dimmi/app/http/resources"
	"github.com/dimmihq/dimmi/app/integrations/browser"
	"github.com/dimmihq/dimmi/app/models"
)

/*
ProductConnectionController serves the product connections.
*/
type ProductConnectionController struct {
	Connections *products.Connections
	Operator    *operator.Engine
	Browser     *browser.Launcher
	IDs         *ids.Registry
}

/*
ProductConnectionsOutput is the connection list. Browser says whether
the install can visit a product at all.
*/
type ProductConnectionsOutput struct {
	Body struct {
		fhttp.Collection[resources.ProductConnection]
		Browser bool `json:"browser_available"`
	}
}

/*
ProductConnectionOutput is one connection.
*/
type ProductConnectionOutput struct {
	Body fhttp.Resource[resources.ProductConnection]
}

/*
Index lists the connections.
*/
func (c *ProductConnectionController) Index(ctx context.Context, _ *requests.ProductConnectionsRequest,
) (*ProductConnectionsOutput, error) {
	rows, err := c.Connections.List(ctx, membership(ctx))
	if err != nil {
		return nil, err
	}
	out := &ProductConnectionsOutput{}
	out.Body.Collection = fhttp.NewCollection(pagination.Page[resources.ProductConnection]{
		Items: resources.NewProductConnections(rows), Limit: 100,
	})
	out.Body.Browser = c.Browser.Configured()
	return out, nil
}

/*
Store creates a connection.
*/
func (c *ProductConnectionController) Store(ctx context.Context, in *requests.StoreProductConnectionRequest,
) (*ProductConnectionOutput, error) {
	row, err := c.Connections.Create(ctx, productInput(ctx, in.Body))
	return productOutput(row, err)
}

/*
Update changes a connection.
*/
func (c *ProductConnectionController) Update(ctx context.Context, in *requests.UpdateProductConnectionRequest,
) (*ProductConnectionOutput, error) {
	id, err := c.id(in.Connection)
	if err != nil {
		return nil, err
	}
	row, err := c.Connections.Update(ctx, id, productInput(ctx, in.Body))
	return productOutput(row, err)
}

/*
Destroy deletes a connection. Pictures already in articles stay.
*/
func (c *ProductConnectionController) Destroy(ctx context.Context, in *requests.ProductConnectionRequest,
) (*EmptyOutput, error) {
	id, err := c.id(in.Connection)
	if err != nil {
		return nil, err
	}
	return &EmptyOutput{}, c.Connections.Delete(ctx, membership(ctx), id)
}

/*
Test signs in to the product and answers how that went.
*/
func (c *ProductConnectionController) Test(ctx context.Context, in *requests.ProductConnectionRequest,
) (*ProductConnectionOutput, error) {
	id, err := c.id(in.Connection)
	if err != nil {
		return nil, err
	}
	row, err := c.Operator.TestProduct(ctx, membership(ctx), id)
	return productOutput(row, err)
}

/*
id decodes a connection's public id; an unknown one is not found.
*/
func (c *ProductConnectionController) id(public string) (ids.UUID, error) {
	id, err := c.IDs.Decode(string(models.PrefixProductConnection), public)
	if err != nil {
		return ids.UUID{}, exceptions.ErrNotFound
	}
	return id, nil
}

/*
productInput maps a request body to the action's input.
*/
func productInput(ctx context.Context, b requests.ProductConnectionBody) products.ConnectionInput {
	return products.ConnectionInput{
		Membership: membership(ctx), Name: b.Name, Address: b.Address, SignInAddress: b.SignInAddress,
		Username: b.Username, Password: b.Password, AuthenticatorKey: b.AuthenticatorKey,
		Instructions: b.Instructions, Hosts: b.Hosts, AllowChanges: b.AllowChanges,
	}
}

/*
productOutput answers one connection.
*/
func productOutput(row models.ProductConnection, err error) (*ProductConnectionOutput, error) {
	if err != nil {
		return nil, err
	}
	return &ProductConnectionOutput{Body: fhttp.NewResource(resources.NewProductConnection(row))}, nil
}
