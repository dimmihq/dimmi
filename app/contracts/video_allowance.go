/*
|--------------------------------------------------------------------------
| Video Allowance
|--------------------------------------------------------------------------
|
| dimmi Cloud gives a workspace a few videos before it has a card. What
| makes videos asks here first and never reads billing tables. An install
| without billing has none, and makes as many as it likes.
|
*/

package contracts

import (
	"context"

	"github.com/dimmihq/dimmi/framework/ids"
)

/*
VideoAllowance answers whether a workspace may have another video made.
*/
type VideoAllowance interface {
	/*
		CheckVideo refuses one with the reason, in words for a teammate.
	*/
	CheckVideo(ctx context.Context, workspaceID ids.UUID) error
}
