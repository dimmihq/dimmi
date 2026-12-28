/*
|--------------------------------------------------------------------------
| Plugin Store Settings
|--------------------------------------------------------------------------
|
| The stores that list the dimmi plugin check who runs the server it
| connects to. Only the install behind the listed plugin needs these.
|
*/

package config

/*
PluginsConfig proves this server to plugin stores. OpenAIChallenge is the
token OpenAI gives while a plugin is submitted, served as it is at
/.well-known/openai-apps-challenge.
*/
type PluginsConfig struct {
	OpenAIChallenge string `koanf:"openai_challenge"`
}
