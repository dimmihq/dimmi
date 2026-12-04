/*
|--------------------------------------------------------------------------
| Tool Webhooks And Traits
|--------------------------------------------------------------------------
|
| Each tool says where it delivers, how its address names the
| installation and which secret signs its deliveries, so the app routes
| and checks every tool the same way. The traits some tools add, such
| as a clearer message when an issue goes out of sight or a service a
| new incident needs, sit beside the interface, and the helpers here
| read them through any wrapper.
|
*/

package trackers

import (
	"strings"
)

/*
How a delivery's address names the installation.
*/
const (
	/*
		InstallationNone is an app-wide address that names no installation.
	*/
	InstallationNone = ""

	/*
		InstallationQuery names it in the "installation" query parameter.
	*/
	InstallationQuery = "query"

	/*
		InstallationPath names it in the {installation} path segment.
	*/
	InstallationPath = "path"
)

/*
Webhook is where a tool delivers: the route's path and name, how the
address names the installation and the app-wide secret that signs
deliveries, empty when each installation signs with its own.
*/
type Webhook struct {
	Path         string
	Name         string
	Installation string
	Secret       string
}

/*
Address is the full address an installation's tool delivers to.
*/
func (w Webhook) Address(base, installation string) string {
	switch w.Installation {
	case InstallationQuery:
		return base + w.Path + "?installation=" + installation
	case InstallationPath:
		return base + strings.ReplaceAll(w.Path, "{installation}", installation)
	}

	return base + w.Path
}

/*
Wrapper is a tracker standing in for another, such as a canned one in
development; the traits of the one it wraps still apply.
*/
type Wrapper interface {
	/*
		Unwrap returns the tracker it stands in for.
	*/
	Unwrap() Tracker
}

/*
Hider is a tool that explains in its own words why an issue went out
of the app's sight.
*/
type Hider interface {
	/*
		HiddenWarning says why the issue key, in the team named, can no
		longer be read.
	*/
	HiddenWarning(key, team string) string
}

/*
ServiceBound is a tool whose new incidents must name a service.
*/
type ServiceBound interface {
	/*
		RequiresService reports that creating needs a service.
	*/
	RequiresService() bool
}

/*
trait finds the trait on the tracker or on any tracker it wraps.
*/
func trait[T any](t Tracker) (T, bool) {
	for t != nil {
		if v, ok := t.(T); ok {
			return v, true
		}

		w, ok := t.(Wrapper)
		if !ok {
			break
		}

		t = w.Unwrap()
	}

	var zero T

	return zero, false
}

/*
HiddenWarning says why an issue can no longer be read, in the tool's
words when it has its own.
*/
func HiddenWarning(t Tracker, key, team string) string {
	if h, ok := trait[Hider](t); ok {
		return h.HiddenWarning(key, team)
	}

	return t.Label() + " no longer shows " + key + " to dimmi. It may have been deleted or moved " +
		"where the connection cannot see it."
}

/*
RequiresService reports whether the tool's new incidents need a service.
*/
func RequiresService(t Tracker) bool {
	s, ok := trait[ServiceBound](t)

	return ok && s.RequiresService()
}

/*
Owns reports whether a pasted URL points at the tool.
*/
func Owns(t Tracker, link string) bool {
	lower := strings.ToLower(link)

	for _, host := range t.Hosts() {
		if strings.Contains(lower, host) {
			return true
		}
	}

	return false
}
