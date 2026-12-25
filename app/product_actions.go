package app

import (
	"github.com/dimmihq/dimmi/app/actions/products"
	"github.com/dimmihq/dimmi/app/integrations/browser"
)

/*
ProductActions groups the connections to customers' own products, the
screenshots taken of them and the browser they are taken with.
*/
type ProductActions struct {
	Connections *products.Connections
	Captures    *products.Captures
	Browser     *browser.Launcher
}
