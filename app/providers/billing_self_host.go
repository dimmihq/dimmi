//go:build !cloud

package providers

import "github.com/dimmihq/dimmi/app"

/*
bootBillingGateway leaves billing off: a self-hosted install never bills.
*/
func bootBillingGateway(*app.App) error {
	return nil
}
