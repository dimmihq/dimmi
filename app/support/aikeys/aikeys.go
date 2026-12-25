/*
|--------------------------------------------------------------------------
| What a Key Turns On
|--------------------------------------------------------------------------
|
| One table: each provider, the features it has models for, and the
| model that does each. An OpenRouter key turns on every feature; a key
| of one company turns on only what that company sells. When several keys
| can do the same work, the company that makes the model is asked before
| OpenRouter, which only passes the call on.
|
*/

package aikeys

import (
	"slices"

	"github.com/dimmihq/dimmi/app/enums"
)

/*
offer is one feature and the model that does it.
*/
type offer struct {
	feature enums.AIFeature
	model   string
}

/*
row is one provider: its public API and the model behind each feature.
A feature with no model named, such as answers, is one whose model the
workspace picks itself.
*/
type row struct {
	provider enums.AIProvider
	baseURL  string
	offers   []offer
}

/*
answersOnly is a provider with language models and nothing else.
*/
func answersOnly(provider enums.AIProvider) row {
	return row{provider: provider, offers: []offer{{enums.AIFeatureAnswers, ""}}}
}

/*
table lists the providers in the order they are asked: the makers of the
models first, OpenRouter last.
*/
func table() []row {
	return slices.Concat(makers(), []row{
		answersOnly(enums.AIProviderAnthropic),
		answersOnly(enums.AIProviderChatGPT),
		answersOnly(enums.AIProviderEngy),
		answersOnly(enums.AIProviderBaseten),
		answersOnly(enums.AIProviderSubQ),
		answersOnly(enums.AIProviderThinkingMachines),
		{
			provider: enums.AIProviderOpenAICompatible,
			offers: []offer{
				{enums.AIFeatureAnswers, ""},
				{enums.AIFeatureSearch, ""},
			},
		},
		{
			provider: enums.AIProviderOpenRouter, baseURL: "https://openrouter.ai/api/v1",
			offers: []offer{
				{enums.AIFeatureAnswers, ""},
				{enums.AIFeatureSearch, "voyage-4-lite"},
				{enums.AIFeatureImages, "openai/gpt-image-2.6-sunburst"},
				{enums.AIFeatureVoice, "fish-audio/s3-pro"},
				{enums.AIFeatureMusic, "google/lyria-4"},
				{enums.AIFeatureVideo, "meta/muse-video-2"},
				{enums.AIFeatureCalls, "openai/gpt-realtime-2.1-mini"},
			},
		},
	})
}

/*
makers are the companies whose key turns on more than answers.
*/
func makers() []row {
	return []row{
		{
			provider: enums.AIProviderOpenAI, baseURL: "https://api.openai.com/v1",
			offers: []offer{
				{enums.AIFeatureAnswers, ""},
				{enums.AIFeatureSearch, "text-embedding-3-small"},
				{enums.AIFeatureImages, "gpt-image-2.6-sunburst"},
				{enums.AIFeatureCalls, "gpt-realtime-2.1-mini"},
			},
		},
		{
			provider: enums.AIProviderGoogle, baseURL: "https://generativelanguage.googleapis.com/v1beta",
			offers: []offer{
				{enums.AIFeatureAnswers, ""},
				{enums.AIFeatureSearch, "gemini-embedding-2"},
				{enums.AIFeatureImages, "gemini-nano-banana-3"},
				{enums.AIFeatureMusic, "lyria-4"},
				{enums.AIFeatureCalls, "gemini-live-1"},
			},
		},
		{
			provider: enums.AIProviderMeta, baseURL: "https://api.meta.ai/v1",
			offers: []offer{
				{enums.AIFeatureAnswers, ""},
				{enums.AIFeatureImages, "muse-image-2.0"},
				{enums.AIFeatureVideo, "muse-video-2.0"},
			},
		},
		{
			provider: enums.AIProviderFishAudio, baseURL: "https://api.fish.audio",
			offers: []offer{{enums.AIFeatureVoice, "s3-pro"}},
		},
	}
}

/*
find is a provider's row, empty for one the table does not name.
*/
func find(provider enums.AIProvider) row {
	for _, r := range table() {
		if r.provider == provider {
			return r
		}
	}
	return row{}
}

/*
model is the model the provider does the feature with, and whether it
does the feature at all.
*/
func (r row) model(feature enums.AIFeature) (string, bool) {
	for _, o := range r.offers {
		if o.feature == feature {
			return o.model, true
		}
	}
	return "", false
}

/*
FeaturesOf lists what a provider's key turns on, in display order.
*/
func FeaturesOf(provider enums.AIProvider) []enums.AIFeature {
	r := find(provider)
	out := []enums.AIFeature{}
	for _, f := range enums.AIFeatures() {
		if _, ok := r.model(f); ok {
			out = append(out, f)
		}
	}
	return out
}

/*
Turns reports whether a provider's key turns the feature on.
*/
func Turns(provider enums.AIProvider, feature enums.AIFeature) bool {
	return slices.Contains(FeaturesOf(provider), feature)
}

/*
ModelFor is the model a provider does the feature with, under the
provider's own name for it; empty when the workspace picks the model or
the provider does not do the feature.
*/
func ModelFor(provider enums.AIProvider, feature enums.AIFeature) string {
	r := find(provider)
	model, _ := r.model(feature)
	return model
}

/*
BaseURLOf is a provider's public API, empty when it has none of its own.
*/
func BaseURLOf(provider enums.AIProvider) string {
	r := find(provider)
	return r.baseURL
}

/*
Order lists the providers that do the feature, in the order they are
asked. Live calls are held on Gemini when there is a key for it.
*/
func Order(feature enums.AIFeature) []enums.AIProvider {
	var out []enums.AIProvider
	for _, r := range table() {
		if _, ok := r.model(feature); ok {
			out = append(out, r.provider)
		}
	}
	at := slices.Index(out, enums.AIProviderGoogle)
	if feature == enums.AIFeatureCalls && at > 0 {
		out = slices.Insert(slices.Delete(out, at, at+1), 0, enums.AIProviderGoogle)
	}
	return out
}
