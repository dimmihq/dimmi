/*
|--------------------------------------------------------------------------
| Pushes To Android Phones
|--------------------------------------------------------------------------
|
| Google takes a push over Firebase Cloud Messaging, with an access token
| a service account trades its signature for. The push carries only data,
| so the app wakes, decrypts it and shows the notification itself. Each
| push shows something, which is what Google asks of high priority.
|
*/

package phonepush

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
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
	googleTokenURL = "https://oauth2.googleapis.com/token" //nolint:gosec // an address, not a credential
	googleSendURL  = "https://fcm.googleapis.com/v1/projects/%s/messages:send"
	googleScope    = "https://www.googleapis.com/auth/firebase.messaging"
	googleGrant    = "urn:ietf:params:oauth:grant-type:jwt-bearer"
)

/*
google passes pushes to Google.
*/
type google struct {
	http    *httpclient.Client
	clock   clock.Clock
	key     jwt.Key
	account string
	project string

	mu      sync.Mutex
	token   string
	expires time.Time
}

func newGoogle(cfg config.GoogleCloudPushConfig, client *httpclient.Client, clk clock.Clock) (*google, error) {
	var account struct {
		Project string `json:"project_id"`
		KeyID   string `json:"private_key_id"`
		Key     string `json:"private_key"`
		Email   string `json:"client_email"`
	}
	if err := json.Unmarshal([]byte(cfg.ServiceAccount), &account); err != nil {
		return nil, errors.New("phone_push.google.service_account: not a service account's JSON key")
	}
	if account.Project == "" || account.Email == "" {
		return nil, errors.New("phone_push.google.service_account: not a service account's JSON key")
	}
	private, err := jwt.ParsePrivateKeyPEM([]byte(account.Key))
	if err != nil {
		return nil, fmt.Errorf("phone_push.google.service_account: %w", err)
	}
	key, err := jwt.NewKey(account.KeyID, jwt.RS256, private)
	if err != nil {
		return nil, fmt.Errorf("phone_push.google.service_account: %w", err)
	}
	return &google{http: client, clock: clk, key: key, account: account.Email, project: account.Project}, nil
}

/*
access is the token pushes are sent with, traded again a minute before it
runs out.
*/
func (g *google) access(ctx context.Context) (string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := g.clock.Now()
	if g.token != "" && now.Before(g.expires) {
		return g.token, nil
	}
	assertion, err := jwt.Sign(jwt.Claims{
		Issuer: g.account, Audience: []string{googleTokenURL}, IssuedAt: now, Expiry: now.Add(time.Hour),
		Extra: map[string]any{"scope": googleScope},
	}, g.key)
	if err != nil {
		return "", fmt.Errorf("sign google assertion: %w", err)
	}
	res, err := g.http.New().WithHeader("Content-Type", "application/x-www-form-urlencoded").
		Post(ctx, googleTokenURL, url.Values{"grant_type": {googleGrant}, "assertion": {assertion}}.Encode())
	if err != nil {
		return "", fmt.Errorf("%w: google sign-in: %w", ErrBusy, err)
	}
	var body struct {
		Token   string `json:"access_token"`
		Seconds int    `json:"expires_in"`
	}
	if err := res.JSON(&body); err != nil || res.Status != fhttp.StatusOK || body.Token == "" {
		return "", fmt.Errorf("%w: google sign-in: %d", ErrRefused, res.Status)
	}
	g.token, g.expires = body.Token, now.Add(time.Duration(body.Seconds)*time.Second-time.Minute)
	return g.token, nil
}

func (g *google) send(ctx context.Context, to Phone, p Push) error {
	token, err := g.access(ctx)
	if err != nil {
		return err
	}
	android := map[string]any{"priority": "HIGH", "ttl": strconv.Itoa(int(p.TTL.Seconds())) + "s"}
	if p.Topic != "" {
		android["collapse_key"] = p.Topic
	}
	res, err := g.http.New().WithToken(token).Post(ctx, fmt.Sprintf(googleSendURL, g.project), map[string]any{
		"message": map[string]any{
			"token": to.Token, "android": android,
			"data": map[string]string{"dimmi": base64.StdEncoding.EncodeToString(p.Body)},
		},
	})
	if err != nil {
		return fmt.Errorf("%w: google: %w", ErrBusy, err)
	}
	return googleOutcome(res)
}

/*
googleOutcome reads what Google answered. A token of another project is
as good as gone.
*/
func googleOutcome(res *httpclient.Response) error {
	switch {
	case res.Status == fhttp.StatusOK:
		return nil
	case res.Status == fhttp.StatusNotFound, googleCode(res) == "SENDER_ID_MISMATCH":
		return ErrGone
	case res.Status == fhttp.StatusTooManyRequests, res.Status >= fhttp.StatusInternalServerError:
		return fmt.Errorf("%w: google: %d", ErrBusy, res.Status)
	}
	return fmt.Errorf("%w: google: %d %s", ErrRefused, res.Status, googleCode(res))
}

func googleCode(res *httpclient.Response) string {
	var body struct {
		Error struct {
			Details []struct {
				Code string `json:"errorCode"` //nolint:tagliatelle // Google's own field name.
			} `json:"details"`
		} `json:"error"`
	}
	_ = res.JSON(&body)
	for _, d := range body.Error.Details {
		if d.Code != "" {
			return d.Code
		}
	}
	return ""
}
