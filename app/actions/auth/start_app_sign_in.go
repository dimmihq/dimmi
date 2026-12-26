/*
|--------------------------------------------------------------------------
| Start App Sign-In
|--------------------------------------------------------------------------
|
| The mobile app signs people in through the browser when the way in is
| a page of someone else's, such as Google's or a company's identity
| provider. Once the person is signed in there and agrees, the browser
| hands the app a one-time code. The code alone is worth nothing: only
| the app that opened the browser knows the secret behind the challenge
| it came with.
|
*/

package auth

import (
	"context"
	"time"

	"github.com/dimmihq/dimmi/framework/session"

	appauth "github.com/dimmihq/dimmi/app/auth"
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/models"
)

/*
appSignInTTL is how long the app has to use its code, which it does the
moment the browser opens it.
*/
const appSignInTTL = 2 * time.Minute

/*
StartAppSignInInput is the signed-in user, the challenge of the app that
opened the browser, and the browser.
*/
type StartAppSignInInput struct {
	User      models.User
	Challenge string
	Client    appauth.Client
}

/*
appSignInData is what a code remembers: the challenge its app must
answer, and how the browser it came from was signed in.
*/
type appSignInData struct {
	Challenge    string     `json:"challenge"`
	Methods      []string   `json:"methods"`
	ConnectionID string     `json:"connection_id"`
	Domain       string     `json:"domain"`
	Session      HandedOver `json:"session"`
}

/*
StartAppSignIn issues the code that hands the browser's sign-in to the
mobile app.

Rules:
  - The code lives two minutes, works once, and only for the app that
    can answer the challenge.
  - It remembers how the browser signed in, so the app's session never
    counts as fresher or lasts longer than the browser's.

Errors: a wrapped database error.
*/
type StartAppSignIn struct {
	Tokens *appauth.OneTimeTokens
}

/*
Handle issues the code.
*/
func (a *StartAppSignIn) Handle(ctx context.Context, in StartAppSignInInput) (string, error) {
	s, ok := session.From(ctx)
	if !ok {
		return "", errNoSession
	}

	record := s.Record()

	issued, err := a.Tokens.Issue(ctx, appauth.Issue{
		Purpose: enums.OneTimePurposeAppSignIn, UserID: &in.User.ID, Email: in.User.Email,
		Data: map[string]any{
			"challenge": in.Challenge, "methods": record.AuthMethods,
			"connection_id": record.ConnectionID.String(), "domain": record.AuthDomain,
			"session": HandedOver{
				AuthenticatedAt: record.AuthenticatedAt, ConfirmedAt: record.ConfirmedAt, ExpiresAt: record.ExpiresAt,
			},
		},
		Client: in.Client, TTL: appSignInTTL, Live: appauth.MaxSecretAttempts,
	})
	if err != nil {
		return "", err
	}

	return issued.Token, nil
}
