/*
|--------------------------------------------------------------------------
| Launching A Browser
|--------------------------------------------------------------------------
|
| A browser comes from Cloudflare's Browser Run, which starts one per
| session and bills it by the hour, or from a Chrome the install runs
| itself, named by its DevTools address. Either way a session opens its
| own private window, so nothing one workspace signed in to is there for
| the next.
|
*/

package browser

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/dimmihq/dimmi/framework/clock"
	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/httpclient"
	"github.com/dimmihq/dimmi/framework/websocket"
)

/*
ErrNotConfigured means the install has no browser to open.
*/
var ErrNotConfigured = errors.New("browser: no browser is set up on this install")

/*
Where Cloudflare's browsers are, how long one may sit idle before it is
stopped, and how long opening one may take.
*/
const (
	cloudflareAPI  = "https://api.cloudflare.com/client/v4/accounts/"
	cloudflareIdle = 3 * time.Minute
	openTimeout    = 45 * time.Second
)

/*
Service names, for the usage a session is billed under.
*/
const (
	ServiceCloudflare = "cloudflare:browser-run"
	ServiceOwn        = "own:chrome"
)

/*
Launcher opens browsers. URL is the DevTools address of the install's
own Chrome, such as http://localhost:9222, and wins when it is set;
otherwise Token opens one at Cloudflare, in the account it reaches unless
AccountID names it.
*/
type Launcher struct {
	HTTP      *httpclient.Client
	Clock     clock.Clock
	URL       string
	Token     string
	AccountID string

	mu sync.Mutex
}

/*
Options say how a session looks and where it may go. Hosts are the
hosts it may reach, each "example.com" or "*.example.com" for every
host under it. Width and Height are the window in CSS pixels, drawn at
Scale. Locale and TimeZone are what the page is told, when set. Hand,
when set, moves the mouse of a session that is filmed, and Acts is
called twice for each step: the moment it takes effect, and once it is
done, before the page has answered.
*/
type Options struct {
	Hosts    []string
	Width    int
	Height   int
	Scale    float64
	Locale   string
	TimeZone string
	Hand     Hand
	Acts     func(done bool)
}

/*
Configured reports whether there is a browser to open.
*/
func (l *Launcher) Configured() bool {
	return l != nil && (l.URL != "" || l.Token != "")
}

/*
Open starts a session in a fresh private window.
*/
func (l *Launcher) Open(ctx context.Context, opts Options) (*Session, error) {
	if !l.Configured() {
		return nil, ErrNotConfigured
	}

	ctx, cancel := context.WithTimeout(ctx, openTimeout)
	defer cancel()

	ws, service, err := l.dial(ctx, opts)
	if err != nil {
		return nil, err
	}

	s := newSession(opts, l.Clock)
	s.Service = service
	s.conn = newConn(ctx, ws, s.event)

	if err := s.start(ctx); err != nil {
		s.Close(ctx)

		return nil, err
	}

	return s, nil
}

/*
account is the Cloudflare account to open a browser in, found once from
the token when none is named.
*/
func (l *Launcher) account(ctx context.Context) (string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.AccountID != "" {
		return l.AccountID, nil
	}

	resp, err := l.HTTP.New().WithToken(l.Token).Accept("application/json").
		Get(ctx, strings.TrimSuffix(cloudflareAPI, "/"))
	if err != nil {
		return "", fmt.Errorf("cloudflare accounts: %w", err)
	}

	var answer struct {
		Result []struct {
			ID string `json:"id"`
		} `json:"result"`
	}
	if err := resp.JSON(&answer); err != nil || len(answer.Result) == 0 {
		return "", fmt.Errorf("%w: the Cloudflare token reaches no account", ErrNotConfigured)
	}

	l.AccountID = answer.Result[0].ID

	return l.AccountID, nil
}

/*
dial connects to the browser and names the service it is billed under.
*/
func (l *Launcher) dial(ctx context.Context, opts Options) (*websocket.Conn, string, error) {
	if l.URL != "" {
		address, err := l.debuggerAddress(ctx)
		if err != nil {
			return nil, "", err
		}

		ws, err := websocket.Dial(ctx, address, websocket.Options{HTTP: l.HTTP, ReadLimit: maxMessage})

		return ws, ServiceOwn, err
	}

	account, err := l.account(ctx)
	if err != nil {
		return nil, "", err
	}

	header := fhttp.Header{}
	header.Set("Authorization", "Bearer "+l.Token)
	header.Set("Cf-Brapi-Guardrails", guardrails(opts.Hosts))

	address := fmt.Sprintf("%s%s/browser-run/devtools/browser?keep_alive=%d",
		strings.Replace(cloudflareAPI, "https://", "wss://", 1), url.PathEscape(account), cloudflareIdle.Milliseconds())
	ws, err := websocket.Dial(ctx, address, websocket.Options{HTTP: l.HTTP, Header: header, ReadLimit: maxMessage})

	return ws, ServiceCloudflare, err
}

/*
guardrails is the header that has Cloudflare itself refuse every host
the session may not reach.
*/
func guardrails(hosts []string) string {
	raw, _ := json.Marshal(map[string]any{"allowedDomains": hosts, "allowedDomainSets": []string{"common-cdns"}})

	return base64.RawURLEncoding.EncodeToString(raw)
}

/*
debuggerAddress asks the install's own Chrome for the WebSocket it
listens on, unless the setting already names one.
*/
func (l *Launcher) debuggerAddress(ctx context.Context) (string, error) {
	if strings.HasPrefix(l.URL, "ws://") || strings.HasPrefix(l.URL, "wss://") {
		return l.URL, nil
	}

	resp, err := l.HTTP.New().Get(ctx, strings.TrimRight(l.URL, "/")+"/json/version")
	if err != nil {
		return "", fmt.Errorf("find the browser: %w", err)
	}

	var version map[string]string
	if err := resp.JSON(&version); err != nil {
		return "", fmt.Errorf("find the browser: %w", err)
	}

	address := version["webSocketDebuggerUrl"]
	if address == "" {
		return "", fmt.Errorf("find the browser: %w", ErrNotConfigured)
	}

	return address, nil
}
