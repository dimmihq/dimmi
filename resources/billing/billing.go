/*
|--------------------------------------------------------------------------
| Billing Resources
|--------------------------------------------------------------------------
|
| The price books dimmi Cloud bills on, compiled into the binary. Every
| price, allowance and threshold, in every currency, lives in these files;
| the marketing site reads the same ones.
|
*/

package billing

import "embed"

/*
Files is the resource tree.
*/
//
//go:embed all:price-books
var Files embed.FS
