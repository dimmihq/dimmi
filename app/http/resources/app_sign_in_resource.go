/*
|--------------------------------------------------------------------------
| App Sign-In Resource
|--------------------------------------------------------------------------
|
| The way back to the mobile app once a person signed in to it in the
| browser.
|
*/

package resources

import "net/url"

/*
appSignInURL is the address the mobile app opens on. Its scheme belongs
to the app, so the browser hands the address over to it.
*/
const appSignInURL = "dimmi://sign-in"

/*
AppSignIn is a sign-in ready to hand to the mobile app: the address that
opens the app with its one-time code.
*/
type AppSignIn struct {
	Object     string `json:"object"`
	RedirectTo string `json:"redirect_to"`
}

/*
NewAppSignIn shapes the sign-in with the code and the app's state.
*/
func NewAppSignIn(code, state string) AppSignIn {
	return AppSignIn{
		Object: "app_sign_in", RedirectTo: appSignInURL + "?" + url.Values{"code": {code}, "state": {state}}.Encode(),
	}
}
