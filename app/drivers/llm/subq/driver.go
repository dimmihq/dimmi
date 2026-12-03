/*
|--------------------------------------------------------------------------
| SubQ Driver
|--------------------------------------------------------------------------
|
| SubQ serves its Savant models behind an OpenAI-compatible API. Savant
| always reasons, and its reasoning counts toward the output bound, so a
| small bound can end the call before any answer is written: the driver
| raises any bound below MinOutputTokens to it. Savant only runs at a
| temperature of 1 and refuses any other, so the driver never sends one.
| SubQ prices cached input lower, so the driver says the prompt is
| cached.
|
*/

package subq

import (
	"context"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/httpclient"

	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/drivers/llm/openai"
	"github.com/dimmihq/dimmi/app/drivers/llm/openaicompat"
)

/*
BaseURL is SubQ's model API endpoint.
*/
const BaseURL = "https://api.subq.ai/v1"

/*
MinOutputTokens is the smallest output bound the driver sends. SubQ
recommends at least 16,000 so the reasoning leaves room for the answer;
only the tokens used are billed.
*/
const MinOutputTokens = 16_000

/*
ContextTokens is Savant's window, input and output combined.
*/
const ContextTokens = 4_000_000

/*
Options configures one SubQ connection; an empty BaseURL means SubQ's
own endpoint.
*/
type Options struct {
	BaseURL string
	APIKey  string
	HTTP    *httpclient.StdClient
	Clock   clock.Clock
}

/*
Driver is a contracts.LLM over SubQ.
*/
type Driver struct {
	*openaicompat.Driver
}

/*
New builds a SubQ driver for a key.
*/
func New(o Options) *Driver {
	if o.BaseURL == "" {
		o.BaseURL = BaseURL
	}

	return &Driver{Driver: openaicompat.New(openaicompat.Options{
		Provider: contracts.LLMProviderSubQ, BaseURL: o.BaseURL, APIKey: o.APIKey,
		HTTP: o.HTTP, Clock: o.Clock,
		Config: openaicompat.Config{
			MaxTokensField: openai.MaxTokensLegacy, SupportsTools: true, SupportsStreamUsage: true,
			JSONSchema: true, PromptCache: true,
			ContextTokens: ContextTokens, MaxOutputTokens: 128_000,
		},
	})}
}

/*
Chat runs one completion shaped for Savant.
*/
func (d *Driver) Chat(ctx context.Context, req contracts.ChatRequest) (*contracts.ChatResponse, error) {
	return d.Driver.Chat(ctx, shape(req))
}

/*
Stream streams one completion shaped for Savant.
*/
func (d *Driver) Stream(ctx context.Context, req contracts.ChatRequest) (contracts.ChatStream, error) {
	return d.Driver.Stream(ctx, shape(req))
}

/*
shape drops the temperature Savant refuses and raises a small output
bound so the reasoning leaves room for the answer.
*/
func shape(req contracts.ChatRequest) contracts.ChatRequest {
	req.Temperature = nil
	if req.MaxOutputTokens > 0 && req.MaxOutputTokens < MinOutputTokens {
		req.MaxOutputTokens = MinOutputTokens
	}

	return req
}
