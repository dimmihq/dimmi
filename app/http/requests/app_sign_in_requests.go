/*
|--------------------------------------------------------------------------
| App Sign-In Requests
|--------------------------------------------------------------------------
|
| The mobile app opens the browser with a challenge only it can answer
| and a state only it knows, and the page passes both on.
|
*/

package requests

/*
StoreAppSignInRequest is the input of POST /app-sign-ins: the SHA-256 of
the app's secret, base64url encoded, and the state the app checks when
it gets the code.
*/
type StoreAppSignInRequest struct {
	Body struct {
		Challenge string `json:"challenge" validate:"required,len=43"`
		State     string `json:"state"     validate:"required,max=128"`
	}
}
