/*
|--------------------------------------------------------------------------
| Shared Secret Relay
|--------------------------------------------------------------------------
|
| A TURN server the operator runs, such as coturn, that shares a secret
| with this install. The username is when the credentials stop working
| and the password its signature, which the server checks by itself.
|
*/

package relay

import (
	"context"
	"crypto/hmac" //nolint:depguard // hashing.HMAC is SHA-256 alone.
	"crypto/sha1" //nolint:depguard,gosec // The TURN REST convention fixes HMAC-SHA1.
	"encoding/base64"
	"strconv"
	"time"

	"github.com/dimmihq/dimmi/framework/clock"

	"github.com/dimmihq/dimmi/app/contracts"
)

/*
SharedSecret signs credentials for the operator's own server.
*/
type SharedSecret struct {
	URLs   []string
	Secret string
	Clock  clock.Clock
}

/*
Servers signs credentials that work for the time given.
*/
func (s *SharedSecret) Servers(_ context.Context, ttl time.Duration) ([]contracts.IceServer, error) {
	username := strconv.FormatInt(s.Clock.Now().Add(ttl).Unix(), 10) + ":dimmi"
	mac := hmac.New(sha1.New, []byte(s.Secret))
	mac.Write([]byte(username))
	return []contracts.IceServer{{
		URLs: s.URLs, Username: username, Credential: base64.StdEncoding.EncodeToString(mac.Sum(nil)),
	}}, nil
}
