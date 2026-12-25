/*
|--------------------------------------------------------------------------
| Browser Session
|--------------------------------------------------------------------------
|
| One private window on one product. The session follows what the page
| is loading, so a step ends when the page has settled and not after a
| guessed wait, and keeps everything in one tab: a link that would open
| another opens here, where the next step can see it.
|
*/

package browser

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/dimmihq/dimmi/framework/clock"
)

/*
How long the page must be quiet to count as settled, how often that is
looked at, the longest a step waits for it, and the longest one
navigation may take.
*/
const (
	quietFor    = 500 * time.Millisecond
	quietPoll   = 100 * time.Millisecond
	settleMax   = 12 * time.Second
	navigateMax = 30 * time.Second
	closeMax    = 5 * time.Second
)

/*
ErrNavigation means a page did not open.
*/
var ErrNavigation = errors.New("browser: the page did not open")

/*
Session is one open window. It is used by one caller at a time. Service
names what it is billed under.
*/
type Session struct {
	Service string

	conn    *conn
	clock   clock.Clock
	opts    Options
	started time.Time
	page    string
	context string
	target  string
	guard   *guard
	refs    *references

	/* Whether the mouse button is down. */
	held bool

	mu       sync.Mutex
	loading  map[string]time.Time
	lastLoad time.Time
	status   int
	dialog   string
}

/*
newSession returns a session that is not connected yet.
*/
func newSession(opts Options, c clock.Clock) *Session {
	return &Session{
		opts: opts, clock: c, started: c.Now(), guard: newGuard(opts.Hosts), refs: newReferences(),
		loading: map[string]time.Time{},
	}
}

/*
oneTab keeps the page in one tab and stamps every change of the page,
which settling waits on. It runs before the page's own code.
*/
const oneTab = `(() => {
  window.open = (url) => { if (url) location.assign(url); return null; };
  addEventListener("click", (e) => {
    const link = e.composedPath().find((n) => n.tagName === "A" || n.tagName === "FORM");
    if (link && link.target && link.target !== "_self") link.target = "_self";
  }, true);
  window.__settledAt = performance.now();
  new MutationObserver(() => { window.__settledAt = performance.now(); })
    .observe(document, { subtree: true, childList: true, characterData: true, attributes: true });
})()`

/*
start opens the page the session works on.
*/
func (s *Session) start(ctx context.Context) error {
	target := s.openTarget
	if s.opts.Hand != nil {
		target = s.onlyTarget
	}

	if err := target(ctx); err != nil {
		return err
	}

	var attached struct {
		ID string `json:"sessionId"` //nolint:tagliatelle // Chrome's own field name.
	}

	err := s.conn.call(ctx, command{method: "Target.attachToTarget", params: params{
		"targetId": s.target, "flatten": true,
	}}, &attached)
	if err != nil {
		return err
	}

	s.mu.Lock()
	s.page = attached.ID
	s.mu.Unlock()

	return s.prepare(ctx)
}

/*
openTarget opens a private window and its page.
*/
func (s *Session) openTarget(ctx context.Context) error {
	var window struct {
		ID string `json:"browserContextId"` //nolint:tagliatelle // Chrome's own field name.
	}

	if err := s.conn.call(ctx, command{method: "Target.createBrowserContext"}, &window); err != nil {
		return err
	}

	s.context = window.ID

	var target struct {
		ID string `json:"targetId"` //nolint:tagliatelle // Chrome's own field name.
	}

	err := s.conn.call(ctx, command{method: "Target.createTarget", params: params{
		"url": "about:blank", "browserContextId": s.context, "width": s.opts.Width, "height": s.opts.Height,
	}}, &target)
	if err != nil {
		return err
	}

	s.target = target.ID

	return nil
}

/*
onlyTarget takes over the page a browser was started with. A session
that is filmed has the browser to itself, and its one window is the only
one that covers the screen without a word from Chrome about it.
*/
func (s *Session) onlyTarget(ctx context.Context) error {
	var open struct {
		Targets []struct {
			ID   string `json:"targetId"` //nolint:tagliatelle // Chrome's own field name.
			Type string `json:"type"`
		} `json:"targetInfos"` //nolint:tagliatelle // Chrome's own field name.
	}

	if err := s.conn.call(ctx, command{method: "Target.getTargets"}, &open); err != nil {
		return err
	}

	for _, t := range open.Targets {
		if t.Type == "page" {
			s.target = t.ID

			return nil
		}
	}

	return ErrClosed
}

