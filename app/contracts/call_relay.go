/*
|--------------------------------------------------------------------------
| Call Relay Contract
|--------------------------------------------------------------------------
|
| Two browsers on a call send each other sound through a relay, so it
| gets through company networks and neither side learns the other's
| address. A relay hands out credentials that work for one call.
|
*/

package contracts

import (
	"context"
	"time"
)

/*
IceServer is where a browser finds the relay, in the shape WebRTC reads.
*/
type IceServer struct {
	URLs       []string `json:"urls"`
	Username   string   `json:"username,omitempty"`
	Credential string   `json:"credential,omitempty"`
}

/*
CallRelay hands out a relay's credentials.
*/
type CallRelay interface {
	/*
		Servers returns servers that work for the time given.
	*/
	Servers(ctx context.Context, ttl time.Duration) ([]IceServer, error)
}
