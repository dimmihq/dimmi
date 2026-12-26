/*
|--------------------------------------------------------------------------
| Phone Push Settings
|--------------------------------------------------------------------------
|
| The dimmi app's notifications reach an iPhone through Apple and an
| Android phone through Google, and both only take them from whoever
| published the app. So dimmi runs one relay for everyone: a server, self
| hosted or not, hands it a push that is already encrypted for the phone,
| and the relay passes it on without being able to read it. A self-hosted
| install has nothing to set here.
|
| The keys belong to the install that runs the relay. They come from the
| environment, such as DIMMI_PHONE_PUSH__APPLE__KEY, or from a file named
| by DIMMI_PHONE_PUSH__APPLE__KEY_FILE.
|
*/

package config

/*
PhonePushConfig is the relay phones are reached through, and the keys of
the install that runs it.
*/
type PhonePushConfig struct {
	RelayURL string                `default:"https://trydimmi.com" koanf:"relay_url"`
	Apple    ApplePushConfig       `koanf:"apple"`
	Google   GoogleCloudPushConfig `koanf:"google"`
}

/*
ApplePushConfig signs in to Apple's push service: the .p8 key's text, its
id, the team it belongs to and the app it speaks for.
*/
type ApplePushConfig struct {
	Key    string `koanf:"key"     secret:"true"`
	KeyID  string `koanf:"key_id"`
	TeamID string `koanf:"team_id"`
	AppID  string `default:"com.trydimmi.app" koanf:"app_id"`
}

/*
Configured reports whether iPhones can be reached.
*/
func (c ApplePushConfig) Configured() bool { return c.Key != "" && c.KeyID != "" && c.TeamID != "" }

/*
GoogleCloudPushConfig signs in to Firebase Cloud Messaging with a service
account's JSON key. AppID and Certificates, the SHA-256 fingerprints it is
signed with, name the Android app that may open links to this server.
*/
type GoogleCloudPushConfig struct {
	ServiceAccount string   `koanf:"service_account" secret:"true"`
	AppID          string   `default:"com.trydimmi.app" koanf:"app_id"`
	Certificates   []string `koanf:"certificates"`
}
