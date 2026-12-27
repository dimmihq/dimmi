/*
|--------------------------------------------------------------------------
| App Sign-In Controller
|--------------------------------------------------------------------------
|
| POST /app-sign-ins hands the browser's sign-in to the mobile app that
| opened the browser. The app trades the code for its own session at
| POST /sessions.
|
*/

package v1

import (
	"context"

	fhttp "github.com/dimmihq/dimmi/framework/http"

	"github.com/dimmihq/dimmi/app/actions/auth"
	appauth "github.com/dimmihq/dimmi/app/auth"
	"github.com/dimmihq/dimmi/app/http/requests"
	"github.com/dimmihq/dimmi/app/http/resources"
)

/*
AppSignInOutput answers with the way back to the app.
*/
type AppSignInOutput struct {
	Body fhttp.Resource[resources.AppSignIn]
}

/*
AppSignInController serves the app sign-in collection.
*/
type AppSignInController struct {
	Start   *auth.StartAppSignIn
	Cookies appauth.Cookies
}

/*
Store hands the browser's sign-in over to the app.
*/
func (c *AppSignInController) Store(ctx context.Context, in *requests.StoreAppSignInRequest) (*AppSignInOutput, error) {
	code, err := c.Start.Handle(ctx, auth.StartAppSignInInput{
		User: caller(ctx).User, Challenge: in.Body.Challenge, Client: clientOf(ctx, c.Cookies),
	})
	if err != nil {
		return nil, err
	}

	return &AppSignInOutput{Body: fhttp.NewResource(resources.NewAppSignIn(code, in.Body.State))}, nil
}
