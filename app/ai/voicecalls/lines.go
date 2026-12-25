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
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/managers"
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

/*
Driver is a provider that both speaks and writes down.
*/
type Driver interface {
	contracts.Voice
	contracts.Scribe
}

/*
Drivers makes the driver of each provider that can hold calls, from a key.
*/
type Drivers map[enums.AIProvider]func(key string) Driver

/*
Keyed finds the line among the AI keys: the workspace's own first, which
its provider bills, then the install's.
*/
type Keyed struct {
	Keys    *managers.AIKeys
	Drivers Drivers
}

/*
For returns the line on the first key a driver takes.
*/
func (k *Keyed) For(ctx context.Context, workspaceID ids.UUID) (Line, error) {
	all, err := k.Keys.All(ctx, workspaceID, enums.AIFeatureCalls)
	if err != nil {
		return Line{}, err
	}
	for _, access := range all {
		if driver, ok := k.Drivers[access.Provider]; ok {
			d := driver(access.APIKey)
			return Line{Voice: d, Scribe: d, Own: access.Own()}, nil
		}
	}
	return Line{}, nil
}
