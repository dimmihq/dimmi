/*
|--------------------------------------------------------------------------
| OpenRouter Embeddings
|--------------------------------------------------------------------------
|
| OpenRouter serves Voyage's, OpenAI's and Google's embedding models
| behind OpenAI's request shape, each under its company's name. It
| takes the size of the vectors, and says whether an input is a question
| or a passage, so the vectors match the ones the company's own API
| returns.
|
*/

package openrouter

import (
	"cmp"
	"maps"
	"slices"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/httpclient"

	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/drivers/embeddings/openaicompat"
)

/*
DefaultBaseURL is OpenRouter's API.
*/
const DefaultBaseURL = "https://openrouter.ai/api/v1"

/*
Options configure the driver. Provider names the family it reports,
OpenRouter's own unless the built-in embedder says otherwise.
*/
type Options struct {
	Provider string
	BaseURL  string
	APIKey   string
	Headers  map[string]string
	HTTP     *httpclient.Client
	Clock    clock.Clock
}

/*
New returns the OpenRouter embeddings driver.
*/
func New(opts Options) *openaicompat.Driver {
	return openaicompat.New(openaicompat.Options{
		Provider: cmp.Or(opts.Provider, "openrouter"), BaseURL: cmp.Or(opts.BaseURL, DefaultBaseURL),
		APIKey: opts.APIKey, Headers: opts.Headers, HTTP: opts.HTTP, Clock: opts.Clock,
		SendDimensions: true, SendInputType: true, NameOf: nameOf, Models: Models(),
	})
}

/*
names maps the embedding models dimmi names to OpenRouter's names.
*/
func names() map[string]string {
	return map[string]string{
		"voyage-4-lite":          "mongodb/voyage-4-lite",
		"voyage-4":               "mongodb/voyage-4",
		"voyage-4-large":         "mongodb/voyage-4-large",
		"text-embedding-3-small": "openai/text-embedding-3-small",
		"text-embedding-3-large": "openai/text-embedding-3-large",
		"gemini-embedding-2":     "google/gemini-embedding-2",
	}
}

/*
nameOf is OpenRouter's name for a model; one already in OpenRouter's
form, with its company, stays as it is.
*/
func nameOf(model string) string {
	return cmp.Or(names()[model], model)
}

/*
Serves reports whether OpenRouter has the embedding model dimmi names.
*/
func Serves(model string) bool {
	return names()[model] != ""
}

/*
Models are the embedding models dimmi names on OpenRouter.
*/
func Models() []contracts.EmbeddingModel {
	var out []contracts.EmbeddingModel
	for _, id := range slices.Sorted(maps.Keys(names())) {
		out = append(out, contracts.EmbeddingModel{
			ID: id, NativeDims: 1024, AllowedDims: []int{256, 512, 1024}, MaxInputTokens: 8192,
			MaxBatch: contracts.MaxEmbedBatch,
		})
	}
	return out
}
