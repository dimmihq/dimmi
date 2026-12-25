/*
|--------------------------------------------------------------------------
| Cloudflare Relay
|--------------------------------------------------------------------------
|
| Cloudflare's Realtime TURN service. One key serves the whole install
| and mints a username and password for each call.
|
*/

package relay

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"time"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/httpclient"

	"github.com/dimmihq/dimmi/app/contracts"
)

/*
cloudflareAddress is the service's public API.
*/
const cloudflareAddress = "https://rtc.live.cloudflare.com/v1"

/*
errRefused means Cloudflare gave no credentials.
*/
var errRefused = errors.New("cloudflare relay refused")

/*
Cloudflare hands out credentials of one TURN key. Address is
Cloudflare's own when empty.
*/
type Cloudflare struct {
	KeyID    string
	APIToken string
	Address  string
	HTTP     *httpclient.Client
}

/*
Servers mints credentials that work for the time given.
*/
func (c *Cloudflare) Servers(ctx context.Context, ttl time.Duration) ([]contracts.IceServer, error) {
	address := cmp.Or(c.Address, cloudflareAddress) + "/turn/keys/" + url.PathEscape(c.KeyID) +
		"/credentials/generate-ice-servers"
	res, err := c.HTTP.New().WithToken(c.APIToken).
		Post(ctx, address, map[string]any{"ttl": int(ttl.Seconds())})
	if err != nil {
		return nil, fmt.Errorf("mint relay credentials: %w", err)
	}
	if res.Status != fhttp.StatusCreated && res.Status != fhttp.StatusOK {
		return nil, fmt.Errorf("%w with status %d", errRefused, res.Status)
	}
	var out struct {
		Servers []contracts.IceServer `json:"iceServers"` //nolint:tagliatelle // Cloudflare names it.
	}
	if err := json.Unmarshal(res.Body, &out); err != nil {
		return nil, fmt.Errorf("read relay credentials: %w", err)
	}
	return out.Servers, nil
}
