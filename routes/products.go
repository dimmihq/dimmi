/*
|--------------------------------------------------------------------------
| Product Routes
|--------------------------------------------------------------------------
|
| The connections to the workspace's own product, and the screenshots
| Operator took of it: the dashboard's pages for them. They are not part
| of the public API, so a customer's code never depends on them.
|
*/

package routes

import (
	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/routing"

	"github.com/dimmihq/dimmi/app"
	v1 "github.com/dimmihq/dimmi/app/http/controllers/api/v1"
)

/*
productRoutes declares the product connection and screenshot routes.
*/
func productRoutes(r *routing.Router, a *app.App) {
	acts := a.Actions
	if acts.Products == nil || acts.OperatorAgent == nil {
		return
	}
	c := &v1.ProductConnectionController{
		Connections: acts.Products.Connections, Operator: acts.OperatorAgent.Engine,
		Browser: acts.Products.Browser, IDs: a.IDs,
	}
	one := "/product-connections/{connection}"
	routing.Get(r, "/product-connections", "product-connections.index", c.Index).Internal().Ability("ai:read")
	routing.Post(r, "/product-connections", "product-connections.store", c.Store).Internal().Ability("ai:actions").
		Status(fhttp.StatusCreated)
	routing.Patch(r, one, "product-connections.update", c.Update).Internal().Ability("ai:actions")
	routing.Delete(r, one, "product-connections.destroy", c.Destroy).Internal().Ability("ai:actions").
		Status(fhttp.StatusNoContent)
	routing.Post(r, one+"/tests", "product-connections.tests.store", c.Test).Internal().Ability("ai:actions").
		Status(fhttp.StatusCreated)

	s := &v1.ArticleCaptureController{
		Captures: acts.Products.Captures, Operator: acts.OperatorAgent.Engine, IDs: a.IDs,
	}
	capture := "/article-captures/{capture}"
	routing.Get(r, "/article-captures", "article-captures.index", s.Index).Internal().Ability("articles:read")
	routing.Patch(r, capture, "article-captures.update", s.Update).Internal().Ability("articles:write")
	routing.Get(r, capture+"/original", "article-captures.original.show", s.Original).Internal().
		Ability("articles:write")
	routing.Post(r, capture+"/retakes", "article-captures.retakes.store", s.Retake).Internal().
		Ability("articles:write").Status(fhttp.StatusCreated)
}
