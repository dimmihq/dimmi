/*
|--------------------------------------------------------------------------
| Require Card
|--------------------------------------------------------------------------
|
| A workspace on dimmi Cloud that started owing money without a card has
| its dashboard closed until a card is added. Once the workspace is
| known, this middleware refuses the dashboard's requests with
| card_required, so the app shows the add-card screen. Billing stays
| open, since that is where a card is added, and so do the workspace
| and the caller themselves, which the app reads to draw that screen.
| Access tokens, the messenger and everything else customers see are
| never held.
|
*/

package middleware

import (
	fhttp "github.com/dimmihq/dimmi/framework/http"

	appauth "github.com/dimmihq/dimmi/app/auth"
	"github.com/dimmihq/dimmi/app/auth/authz"
	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/exceptions"
)

/*
RequireCard returns the middleware that refuses a dashboard request
while the workspace waits for a card. Without a gate, as on an install
that does not bill, it lets every request through.
*/
func RequireCard(gate contracts.CardGate, errs fhttp.Errors) fhttp.Middleware {
	return func(next fhttp.Handler) fhttp.Handler {
		if gate == nil {
			return next
		}

		return fhttp.HandlerFunc(func(w fhttp.ResponseWriter, r *fhttp.Request) {
			if !held(r) {
				next.ServeHTTP(w, r)

				return
			}

			m, _ := authz.CurrentMembership(r.Context())

			required, err := gate.CardRequired(r.Context(), m.Workspace.ID)
			if err != nil {
				errs.Render(w, r, err)

				return
			}

			if required {
				errs.Render(w, r, exceptions.ErrCardRequired)

				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

/*
held reports whether the request is one the card gate holds: the
dashboard's own, outside billing and the reads that draw the add-card
screen.
*/
func held(r *fhttp.Request) bool {
	if p, _ := appauth.CurrentPrincipal(r.Context()); p == nil || !p.IsFirstParty() {
		return false
	}

	if billing(r.URL.Path) {
		return false
	}

	read := r.Method == fhttp.MethodGet || r.Method == fhttp.MethodHead

	return !read || (r.URL.Path != "/api/v1/workspace" && r.URL.Path != "/api/v1/me")
}
