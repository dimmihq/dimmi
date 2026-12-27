/*
|--------------------------------------------------------------------------
| Complete App Sign-In
|--------------------------------------------------------------------------
|
| The mobile app trades the code the browser handed it for a session of
| its own. The person already passed every step in the browser, their
| second factor included, so nothing is asked again. The session counts
| as signed in by the same methods and at the same moment as the
| browser's, so whatever a workspace requires of a sign-in still holds.
|
*/

package auth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/hashing"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/ratelimit"

	appauth "github.com/dimmihq/dimmi/app/auth"
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/models"
)

/*
CompleteAppSignInInput is the code the browser handed over, the secret
behind the app's challenge, and the app.
*/
type CompleteAppSignInInput struct {
	Code     string
	Verifier string
	Client   appauth.Client
}

/*
CompleteAppSignIn signs the mobile app in with a browser's code.

Rules:
  - At most ten tries a minute from one address.
  - A code works once. One sent with the wrong secret is used up, since
    only a thief sends it.
  - The session takes its methods and times from the browser's.

Errors: [exceptions.ErrInvalidCode], [exceptions.ErrTooManyAttempts],
those of [StartSession] and [LoadMe], or a wrapped error.
*/
type CompleteAppSignIn struct {
	DB           *database.DB
	Limiter      *ratelimit.Limiter
	Tokens       *appauth.OneTimeTokens
	StartSession *StartSession
	LoadMe       *LoadMe
}

/*
Handle checks the code and starts the app's session.
*/
func (a *CompleteAppSignIn) Handle(ctx context.Context, in CompleteAppSignInInput) (SignedIn, error) {
	err := appauth.Throttle(ctx, a.Limiter, appauth.Rate{
		Key: "app_sign_in:redeem:" + in.Client.IP, Limit: 10, Window: time.Minute,
	})
	if err != nil {
		return SignedIn{}, err
	}

	user, data, err := a.redeem(ctx, in)
	if err != nil {
		return SignedIn{}, err
	}

	connection, err := ids.Parse(data.ConnectionID)
	if err != nil {
		return SignedIn{}, fmt.Errorf("read app sign-in connection: %w", err)
	}

	started, err := a.StartSession.Handle(ctx, StartSessionInput{
		User: user, Methods: data.Methods, Client: in.Client, Continues: &data.Session,
		Context: SignInContext{ConnectionID: connection, Domain: data.Domain},
	})
	if err != nil {
		return SignedIn{}, err
	}

	me, err := a.LoadMe.Handle(ctx, LoadMeInput{Principal: started.Principal})
	if err != nil {
		return SignedIn{}, err
	}

	return SignedIn{Me: me, DeviceToken: started.DeviceToken}, nil
}

/*
redeem uses the code up and returns the user it signs in and what it
remembers.
*/
func (a *CompleteAppSignIn) redeem(ctx context.Context, in CompleteAppSignInInput) (models.User, appSignInData, error) {
	var data appSignInData

	tok, ok, err := a.Tokens.FindByToken(ctx, enums.OneTimePurposeAppSignIn, in.Code)
	if err != nil {
		return models.User{}, data, err
	}

	if !ok || tok.UserID == nil {
		return models.User{}, data, exceptions.ErrInvalidCode
	}

	if err := json.Unmarshal(tok.Data, &data); err != nil {
		return models.User{}, data, fmt.Errorf("decode app sign-in: %w", err)
	}

	spent, err := a.Tokens.Spend(ctx, tok)
	if err != nil {
		return models.User{}, data, err
	}

	if !spent || !answers(in.Verifier, data.Challenge) {
		return models.User{}, data, exceptions.ErrInvalidCode
	}

	user, err := models.New(a.DB).FindUser(ctx, *tok.UserID)
	if errors.Is(err, database.ErrNotFound) || (err == nil && user.IsDeleted()) {
		return models.User{}, data, exceptions.ErrInvalidCode
	}

	if err != nil {
		return models.User{}, data, fmt.Errorf("find user of app sign-in: %w", err)
	}

	return user, data, nil
}

/*
answers reports, in constant time, whether the challenge was made from
the verifier.
*/
func answers(verifier, challenge string) bool {
	made := base64.RawURLEncoding.EncodeToString(hashing.SHA256([]byte(verifier)))

	return hashing.Equal([]byte(made), []byte(challenge))
}