/*
prepare turns on what a session follows and sets how its page looks:
the window's size, no scroll bars and as little motion as the page
allows, so a picture is the same each time it is taken.
*/
func (s *Session) prepare(ctx context.Context) error {
	setup := []command{
		{method: "Page.enable"},
		{method: "Runtime.enable"},
		{method: "DOM.enable"},
		{method: "Accessibility.enable"},
		{method: "Network.enable"},
		{method: "Network.setBypassServiceWorker", params: params{"bypass": true}},
		{method: "Fetch.enable", params: everyRequest()},
		{method: "Target.setAutoAttach", params: params{
			"autoAttach": true, "waitForDebuggerOnStart": true, "flatten": true,
		}},
		{method: "Page.addScriptToEvaluateOnNewDocument", params: params{"source": oneTab}},
		{method: "Emulation.setScrollbarsHidden", params: params{"hidden": true}},
	}

	look := []params{{"name": "prefers-color-scheme", "value": "light"}}

	if s.opts.Hand == nil {
		look = append(look, params{"name": "prefers-reduced-motion", "value": "reduce"})
		setup = append(setup, command{method: "Emulation.setDeviceMetricsOverride", params: params{
			"width": s.opts.Width, "height": s.opts.Height, "deviceScaleFactor": s.opts.Scale, "mobile": false,
		}})
	}

	setup = append(setup, command{method: "Emulation.setEmulatedMedia", params: params{"features": look}})

	if s.opts.Locale != "" {
		setup = append(setup, command{method: "Emulation.setLocaleOverride", params: params{"locale": s.opts.Locale}})
	}

	if s.opts.TimeZone != "" {
		zone := params{"timezoneId": s.opts.TimeZone}
		setup = append(setup, command{method: "Emulation.setTimezoneOverride", params: zone})
	}

	for _, cmd := range setup {
		if err := s.do(ctx, cmd.method, cmd.params, nil); err != nil {
			return err
		}
	}

	return nil
}

/*
do calls a method of the page.
*/
func (s *Session) do(ctx context.Context, method string, p params, out any) error {
	return s.conn.call(ctx, command{session: s.page, method: method, params: p}, out)
}

/*
event follows what Chrome says on its own: requests to let through or
refuse, frames and workers that start, dialogs, and what is loading.
*/
func (s *Session) event(m message) {
	switch m.Method {
	case "Fetch.requestPaused":
		s.decide(m)
	case "Target.attachedToTarget":
		s.admit(m)
	case "Page.javascriptDialogOpening":
		s.dismiss(m)
	case "Network.requestWillBeSent", "Network.loadingFinished", "Network.loadingFailed", "Network.responseReceived":
		s.follow(m)
	}
}

/*
later sends a command an event calls for, without waiting for its
answer.
*/
func (s *Session) later(session, method string, p params) {
	s.conn.post(command{session: session, method: method, params: p})
}

/*
admit puts a frame or worker the page started under the same guard
before it runs.
*/
func (s *Session) admit(m message) {
	var in struct {
		ID string `json:"sessionId"` //nolint:tagliatelle // Chrome's own field name.
	}

	_ = json.Unmarshal(m.Params, &in)

	s.mu.Lock()
	page := s.page
	s.mu.Unlock()

	if in.ID == "" || in.ID == page || m.Session == "" {
		return
	}

	s.later(in.ID, "Fetch.enable", everyRequest())
	s.later(in.ID, "Runtime.runIfWaitingForDebugger", nil)
}

/*
dismiss answers a dialog with no, and keeps what it said for the next
look at the page: a product asks "are you sure" before something that
must not happen here.
*/
func (s *Session) dismiss(m message) {
	var in struct {
		Message string `json:"message"`
	}

	_ = json.Unmarshal(m.Params, &in)

	s.mu.Lock()
	s.dialog = in.Message
	s.mu.Unlock()

	s.later(m.Session, "Page.handleJavaScriptDialog", params{"accept": false})
}

/*
follow keeps the requests the page waits on, and how its own document
was answered. Streams never end, so they are not waited on.
*/
func (s *Session) follow(m message) {
	var in struct {
		ID       string `json:"requestId"` //nolint:tagliatelle // Chrome's own field name.
		Type     string `json:"type"`
		Response struct {
			Status int `json:"status"`
		} `json:"response"`
	}

	_ = json.Unmarshal(m.Params, &in)

	s.mu.Lock()
	defer s.mu.Unlock()

	switch m.Method {
	case "Network.requestWillBeSent":
		if in.Type == "EventSource" || in.Type == "WebSocket" || in.Type == "Ping" || in.Type == "Media" {
			return
		}

		s.loading[in.ID] = s.clock.Now()
	case "Network.responseReceived":
		if in.Type == "Document" && m.Session == s.page {
			s.status = in.Response.Status
		}

		if in.Type != "EventSource" {
			return
		}

		delete(s.loading, in.ID)
	default:
		delete(s.loading, in.ID)
	}

	s.lastLoad = s.clock.Now()
}

