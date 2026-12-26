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
	"context"
	"fmt"

	"github.com/dimmihq/dimmi/framework/events"
	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app"
	"github.com/dimmihq/dimmi/app/actions/assignment"
	"github.com/dimmihq/dimmi/app/ai/voicecalls"
	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/drivers/relay"
	"github.com/dimmihq/dimmi/app/drivers/voice/gemini"
	"github.com/dimmihq/dimmi/app/drivers/voice/openai"
	"github.com/dimmihq/dimmi/app/enums"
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
		if a.CallLines, err = callLines(a); err != nil {
			return err
		}
	}
	if a.CallRelay == nil {
		a.CallRelay = callRelay(a)
	}
	calls := &voicecalls.Calls{
		DB: a.DB, Clock: a.Clock, Cache: a.Cache, Bus: a.PubSub, Events: a.Events, Realtime: a.Broadcast,
		Directory: a.Actions.Widget.Directory, Agent: a.AI, Post: a.Actions.Widget.PostMessage, Key: key,
		Config: a.Config.AI.Calls, Lines: a.CallLines, Relay: a.CallRelay,
		Phones: a.Actions.Phones,
		Assign: func(ctx context.Context, ws, conversation ids.UUID) error {
			_, err := a.Actions.Assignment.Arrival.Handle(ctx, assignment.ArrivalInput{
				WorkspaceID: ws, ConversationID: conversation, Reason: assignment.ReasonArrival,
			})
			return err
		},
	}
	a.Actions.AI.Calls = calls
	a.Actions.Widget.ShowConfig.Calls = calls.Offered
	a.Actions.Widget.ShowSettings.CallsAvailable = calls.Available
	events.Listen(a.Events, events.AfterCommit, calls.AgentWrote)
	return nil
}

/*
callLines finds each workspace's voice among its keys and the install's.
*/
func callLines(a *app.App) (voicecalls.Lines, error) {
	cfg := a.Config.AI.Calls
	google := func(key string) voicecalls.Driver {
		return gemini.New(gemini.Options{
			Address: cfg.Gemini.Address, Model: cfg.Gemini.Model, APIKey: key, HTTP: a.HTTP,
		})
	}
	gpt := func(key string) voicecalls.Driver {
		return openai.New(openai.Options{
			Address: cfg.OpenAI.Address, Model: cfg.OpenAI.Model, APIKey: key, HTTP: a.HTTP,
		})
	}
	drivers := make(voicecalls.Drivers)
	switch cfg.Provider {
	case "":
		drivers[enums.AIProviderGoogle], drivers[enums.AIProviderOpenAI] = google, gpt
	case "gemini":
		drivers[enums.AIProviderGoogle] = google
	case "openai":
		drivers[enums.AIProviderOpenAI] = gpt
	default:
		return nil, fmt.Errorf("ai.calls.provider %q is neither gemini nor openai", cfg.Provider)
	}
	a.AIKeys.Offer(enums.AIFeatureCalls)
	return &voicecalls.Keyed{Keys: a.AIKeys, Drivers: drivers}, nil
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
