/*
|--------------------------------------------------------------------------
| Lines
|--------------------------------------------------------------------------
|
| A line is who hears and speaks on one workspace's calls. An install has
| one for everybody, or a workspace brings a key of its own and pays its
| provider directly.
|
*/

package voicecalls

import (
	"context"

	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/contracts"
)

/*
Line is who hears and speaks. No Voice means no calls, and no Scribe
that what is said to a teammate is not written down. Own says the
workspace's own key pays.
*/
type Line struct {
	Voice  contracts.Voice
	Scribe contracts.Scribe
	Own    bool
}

/*
Lines finds a workspace's line.
*/
type Lines interface {
	/*
		For returns the workspace's line, an empty one for none.
	*/
	For(ctx context.Context, workspaceID ids.UUID) (Line, error)
}

/*
Shared is one line for every workspace of the install.
*/
type Shared struct {
	Line Line
}

/*
For returns the install's line.
*/
func (s Shared) For(context.Context, ids.UUID) (Line, error) {
	return s.Line, nil
}
