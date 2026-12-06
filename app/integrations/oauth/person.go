/*
|--------------------------------------------------------------------------
| People At Providers
|--------------------------------------------------------------------------
|
| Who approved an install at the provider, as the provider names them,
| so someone who installs from the provider's own site can sign up here
| without typing it all again.
|
*/

package oauth

/*
Person is someone at a provider: the name they go by and their email,
either empty when the provider does not tell.
*/
type Person struct {
	Name  string
	Email string
}
