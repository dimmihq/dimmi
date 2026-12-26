/*
|--------------------------------------------------------------------------
| The Phone Push Relay
|--------------------------------------------------------------------------
|
| To a dimmi server the relay is one more web push service. A phone gives
| the relay its token and gets an address back, which it registers with
| its server like a browser would. The address is the token itself,
| sealed, so the relay stores nothing. What a server posts there is
| encrypted for the phone, and goes on to Apple or Google as it came.
|
*/

package phonepush

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/encryption"
	"github.com/dimmihq/dimmi/framework/fault"
	"github.com/dimmihq/dimmi/framework/httpclient"

	"github.com/dimmihq/dimmi/config"
)

/*
Path is where the relay's addresses live on its host.
*/
const Path = "/push/v1/"

/*
MaxBody is the largest push the relay takes. Apple and Google allow 4 KB
around it, in base64.
*/
const MaxBody = 2800

/*
The kinds of phone token. An iPhone has a second one that rings.
*/
const (
	KindApple     = "apple"
	KindAppleCall = "apple_call"
	KindGoogle    = "google"
)

/*
How a push can fail: the phone is gone, its service is busy, or it
refused us.
*/
var (
	ErrGone    = errors.New("phonepush: the phone is no longer registered")
	ErrBusy    = errors.New("phonepush: the push service is busy")
	ErrRefused = errors.New("phonepush: the push service refused")
)

/*
ErrToken refuses a token no phone gave.
*/
var ErrToken = fault.New(fault.Invalid, "push_token_invalid", "That is not a phone's push token.").OnField("token")

/*
ErrUnavailable answers for a kind of phone this install cannot reach.
*/
var ErrUnavailable = fault.New(fault.Unavailable, "phone_push_unavailable",
	"This server does not pass on notifications for phones.")

/*
Phone is where a push goes: the kind of token, the token, and whether it
comes from a development build of the app, which Apple serves apart.
*/
type Phone struct {
	Kind        string `json:"k"`
	Token       string `json:"t"`
	Development bool   `json:"d,omitempty"`
}

/*
Push is one encrypted push. Topic replaces an earlier one that has not
been read.
*/
type Push struct {
	Body  []byte
	TTL   time.Duration
	Topic string
}

/*
sender passes pushes to one company's phones.
*/
type sender interface {
	send(ctx context.Context, to Phone, p Push) error
}

/*
Relay hands out addresses and passes on what is posted to them.
*/
type Relay struct {
	sealer  encryption.Encrypter
	senders map[string]sender
}

/*
New returns the relay for the keys configured. Without any it reaches no
phone, as on a self-hosted install.
*/
func New(cfg config.PhonePushConfig, sealer encryption.Encrypter, http *httpclient.Client, clk clock.Clock) (
	*Relay, error,
) {
	r := &Relay{sealer: sealer, senders: map[string]sender{}}
	if cfg.Apple.Configured() {
		apple, err := newApple(cfg.Apple, http, clk)
		if err != nil {
			return nil, err
		}
		r.senders[KindApple], r.senders[KindAppleCall] = apple, apple
	}
	if cfg.Google.ServiceAccount != "" {
		google, err := newGoogle(cfg.Google, http, clk)
		if err != nil {
			return nil, err
		}
		r.senders[KindGoogle] = google
	}
	return r, nil
}

var (
	appleToken  = regexp.MustCompile(`^[0-9a-fA-F]{64,200}$`)
	googleToken = regexp.MustCompile(`^[A-Za-z0-9_:\-]{32,1000}$`)
)

/*
Address seals the phone into the last part of its address.
*/
func (r *Relay) Address(p Phone) (string, error) {
	if _, ok := r.senders[p.Kind]; !ok {
		return "", ErrUnavailable
	}
	shape := appleToken
	if p.Kind == KindGoogle {
		shape = googleToken
	}
	if !shape.MatchString(p.Token) {
		return "", ErrToken
	}
	raw, err := json.Marshal(p)
	if err != nil {
		return "", fmt.Errorf("encode phone: %w", err)
	}
	sealed, err := r.sealer.EncryptString(sealedAs + string(raw))
	if err != nil {
		return "", fmt.Errorf("seal phone: %w", err)
	}
	return sealed, nil
}

/*
sealedAs starts what is sealed, so nothing else sealed with the install's
key passes for a phone.
*/
const sealedAs = "phone_push:"

/*
Send passes the push on to the phone the address names. An address the
relay never gave is a phone that is gone.
*/
func (r *Relay) Send(ctx context.Context, address string, p Push) error {
	plain, err := r.sealer.DecryptString(address)
	raw, ours := strings.CutPrefix(plain, sealedAs)
	if err != nil || !ours {
		return ErrGone
	}
	var to Phone
	if err := json.Unmarshal([]byte(raw), &to); err != nil {
		return ErrGone
	}
	s, ok := r.senders[to.Kind]
	if !ok {
		return ErrUnavailable
	}
	return s.send(ctx, to, p)
}
