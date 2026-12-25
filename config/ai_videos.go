/*
|--------------------------------------------------------------------------
| AI Video Settings
|--------------------------------------------------------------------------
|
| Narrated videos of a workspace's product need two things besides the
| browser that takes screenshots: a machine that records and edits, and a
| voice. Without either, Operator offers no videos.
|
*/

package config

/*
AIVideosConfig names the machine and the voice. RecorderURL is where
dimmi-recorder runs, such as http://recorder:8090, and RecorderToken the
secret both know. The voices are Fish Audio's: FishAPIKey asks Fish Audio
itself, which also says when each word is spoken, and OpenRouterAPIKey
asks for the same voices through OpenRouter, where the moments are worked
out from the sound. FishAPIKey is used when both are set. OpenRouterAPIKey
also puts presenters on camera.
*/
type AIVideosConfig struct {
	RecorderURL       string `koanf:"recorder_url"`
	RecorderToken     string `koanf:"recorder_token"     secret:"true"`
	FishAPIKey        string `koanf:"fish_api_key"       secret:"true"`
	FishBaseURL       string `default:"https://api.fish.audio" koanf:"fish_base_url"`
	OpenRouterAPIKey  string `koanf:"openrouter_api_key" secret:"true"`
	OpenRouterBaseURL string `default:"https://openrouter.ai/api/v1" koanf:"openrouter_base_url"`
}