/*
quiet reports whether nothing the page asked for is still on its way. A
request older than the longest wait is a poll that never answers.
*/
func (s *Session) quiet() bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.clock.Now()
	for _, since := range s.loading {
		if now.Sub(since) < settleMax/2 {
			return false
		}
	}

	return now.Sub(s.lastLoad) >= quietFor
}

/*
settle waits until the page has stopped loading and changing, or until
it has had long enough.
*/
func (s *Session) settle(ctx context.Context) error {
	deadline := s.clock.Now().Add(settleMax)

	for s.clock.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for the page: %w", ctx.Err())
		case <-s.conn.done:
			return ErrClosed
		case <-s.clock.After(quietPoll):
		}

		if !s.quiet() {
			continue
		}

		still, err := s.still(ctx)
		if err != nil && ctx.Err() != nil {
			return err
		}

		if still {
			return nil
		}
	}

	return nil
}

/*
still reports whether the page has loaded and has not changed for a
moment. A page that ticks every second, like one with a clock, is waited
on only until the longest wait, and so is one with nothing on it yet: an
app that is starting shows no words, fields or pictures.
*/
func (s *Session) still(ctx context.Context) (bool, error) {
	var ok bool

	err := s.evaluate(ctx, fmt.Sprintf(`document.readyState === "complete" && document.fonts.status === "loaded" &&
Boolean(document.body?.innerText.trim() || document.querySelector("input, button, img, canvas, iframe")) &&
performance.now() - (window.__settledAt || 0) > %d`, quietFor.Milliseconds()), &ok)

	return ok, err
}

/*
evaluate runs an expression in the page and reads its value.
*/
func (s *Session) evaluate(ctx context.Context, expression string, out any) error {
	var answer struct {
		Result struct {
			Value json.RawMessage `json:"value"`
		} `json:"result"`
		Exception json.RawMessage `json:"exceptionDetails"` //nolint:tagliatelle // Chrome's own field name.
	}

	err := s.do(ctx, "Runtime.evaluate", params{
		"expression": expression, "returnByValue": true, "awaitPromise": true,
	}, &answer)
	if err != nil {
		return err
	}

	if len(answer.Exception) > 0 {
		return fmt.Errorf("run in the page: %s", string(answer.Exception))
	}

	if out == nil || len(answer.Result.Value) == 0 {
		return nil
	}

	if err := json.Unmarshal(answer.Result.Value, out); err != nil {
		return fmt.Errorf("read from the page: %w", err)
	}

	return nil
}

/*
Goto opens an address and waits for it to settle.
*/
func (s *Session) Goto(ctx context.Context, address string) error {
	if !s.guard.allowsURL(address) {
		return fmt.Errorf("%w: %s is not one of the product's addresses", ErrNavigation, address)
	}

	s.mu.Lock()
	s.status = 0
	s.mu.Unlock()

	loading, cancel := context.WithTimeout(ctx, navigateMax)
	defer cancel()

	var out struct {
		Error string `json:"errorText"` //nolint:tagliatelle // Chrome's own field name.
	}

	if err := s.do(loading, "Page.navigate", params{"url": address}, &out); err != nil {
		return err
	}

	if out.Error != "" {
		return fmt.Errorf("%w: %s", ErrNavigation, strings.TrimPrefix(out.Error, "net::"))
	}

	return s.settle(ctx)
}

/*
Billed is the service the browser's time is billed under, and how long
it has been open.
*/
func (s *Session) Billed() (service string, open time.Duration) {
	return s.Service, s.clock.Now().Sub(s.started)
}

/*
Close ends the window and what was signed in to in it.
*/
func (s *Session) Close(ctx context.Context) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), closeMax)
	defer cancel()

	if s.Service == ServiceCloudflare {
		_ = s.conn.call(ctx, command{method: "Browser.close"}, nil)
	} else if s.context != "" {
		_ = s.conn.call(ctx, command{method: "Target.disposeBrowserContext", params: params{
			"browserContextId": s.context,
		}}, nil)
	}

	s.conn.close()
}
