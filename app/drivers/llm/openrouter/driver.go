/*
|--------------------------------------------------------------------------
| OpenRouter Driver
|--------------------------------------------------------------------------
|
| One key for every company's models. Claude goes through OpenRouter's
| Anthropic-shaped endpoint, because only there can the prompt be marked
| for caching, which is most of what an agent sends; everything else goes
| through its OpenAI-shaped one. The list of models is public and answers
| without a key, so a key is checked against the endpoint that describes
| it before the list is read.
|
*/

package openrouter

import (
	"context"
	"net/http"
	"strings"

	oai "github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/httpclient"

	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/drivers/llm/anthropic"
	"github.com/dimmihq/dimmi/app/drivers/llm/openai"
	"github.com/dimmihq/dimmi/app/drivers/llm/openaicompat"
)

/*
BaseURL is OpenRouter's API.
*/
const BaseURL = "https://openrouter.ai/api/v1"

/*
MinOutputTokens is the smallest output bound sent to a model that always
reasons, so its reasoning leaves room for the answer; only the tokens
used are billed.
*/
const MinOutputTokens = 16_000

/*
Options configures one OpenRouter connection; an empty BaseURL means
OpenRouter's own API.
*/
type Options struct {
	BaseURL string
	APIKey  string
	HTTP    *httpclient.StdClient
	Clock   clock.Clock
}

/*
Driver is a contracts.LLM over OpenRouter.
*/
type Driver struct {
	claude *anthropic.Driver
	others *openaicompat.Driver
	client oai.Client
	clock  clock.Clock
}

/*
New builds an OpenRouter driver for a key.
*/
func New(o Options) *Driver {
	if o.BaseURL == "" {
		o.BaseURL = BaseURL
	}
	if o.Clock == nil {
		o.Clock = clock.System()
	}
	o.BaseURL = strings.TrimSuffix(o.BaseURL, "/")

	params := []option.RequestOption{
		option.WithMaxRetries(0), option.WithBaseURL(o.BaseURL), option.WithAPIKey(o.APIKey),
	}
	if o.HTTP != nil {
		params = append(params, option.WithHTTPClient(o.HTTP))
	}

	return &Driver{
		claude: anthropic.New(anthropic.Options{
			BaseURL: strings.TrimSuffix(o.BaseURL, "/v1"), APIKey: o.APIKey, HTTP: o.HTTP, Clock: o.Clock,
		}),
		others: openaicompat.New(openaicompat.Options{
			Provider: contracts.LLMProviderOpenRouter, BaseURL: o.BaseURL, APIKey: o.APIKey,
			HTTP: o.HTTP, Clock: o.Clock, RequestParams: requestParams,
			Config: openaicompat.Config{
				MaxTokensField: openai.MaxTokensLegacy, SupportsTools: true, SupportsStreamUsage: true,
				JSONSchema: true, PromptCache: true,
			},
		}),
		client: oai.NewClient(params...),
		clock:  o.Clock,
	}
}

/*
Provider names the driver.
*/
func (d *Driver) Provider() contracts.LLMProvider { return contracts.LLMProviderOpenRouter }

/*
Chat runs one completion with the model under OpenRouter's name.
*/
func (d *Driver) Chat(ctx context.Context, req contracts.ChatRequest) (*contracts.ChatResponse, error) {
	req = shape(req)

	return d.pick(req).Chat(ctx, req)
}

/*
Stream streams one completion with the model under OpenRouter's name.
*/
func (d *Driver) Stream(ctx context.Context, req contracts.ChatRequest) (contracts.ChatStream, error) {
	req = shape(req)

	return d.pick(req).Stream(ctx, req)
}

/*
ListModels checks the key and returns the models it can call, under
dimmi's names where dimmi has one.
*/
func (d *Driver) ListModels(ctx context.Context) ([]contracts.LLMModel, error) {
	if err := d.client.Execute(ctx, http.MethodGet, "key", nil, nil); err != nil {
		return nil, openai.MapError(err, d.clock.Now())
	}

	listed, err := d.others.ListModels(ctx)
	if err != nil {
		return nil, err
	}
	for i := range listed {
		listed[i].ID = nameOf(listed[i].ID)
	}
	return listed, nil
}

/*
Capabilities answers what the model supports: Claude and GPT from their
own tables, any other a window every model dimmi offers has.
*/
func (d *Driver) Capabilities(model string) contracts.LLMCapabilities {
	name := nameOf(model)
	switch {
	case strings.HasPrefix(name, "claude-"):
		return anthropic.Capabilities(name)
	case strings.HasPrefix(name, "gpt-"):
		return openai.Capabilities(name)
	}

	caps := d.others.Capabilities(name)
	caps.ContextTokens, caps.MaxOutputTokens = 1_000_000, 64_000
	return caps
}

/*
pick is the endpoint a request is called through. Claude asked for a
typed answer goes with the others: some of OpenRouter's Claude hosts
refuse a response schema on the Anthropic-shaped endpoint.
*/
func (d *Driver) pick(req contracts.ChatRequest) contracts.LLM {
	if strings.HasPrefix(req.Model, "anthropic/") && req.Schema == nil {
		return d.claude
	}
	return d.others
}

/*
shape names the model as OpenRouter knows it, and gives a model that
always reasons an output bound its reasoning fits in.
*/
func shape(req contracts.ChatRequest) contracts.ChatRequest {
	req.Model = ModelID(req.Model)
	bounded := strings.HasPrefix(req.Model, "anthropic/") || strings.HasPrefix(req.Model, "openai/")
	if !bounded && req.MaxOutputTokens > 0 && req.MaxOutputTokens < MinOutputTokens {
		req.MaxOutputTokens = MinOutputTokens
	}
	return req
}

/*
requestParams sends the effort in OpenRouter's own field, which it turns
into each company's, and keeps a request with a response schema away from
hosts that would ignore the schema.
*/
func requestParams(req contracts.ChatRequest) []option.RequestOption {
	opts := []option.RequestOption{option.WithJSONDel("reasoning_effort")}
	if req.Effort != "" {
		opts = append(opts, option.WithJSONSet("reasoning.effort", string(req.Effort)))
	}
	if req.Schema != nil {
		opts = append(opts, option.WithJSONSet("provider.require_parameters", true))
	}
	return opts
}
