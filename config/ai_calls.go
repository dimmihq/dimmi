/*
|--------------------------------------------------------------------------
| Voice Calls
|--------------------------------------------------------------------------
|
| Who hears and speaks on visitors' calls, how long a call may last, and
| the relay a call goes through once a teammate picks it up. Without a
| Google or OpenAI key no widget offers calls; without a relay a call never rings
| the team and a handover goes on in the chat.
|
*/

package config

import "time"

/*
AICallsConfig configures voice calls. Calls run on the install's and the
workspaces' keys for Google and OpenAI. Provider keeps them on one of
the two, gemini or openai; empty asks Gemini first. MaxLength ends a
call, RingFor is how long each teammate has to answer, and MaxAtOnce caps
a workspace's calls going on together. MaxWait is the longest a caller
waits for a teammate and MaxWaiting how many may wait together; they
don't count to MaxAtOnce.
*/
type AICallsConfig struct {
	Provider   string            `koanf:"provider"`
	Gemini     AIVoiceConfig     `koanf:"gemini"`
	OpenAI     AIVoiceConfig     `koanf:"openai"`
	Relay      AICallRelayConfig `koanf:"relay"`
	MaxLength  time.Duration     `default:"15m" koanf:"max_length"`
	RingFor    time.Duration     `default:"20s" koanf:"ring_for"`
	MaxAtOnce  int64             `default:"20"  koanf:"max_at_once"`
	MaxWait    time.Duration     `default:"15m" koanf:"max_wait"`
	MaxWaiting int               `default:"50" koanf:"max_waiting"`
}

/*
AIVoiceConfig is one voice provider: its model and address when they
are not the usual ones.
*/
type AIVoiceConfig struct {
	Model   string `koanf:"model"`
	Address string `koanf:"address"`
}

/*
AICallRelayConfig is the TURN relay between a visitor and a teammate:
Cloudflare's when its key is set, else the server at URLs, which shares
Secret with this install.
*/
type AICallRelayConfig struct {
	CloudflareKeyID    string   `koanf:"cloudflare_key_id"`
	CloudflareAPIToken string   `koanf:"cloudflare_api_token" secret:"true"`
	URLs               []string `koanf:"urls"`
	Secret             string   `koanf:"secret"               secret:"true"`
}
