/*
|--------------------------------------------------------------------------
| What A Session May Do
|--------------------------------------------------------------------------
|
| A session looks; it does not change the product. Every request the
| page makes passes here first. One to a host that is not the product's
| or a common asset host is refused, so a page cannot carry what it shows
| elsewhere, and once signed in a request that replaces, edits or deletes
| is refused too. A GraphQL change says that it is one, so it is refused
| as well. Any other POST cannot be told from a search, so it passes:
| that is why a connection uses a test account.
| When an admin says the account is there to be changed, a session may
| save too, and is refused only what deletes, pays, sends or invites.
|
*/

package browser

import (
	"cmp"
	"encoding/json"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"sync"

	fhttp "github.com/dimmihq/dimmi/framework/http"
)

/*
assetHosts are the hosts products load fonts, scripts and pictures from.
*/
func assetHosts() []string {
	return []string{
		"fonts.googleapis.com", "fonts.gstatic.com", "cdnjs.cloudflare.com", "cdn.jsdelivr.net", "unpkg.com",
		"ajax.googleapis.com", "*.cloudfront.net", "*.gravatar.com", "gravatar.com", "use.typekit.net",
		"p.typekit.net", "*.jsdelivr.net", "esm.sh", "*.bootstrapcdn.com", "use.fontawesome.com", "rsms.me",
	}
}

/*
guard decides each request of a session.
*/
type guard struct {
	hosts []string

	mu       sync.Mutex
	readOnly bool
	careful  bool
	refused  []string
}

/*
newGuard returns a guard for the hosts, with the asset hosts beside
them.
*/
func newGuard(hosts []string) *guard {
	all := make([]string, 0, len(hosts))
	for _, h := range hosts {
		all = append(all, strings.ToLower(strings.TrimSpace(h)))
	}

	return &guard{hosts: all}
}

/*
everyRequest has Chrome hold every request until it is decided.
*/
func everyRequest() params {
	return params{"patterns": []params{{"urlPattern": "*", "requestStage": "Request"}}}
}

/*
hostMatches reports whether a host is one of the list.
*/
func hostMatches(list []string, host string) bool {
	return slices.ContainsFunc(list, func(allowed string) bool {
		if under, ok := strings.CutPrefix(allowed, "*."); ok {
			return strings.HasSuffix(host, "."+under)
		}

		return host == allowed
	})
}

/*
allowsURL reports whether an address is one of the product's own.
*/
func (g *guard) allowsURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return false
	}

	return hostMatches(g.hosts, strings.ToLower(u.Hostname()))
}

/*
request is what the page asks for.
*/
type request struct {
	URL    string `json:"url"`
	Method string `json:"method"`
	Body   string `json:"postData"` //nolint:tagliatelle // Chrome's own field name.
}

/*
mutationPattern finds the changes in a GraphQL request: the name of the
operation, or of the first field when the operation has none.
*/
var mutationPattern = regexp.MustCompile(
	`"query"\s*:\s*"(?:\\[nrt]|\s)*mutation(?:\s+(\w+)|[^{]*\{(?:\\[nrt]|\s)*(\w+))`)

/*
upkeep are the words in the names of changes a page makes on its own to
keep working: renewing its session, counting visits, showing who is
there.
*/
func upkeep() []string {
	return []string{
		"token", "login", "signin", "auth", "session", "analytic", "track", "presence", "stream", "ping", "heartbeat",
		"telemetry",
	}
}

/*
mutation is the name of a GraphQL change in the request, empty when it
makes none or only keeps the page working.
*/
func (r request) mutation() string {
	for _, m := range mutationPattern.FindAllStringSubmatch(r.Body, -1) {
		name := m[1] + m[2]
		if !slices.ContainsFunc(upkeep(), func(w string) bool { return strings.Contains(strings.ToLower(name), w) }) {
			return name
		}
	}

	return ""
}

/*
allows decides a request. An asset host may only be read from.
*/
func (g *guard) allows(r request) bool {
	u, err := url.Parse(r.URL)
	if err != nil {
		return false
	}

	if u.Scheme == "data" || u.Scheme == "blob" || u.Scheme == "about" {
		return true
	}

	host := strings.ToLower(u.Hostname())
	reads := r.Method == fhttp.MethodGet || r.Method == fhttp.MethodHead || r.Method == fhttp.MethodOptions

	if !hostMatches(g.hosts, host) {
		return reads && hostMatches(assetHosts(), host)
	}

	g.mu.Lock()
	defer g.mu.Unlock()

	if reads {
		return true
	}

	if what := g.refuses(r, u.Path); what != "" {
		g.refused = append(g.refused, what)

		return false
	}

	return true
}

/*
risky are the words in the name or address of a change that cannot be
taken back, reaches other people or costs money.
*/
func risky() []string {
	return []string{
		"delete", "destroy", "erase", "invit", "send", "payment", "charge", "checkout", "purchase", "subscribe",
		"billing", "password", "apikey", "api_key", "api-key",
	}
}

/*
refuses names a change the session may not make, empty when it may.
*/
func (g *guard) refuses(r request, path string) string {
	name := r.mutation()
	what := cmp.Or(name, r.Method+" "+path)

	switch {
	case g.careful:
		at := strings.ToLower(cmp.Or(name, path))
		if r.Method == fhttp.MethodDelete || slices.ContainsFunc(risky(), func(w string) bool {
			return strings.Contains(at, w)
		}) {
			return what
		}
	case g.readOnly && (name != "" || r.Method != fhttp.MethodPost):
		return what
	}

	return ""
}

/*
takeRefused returns the changes refused since it was last asked.
*/
func (g *guard) takeRefused() []string {
	g.mu.Lock()
	defer g.mu.Unlock()

	out := g.refused
	g.refused = nil

	return out
}

/*
decide lets a held request go or refuses it.
*/
func (s *Session) decide(m message) {
	var in struct {
		ID      string  `json:"requestId"` //nolint:tagliatelle // Chrome's own field name.
		Request request `json:"request"`
	}

	_ = json.Unmarshal(m.Params, &in)

	if s.guard.allows(in.Request) {
		s.later(m.Session, "Fetch.continueRequest", params{"requestId": in.ID})

		return
	}

	s.later(m.Session, "Fetch.failRequest", params{"requestId": in.ID, "errorReason": "BlockedByClient"})
}

/*
ReadOnly refuses, from now on, every request that edits or deletes.
*/
func (s *Session) ReadOnly() {
	s.guard.mu.Lock()
	defer s.guard.mu.Unlock()

	s.guard.readOnly = true
}

/*
Careful refuses, from now on, what deletes, pays, sends or invites, and
lets every other change through.
*/
func (s *Session) Careful() {
	s.guard.mu.Lock()
	defer s.guard.mu.Unlock()

	s.guard.careful = true
}
