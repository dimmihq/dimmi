/*
|--------------------------------------------------------------------------
| OpenRouter Model Names
|--------------------------------------------------------------------------
|
| dimmi names a model the same way whoever serves it. OpenRouter puts
| the company in front and dots the version, so the names are mapped
| both ways: out on every call, and back when its list is read.
|
*/

package openrouter

import "strings"

/*
models maps dimmi's model names to OpenRouter's.
*/
func models() map[string]string {
	return map[string]string{
		"claude-haiku-5-5":  "anthropic/claude-haiku-5.5",
		"claude-sonnet-5-5": "anthropic/claude-sonnet-5.5",
		"gpt-6-luna":        "openai/gpt-6-luna",
		"gpt-6.1-terra":     "openai/gpt-6.1-terra",
		"gemini-3.8-flash":  "google/gemini-3.8-flash",
		"muse-ember-1.1":    "meta/muse-ember-1.1",
		"muse-spark-1.3":    "meta/muse-spark-1.3",
		"glm-5.3-flash":     "z-ai/glm-5.3-flash",
		"deepseek-v4-flash": "deepseek/deepseek-v4.1-flash",
		"inkling-2-small":   "thinkingmachines/inkling-2-small",
		"inkling-2-mini":    "thinkingmachines/inkling-2-mini",
	}
}

/*
ModelID turns dimmi's name for a model into OpenRouter's; a name already
in OpenRouter's form, with its company, stays as it is.
*/
func ModelID(model string) string {
	if strings.Contains(model, "/") {
		return model
	}
	if id, ok := models()[model]; ok {
		return id
	}
	return model
}

/*
Serves reports whether OpenRouter has the model dimmi names.
*/
func Serves(model string) bool {
	_, ok := models()[model]
	return ok
}

/*
nameOf turns OpenRouter's name for a model back into dimmi's, and leaves
a model dimmi has no name for as it is.
*/
func nameOf(id string) string {
	for name, slug := range models() {
		if slug == id {
			return name
		}
	}
	return id
}
