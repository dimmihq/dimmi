/*
|--------------------------------------------------------------------------
| AI Video Settings
|--------------------------------------------------------------------------
|
| Narrated videos of a workspace's product need two things besides the
| browser that takes screenshots: a machine that records and edits, named
| here, and a voice, which a Fish Audio or OpenRouter key turns on.
| Without either, Operator offers no videos.
|
*/

package config

/*
AIVideosConfig names the machine. RecorderURL is where
dimmi-recorder runs, such as http://recorder:8090, and RecorderToken the
secret both know. PresenterFeeUSD is what dimmi Cloud charges, in US
dollars, for each video with a presenter and each new recording of one, on
top of what its models cost. A self-hosted install never charges it.
*/
type AIVideosConfig struct {
	RecorderURL     string  `koanf:"recorder_url"`
	RecorderToken   string  `koanf:"recorder_token"     secret:"true"`
	PresenterFeeUSD float64 `default:"0.5"              koanf:"presenter_fee_usd"`
}
