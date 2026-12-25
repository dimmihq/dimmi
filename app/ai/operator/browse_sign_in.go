/*
|--------------------------------------------------------------------------
| Signing In To A Product
|--------------------------------------------------------------------------
|
| A helper may type only until it is signed in, so saying so too early
| would leave it on the sign-in page with nothing it may do. What it says
| is checked against the page: a password field, or a page that is still
| the one people sign in on, means it is not in yet.
|
*/

package operator

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"

	"github.com/dimmihq/dimmi/app/actions/products"
)

/*
finishSignIn ends the part where the helper may type, and keeps the
sign-in for the next visit.
*/
func (e *Engine) finishSignIn(ctx context.Context, s *session, _ json.RawMessage) (result, error) {
	b := s.browse
	if !b.signing {
		return e.arrived(ctx, s, "You are signed in already")
	}
	asks, err := b.window.AsksPassword(ctx)
	if err != nil {
		return result{}, err
	}
	if asks {
		return result{}, fmt.Errorf("%w: the page still asks for a password, so you are not signed in yet. If the "+
			"product refuses the account, skip every screenshot with what it says", errBadArguments)
	}
	page, err := e.page(ctx, s, 0)
	if err != nil {
		return result{}, err
	}
	if b.atSignIn() {
		return result{}, fmt.Errorf("%w: this is still the sign-in page, so you are not signed in yet. Go on with the "+
			"username, then the password.\n%s", errBadArguments, page)
	}
	b.restrict()
	stored, err := b.window.Save(ctx)
	if err == nil {
		err = e.Services.Products.Connections.SignedIn(ctx, b.conn, stored)
	}
	unsaved(ctx, "product_session_save_failed", err)
	out, err := e.arrived(ctx, s, "Signed in to "+b.conn.Name)
	b.trail, b.pointing = []products.Step{{Do: "open", Address: b.address}}, false
	return out, err
}

/*
signInPage finds a page that signs people in by its title or address.
*/
var signInPage = regexp.MustCompile(`(?i)\b(sign|log)[ _-]?in\b`)

/*
atSignIn reports whether the page is the one people sign in on, for an
account whose password was not typed yet: many products ask for the
email alone first, with no password field to tell them by.
*/
func (b *browsing) atSignIn() bool {
	return !b.entered && b.secrets.Password != "" && signInPage.MatchString(b.title+" "+b.address)
}
