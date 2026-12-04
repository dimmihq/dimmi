/*
|--------------------------------------------------------------------------
| Inkling Driver
|--------------------------------------------------------------------------
|
| Thinking Machines serves its Inkling models on Tinker behind an
| OpenAI-compatible API. Tinker names models by their full Tinker id,
| such as thinkingmachines/Inkling-2-Small, so the driver sends that id
| for dimmi's short one. Inkling reasons before it answers and its
| reasoning counts toward the output bound, so the driver raises any
| bound below MinOutputTokens to it. Tinker ignores response schemas,
| so the driver says Inkling cannot keep to one, and it prices cached
| input lower, so the driver says the prompt is cached.
|
*/

package inkling

import (
	"context"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/httpclient"

	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/drivers/llm/openaicompat"
)

/*
BaseURL is Tinker's OpenAI-compatible endpoint.
*/
const BaseURL = "https://tinker.thinkingmachines.dev/services/tinker-prod/oai/api/v1"

/*
MinOutputTokens is the smallest output bound the driver sends, so the
reasoning leaves room for the answer; only the tokens used are billed.
*/
const MinOutputTokens = 16_000

/*
ContextTokens is the window Tinker samples Inkling 2 with, input and
output combined.
*/
const ContextTokens = 1_000_000

/*
TinkerID is the id Tinker knows a model by; an id dimmi does not list
is sent as it is.
*/
func TinkerID(model string) string {
	switch model {
	case "inkling-2-small":
		return "thinkingmachines/Inkling-2-Small"
	case "inkling-2-mini":
		return "thinkingmachines/Inkling-2-Mini"
	}
	return model
}

/*
Options configures one Thinking Machines connection; an empty BaseURL
means Tinker's own endpoint.
*/
type Options struct {
	BaseURL string
	APIKey  string
	HTTP    *httpclient.StdClient
	Clock   clock.Clock
}

/*
Driver is a contracts.LLM over Tinker.
*/
type Driver struct {
	*openaicompat.Driver
}

/*
New builds an Inkling driver for a key.
*/
func New(o Options) *Driver {
	if o.BaseURL == "" {
		o.BaseURL = BaseURL
	}

	return &Driver{Driver: openaicompat.New(openaicompat.Options{
		Provider: contracts.LLMProviderThinkingMachines, BaseURL: o.BaseURL, APIKey: o.APIKey,
		HTTP: o.HTTP, Clock: o.Clock,
		Config: openaicompat.Config{
			SupportsTools: true, SupportsStreamUsage: true, PromptCache: true,
			ContextTokens: ContextTokens, MaxOutputTokens: 128_000,
		},
	})}
}

/*
Chat runs one completion shaped for Inkling.
*/
func (d *Driver) Chat(ctx context.Context, req contracts.ChatRequest) (*contracts.ChatResponse, error) {
	return d.Driver.Chat(ctx, shape(req))
}

/*
Stream streams one completion shaped for Inkling.
*/
func (d *Driver) Stream(ctx context.Context, req contracts.ChatRequest) (contracts.ChatStream, error) {
	return d.Driver.Stream(ctx, shape(req))
}

/*
shape names the model as Tinker knows it and raises a small output
bound so the reasoning leaves room for the answer.
*/
func shape(req contracts.ChatRequest) contracts.ChatRequest {
	req.Model = TinkerID(req.Model)
	if req.MaxOutputTokens > 0 && req.MaxOutputTokens < MinOutputTokens {
		req.MaxOutputTokens = MinOutputTokens
	}

	return req
}
