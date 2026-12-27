/*
|--------------------------------------------------------------------------
| Pushes To iPhones
|--------------------------------------------------------------------------
|
| Apple takes a push over HTTP/2, signed with a token that has to be
| between twenty and sixty minutes old at most. The notification carries
| a plain line to show if the phone cannot open the real one: the app
| decrypts it before it appears. A push on the calling token rings the
| phone and is never kept for later.
|
*/

package phonepush

import (
	"context"
	"encoding/base64"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/dimmihq/dimmi/framework/clock"
	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/httpclient"
	"github.com/dimmihq/dimmi/framework/jwt"

	"github.com/dimmihq/dimmi/config"
)

const (
	appleLive        = "https://api.push.apple.com/3/device/"
	appleDevelopment = "https://api.sandbox.push.apple.com/3/device/"
	appleTokenAge    = 40 * time.Minute
)

/*
apple passes pushes to Apple.
*/
type apple struct {
	http  *httpclient.Client
	clock clock.Clock
	key   jwt.Key
	team  string
	app   string

	mu     sync.Mutex
	token  string
	signed time.Time
}

func newApple(cfg config.ApplePushConfig, client *httpclient.Client, clk clock.Clock) (*apple, error) {
	private, err := jwt.ParsePrivateKeyPEM([]byte(cfg.Key))
	if err != nil {
		return nil, fmt.Errorf("phone_push.apple.key: %w", err)
	}
	key, err := jwt.NewKey(cfg.KeyID, jwt.ES256, private)
	if err != nil {
		return nil, fmt.Errorf("phone_push.apple.key: %w", err)
	}
	return &apple{http: client, clock: clk, key: key, team: cfg.TeamID, app: cfg.AppID}, nil
}

/*
bearer is the signed token, made again before Apple finds it old. Apple
also refuses one made anew for every push.
*/
func (a *apple) bearer() (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := a.clock.Now()
	if a.token != "" && now.Sub(a.signed) < appleTokenAge {
		return a.token, nil
	}
	token, err := jwt.Sign(jwt.Claims{Issuer: a.team, IssuedAt: now}, a.key)
	if err != nil {
		return "", fmt.Errorf("sign apple push token: %w", err)
	}
	a.token, a.signed = token, now
	return token, nil
}

func (a *apple) send(ctx context.Context, to Phone, p Push) error {
	token, err := a.bearer()
	if err != nil {
		return err
	}
	host := appleLive
	if to.Development {
		host = appleDevelopment
	}
	req := a.http.New().WithHeader("Authorization", "bearer "+token)
	aps := map[string]any{
		"alert": map[string]string{"title": "dimmi", "body": "You have a new notification."},
		"sound": "default", "mutable-content": 1,
	}
	if to.Kind == KindAppleCall {
		aps = map[string]any{}
		req.WithHeader("apns-push-type", "voip").WithHeader("apns-topic", a.app+".voip").
			WithHeader("apns-priority", "10").WithHeader("apns-expiration", "0")
	} else {
		req.WithHeader("apns-push-type", "alert").WithHeader("apns-topic", a.app).
			WithHeader("apns-priority", "10").
			WithHeader("apns-expiration", strconv.FormatInt(a.clock.Now().Add(p.TTL).Unix(), 10))
		if p.Topic != "" {
			req.WithHeader("apns-collapse-id", p.Topic)
		}
	}
	res, err := req.Post(ctx, host+to.Token, map[string]any{
		"aps": aps, "dimmi": base64.StdEncoding.EncodeToString(p.Body),
	})
	if err != nil {
		return fmt.Errorf("%w: apple: %w", ErrBusy, err)
	}
	return appleOutcome(res)
}

/*
appleOutcome reads what Apple answered.
*/
func appleOutcome(res *httpclient.Response) error {
	if res.Status == fhttp.StatusOK {
		return nil
	}
	var body struct {
		Reason string `json:"reason"`
	}
	_ = res.JSON(&body)
	switch {
	case res.Status == fhttp.StatusGone, body.Reason == "BadDeviceToken", body.Reason == "DeviceTokenNotForTopic":
		return ErrGone
	case res.Status == fhttp.StatusTooManyRequests, res.Status >= fhttp.StatusInternalServerError:
		return fmt.Errorf("%w: apple: %d %s", ErrBusy, res.Status, body.Reason)
	}
	return fmt.Errorf("%w: apple: %d %s", ErrRefused, res.Status, body.Reason)
}
