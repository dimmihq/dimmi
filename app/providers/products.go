package providers

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"github.com/dimmihq/dimmi/framework/httpclient"

	"github.com/dimmihq/dimmi/app"
	"github.com/dimmihq/dimmi/app/actions/products"
	"github.com/dimmihq/dimmi/app/ai/operator"
	"github.com/dimmihq/dimmi/app/integrations/browser"
)

/*
errBrowserURL refuses a browser address that is no address.
*/
var errBrowserURL = errors.New("ai.knowledge.browser_url is not an address such as http://localhost:9222")

/*
bootProducts builds the connections to customers' products and the
screenshots taken of them.
*/
func bootProducts(a *app.App) error {
	launcher, err := browserLauncher(a)
	if err != nil {
		return err
	}
	if err := bootVideos(a); err != nil {
		return err
	}
	a.Actions.Products = &app.ProductActions{
		Connections: &products.Connections{DB: a.DB, Clock: a.Clock, Keys: a.Keys, HTTP: a.HTTP},
		Captures:    &products.Captures{DB: a.DB, Clock: a.Clock, Images: a.Actions.HelpImages},
		Browser:     launcher,
	}
	return nil
}

/*
browserLauncher opens the install's own Chrome when it names one, and
Cloudflare's otherwise. The install's Chrome is usually on its own
network, which outbound calls may not reach, so it gets a client of its
own that may reach that one address.
*/
func browserLauncher(a *app.App) (*browser.Launcher, error) {
	cfg := a.Config.AI.Knowledge
	out := &browser.Launcher{
		HTTP: a.HTTP, Clock: a.Clock, URL: cfg.BrowserURL, Token: cfg.CloudflareAPIToken,
		AccountID: cfg.CloudflareAccountID,
	}
	if cfg.BrowserURL == "" {
		return out, nil
	}
	u, err := url.Parse(cfg.BrowserURL)
	if err != nil || u.Host == "" {
		return nil, errBrowserURL
	}
	out.HTTP, err = reaching(a, u)
	return out, err
}

/*
reaching is an HTTP client that may also call one address on the
install's own network.
*/
func reaching(a *app.App, u *url.URL) (*httpclient.Client, error) {
	own := a.Application.Config.HTTPClient
	own.AllowHosts = append([]string{hostPort(u)}, own.AllowHosts...)
	return httpclient.New(own)
}

/*
hostPort is the address's host and port, the port its scheme implies
when it names none.
*/
func hostPort(u *url.URL) string {
	switch {
	case u.Port() != "":
		return u.Host
	case u.Scheme == "https", u.Scheme == "wss":
		return strings.TrimSuffix(u.Host, ":") + ":443"
	default:
		return strings.TrimSuffix(u.Host, ":") + ":80"
	}
}

/*
browsers opens the windows Operator works in.
*/
type browsers struct {
	*browser.Launcher
}

/*
Open opens a fresh private window.
*/
func (b browsers) Open(ctx context.Context, opts browser.Options) (operator.Window, error) {
	s, err := b.Launcher.Open(ctx, opts)
	if err != nil {
		return nil, err
	}
	return s, nil
}

/*
operatorProducts is what Operator takes screenshots through.
*/
func operatorProducts(a *app.App) *operator.Products {
	p := a.Actions.Products
	return &operator.Products{
		Connections: p.Connections, Captures: p.Captures, Browser: browsers{p.Browser}, Keys: a.Keys,
		HourMicros: a.Config.AI.Knowledge.CloudflareBrowserHourMicros,
	}
}
