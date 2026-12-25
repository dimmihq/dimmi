/*
|--------------------------------------------------------------------------
| Google Embeddings
|--------------------------------------------------------------------------
|
| Gemini's embedding models behind Google's OpenAI-shaped endpoint. The
| model reads what an input is from words put before it, so a question
| and a passage each carry the ones Google documents. Google does not
| report the tokens it read.
|
*/

package google

import (
	"cmp"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/httpclient"

	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/drivers/embeddings/openaicompat"
)

/*
DefaultBaseURL is Google's OpenAI-shaped API.
*/
const DefaultBaseURL = "https://generativelanguage.googleapis.com/v1beta/openai"

/*
Options configure the driver; an empty BaseURL is Google's own.
*/
type Options struct {
	BaseURL string
	APIKey  string
	HTTP    *httpclient.Client
	Clock   clock.Clock
}

/*
New returns the Google embeddings driver.
*/
func New(opts Options) *openaicompat.Driver {
	return openaicompat.New(openaicompat.Options{
		Provider: "google", BaseURL: cmp.Or(opts.BaseURL, DefaultBaseURL), APIKey: opts.APIKey,
		HTTP: opts.HTTP, Clock: opts.Clock, SendDimensions: true,
		QueryPrefix: "task: search result | query: ", DocumentPrefix: "title: none | text: ",
		Models: []contracts.EmbeddingModel{{
			ID: "gemini-embedding-2", NativeDims: 3072, AllowedDims: []int{256, 512, 768, 1024, 1536, 3072},
			MaxInputTokens: 8192, MaxBatch: contracts.MaxEmbedBatch,
		}},
	})
}
