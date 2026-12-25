/*
|--------------------------------------------------------------------------
| Meta Driver
|--------------------------------------------------------------------------
|
| Muse answers on Meta's Model API, which speaks OpenAI's chat
| completions. Muse always reasons and starts at its slowest level, so
| the effort is always sent, and its reasoning counts toward the output
| bound, so a small bound is raised. It refuses stop sequences.
|
*/

package meta

import (
	"cmp"
	"context"

	"github.com/openai/openai-go/v3/option"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/httpclient"

	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/drivers/llm/openaicompat"
)

/*
BaseURL is Meta's Model API.
*/
const BaseURL = "https://api.meta.ai/v1"

/*
MinOutputTokens is the smallest output bound the driver sends.
*/
const MinOutputTokens = 16_000

/*
Options configures one Meta connection; an empty BaseURL means Meta's
own API.
*/
type Options struct {
	BaseURL string
	APIKey  string
	HTTP    *httpclient.StdClient
	Clock   clock.Clock
}

/*
Driver is a contracts.LLM over Meta's Model API.
*/
type Driver struct {
	*openaicompat.Driver
}

/*
New builds a Meta driver for a key.
*/
func New(o Options) *Driver {
	if o.BaseURL == "" {
		o.BaseURL = BaseURL
	}

	return &Driver{Driver: openaicompat.New(openaicompat.Options{
		Provider: contracts.LLMProviderMeta, BaseURL: o.BaseURL, APIKey: o.APIKey,
		HTTP: o.HTTP, Clock: o.Clock, RequestParams: requestParams,
		Config: openaicompat.Config{
			SupportsTools: true, SupportsStreamUsage: true, JSONSchema: true, PromptCache: true,
			ContextTokens: 1_048_576, MaxOutputTokens: 128_000,
		},
	})}
}

/*
Chat runs one completion shaped for Muse.
*/
func (d *Driver) Chat(ctx context.Context, req contracts.ChatRequest) (*contracts.ChatResponse, error) {
	return d.Driver.Chat(ctx, shape(req))
}

/*
Stream streams one completion shaped for Muse.
*/
func (d *Driver) Stream(ctx context.Context, req contracts.ChatRequest) (contracts.ChatStream, error) {
	return d.Driver.Stream(ctx, shape(req))
}

/*
shape drops what Muse refuses and raises a small output bound so the
reasoning leaves room for the answer.
*/
func shape(req contracts.ChatRequest) contracts.ChatRequest {
	req.StopSequences = nil
	if req.MaxOutputTokens > 0 && req.MaxOutputTokens < MinOutputTokens {
		req.MaxOutputTokens = MinOutputTokens
	}
	return req
}

/*
requestParams sends the effort, low when the caller named none.
*/
func requestParams(req contracts.ChatRequest) []option.RequestOption {
	return []option.RequestOption{option.WithJSONSet("reasoning_effort", cmp.Or(string(req.Effort), "low"))}
}
