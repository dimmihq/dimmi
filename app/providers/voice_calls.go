/*
|--------------------------------------------------------------------------
| Voice Calls Provider
|--------------------------------------------------------------------------
|
| Wires voice calls once the agent and the messenger exist. Without a key
| for a voice nothing is offered, and the settings page says so.
|
*/

package providers

import (
	"fmt"

	"github.com/dimmihq/dimmi/framework/events"

	"github.com/dimmihq/dimmi/app"
	"github.com/dimmihq/dimmi/app/ai/voicecalls"
	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/drivers/relay"
	"github.com/dimmihq/dimmi/app/drivers/voice/gemini"
	"github.com/dimmihq/dimmi/app/drivers/voice/openai"
	"github.com/dimmihq/dimmi/config"
)

/*
bootVoiceCalls builds the calls and lets the messenger offer them.
*/
func bootVoiceCalls(a *app.App) error {
	key, err := voicecalls.NewKey(a.DerivedKey("voice.call"))
	if err != nil {
		return fmt.Errorf("voice call key: %w", err)
	}
	if a.CallLines == nil {
		line, err := callLine(a)
		if err != nil {
			return err
		}
		a.CallLines = voicecalls.Shared{Line: line}
	}
	if a.CallRelay == nil {
		a.CallRelay = callRelay(a)
	}
	calls := &voicecalls.Calls{
		DB: a.DB, Clock: a.Clock, Cache: a.Cache, Bus: a.PubSub, Events: a.Events, Realtime: a.Broadcast,
		Directory: a.Actions.Widget.Directory, Agent: a.AI, Post: a.Actions.Widget.PostMessage, Key: key,
		Config: a.Config.AI.Calls, Lines: a.CallLines, Relay: a.CallRelay,
	}
	a.Actions.AI.Calls = calls
	a.Actions.Widget.ShowConfig.Calls = calls.Offered
	a.Actions.Widget.ShowSettings.CallsAvailable = calls.Available
	events.Listen(a.Events, events.AfterCommit, calls.AgentWrote)
	return nil
}

/*
callLine is the voice and the scribe the install set up, an empty line
for none.
*/
func callLine(a *app.App) (voicecalls.Line, error) {
	cfg := a.Config.AI.Calls
	provider := cfg.Provider
	if provider == "" {
		provider = "openai"
		if cfg.Gemini.APIKey != "" {
			provider = "gemini"
		}
	}
	switch provider {
	case "gemini":
		if cfg.Gemini.APIKey == "" {
			return voicecalls.Line{}, nil
		}
		driver := gemini.New(gemini.Options{
			Address: cfg.Gemini.Address, Model: cfg.Gemini.Model, APIKey: cfg.Gemini.APIKey, HTTP: a.HTTP,
		})
		return voicecalls.Line{Voice: driver, Scribe: driver}, nil
	case "openai":
		if cfg.OpenAI.APIKey == "" {
			return voicecalls.Line{}, nil
		}
		driver := openai.New(openai.Options{
			Address: cfg.OpenAI.Address, Model: cfg.OpenAI.Model, APIKey: cfg.OpenAI.APIKey, HTTP: a.HTTP,
		})
		return voicecalls.Line{Voice: driver, Scribe: driver}, nil
	}
	return voicecalls.Line{}, fmt.Errorf("ai.calls.provider %q is neither gemini nor openai", cfg.Provider)
}

/*
callRelay is the relay the install set up, nil for none.
*/
func callRelay(a *app.App) contracts.CallRelay {
	cfg := a.Config.AI.Calls.Relay
	switch {
	case hasCloudflare(cfg):
		return &relay.Cloudflare{KeyID: cfg.CloudflareKeyID, APIToken: cfg.CloudflareAPIToken, HTTP: a.HTTP}
	case len(cfg.URLs) > 0 && cfg.Secret != "":
		return &relay.SharedSecret{URLs: cfg.URLs, Secret: cfg.Secret, Clock: a.Clock}
	}
	return nil
}

/*
hasCloudflare reports whether Cloudflare's relay is set up.
*/
func hasCloudflare(cfg config.AICallRelayConfig) bool {
	return cfg.CloudflareKeyID != "" && cfg.CloudflareAPIToken != ""
}
