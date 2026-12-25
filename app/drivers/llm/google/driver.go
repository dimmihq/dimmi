/*
|--------------------------------------------------------------------------
| Google Driver
|--------------------------------------------------------------------------
|
| Gemini answers behind an OpenAI-compatible endpoint. It signs the
| reasoning behind each tool call and refuses a conversation whose calls
| come back unsigned. dimmi keeps no provider's reasoning between calls,
| so every call it sends back carries the value Google documents for a
| call that has no signature.
|
*/

package google

import (
	"context"
	"fmt"
	"strings"

	"github.com/openai/openai-go/v3/option"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/httpclient"

	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/drivers/llm/openaicompat"
)

/*
BaseURL is the Gemini API's OpenAI-compatible endpoint.
*/
const BaseURL = "https://generativelanguage.googleapis.com/v1beta/openai"

/*
MinOutputTokens is the smallest output bound the driver sends: Gemini
always reasons and its reasoning counts toward the bound.
*/
const MinOutputTokens = 16_000

/*
unsigned is what Google accepts in place of a tool call's signature.
*/
const unsigned = "skip_thought_signature_validator"

/*
Options configures one Google connection; an empty BaseURL means the
Gemini API.
*/
type Options struct {
	BaseURL string
	APIKey  string
	HTTP    *httpclient.StdClient
	Clock   clock.Clock
}

/*
Driver is a contracts.LLM over the Gemini API.
*/
type Driver struct {
	*openaicompat.Driver
}

/*
New builds a Google driver for a key.
*/
func New(o Options) *Driver {
	if o.BaseURL == "" {
		o.BaseURL = BaseURL
	}

	return &Driver{Driver: openaicompat.New(openaicompat.Options{
		Provider: contracts.LLMProviderGoogle, BaseURL: o.BaseURL, APIKey: o.APIKey,
		HTTP: o.HTTP, Clock: o.Clock, RequestParams: requestParams,
		Config: openaicompat.Config{
			SupportsTools: true, SupportsStreamUsage: true, JSONSchema: true, PromptCache: true,
			ContextTokens: 1_048_576, MaxOutputTokens: 65_536,
		},
	})}
}

/*
Chat runs one completion shaped for Gemini.
*/
func (d *Driver) Chat(ctx context.Context, req contracts.ChatRequest) (*contracts.ChatResponse, error) {
	res, err := d.Driver.Chat(ctx, shape(req))
	return res, refusedKey(err)
}

/*
Stream streams one completion shaped for Gemini.
*/
func (d *Driver) Stream(ctx context.Context, req contracts.ChatRequest) (contracts.ChatStream, error) {
	stream, err := d.Driver.Stream(ctx, shape(req))
	return stream, refusedKey(err)
}

/*
ListModels returns the models the key can call. Google names them
models/gemini-…, and answers a wrong key as a bad request.
*/
func (d *Driver) ListModels(ctx context.Context) ([]contracts.LLMModel, error) {
	listed, err := d.Driver.ListModels(ctx)
	if err != nil {
		return nil, refusedKey(err)
	}
	for i := range listed {
		listed[i].ID = strings.TrimPrefix(listed[i].ID, "models/")
	}
	return listed, nil
}

/*
refusedKey files Google's 400 for a wrong key as the refused key it is.
*/
func refusedKey(err error) error {
	llmErr, ok := err.(*contracts.LLMError)
	if !ok || llmErr.HTTPStatus != 400 || !strings.Contains(strings.ToLower(llmErr.Message), "api key") {
		return err
	}
	out := *llmErr
	out.Kind = contracts.LLMErrorAuth
	return &out
}

/*
shape raises a small output bound so the reasoning leaves room for the
answer.
*/
func shape(req contracts.ChatRequest) contracts.ChatRequest {
	if req.MaxOutputTokens > 0 && req.MaxOutputTokens < MinOutputTokens {
		req.MaxOutputTokens = MinOutputTokens
	}
	return req
}

/*
requestParams sends the effort and marks every tool call of the
conversation as unsigned.
*/
func requestParams(req contracts.ChatRequest) []option.RequestOption {
	var opts []option.RequestOption
	if req.Effort != "" {
		opts = append(opts, option.WithJSONSet("reasoning_effort", string(req.Effort)))
	}
	for i, msg := range req.Messages {
		if msg.Role != contracts.ChatRoleAssistant {
			continue
		}
		for j := range msg.ToolCalls {
			path := fmt.Sprintf("messages.%d.tool_calls.%d.extra_content.google.thought_signature",
				len(req.System)+i, j)
			opts = append(opts, option.WithJSONSet(path, unsigned))
		}
	}
	return opts
}
