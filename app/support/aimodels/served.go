/*
|--------------------------------------------------------------------------
| Served Models
|--------------------------------------------------------------------------
|
| Whether the install can answer a built-in model: a model with a host
| of its own needs that host's key, any other needs its family's
| upstream. An OpenRouter key stands in for either when OpenRouter has
| the model. On dimmi cloud only the models in cloudModels are built in:
| a workspace uses any other through a key of its own.
|
*/

package aimodels

import (
	"slices"

	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/config"
)

/*
BuiltIn reports whether the edition offers the model as a built-in one.
A self-hosted install offers every model it has a key for.
*/
func BuiltIn(edition config.Edition, model string) bool {
	return edition != config.EditionCloud || slices.Contains(cloudModels(), model)
}

/*
cloudModels are the built-in models of dimmi cloud, the ones its plan
includes.
*/
func cloudModels() []string {
	return []string{"gpt-6-luna", "claude-haiku-5-5"}
}

/*
ServedBy reports, for the install's managed credentials, whether a
built-in model has an upstream to answer it.
*/
func ServedBy(cfg config.AIManagedConfig) func(Entry) bool {
	return func(e Entry) bool {
		if !BuiltIn(config.BuiltEdition, e.ID) {
			return false
		}
		if cfg.OpenRouter.APIKey != "" && Find(OpenRouter(), e.ID) != nil {
			return true
		}
		if e.Host != "" {
			return hostKeyed(cfg, e.Host)
		}

		switch e.Family {
		case enums.AIModelFamilyAnthropic:
			return cfg.Anthropic.APIKey != ""
		case enums.AIModelFamilyOpenAI:
			return cfg.OpenAI.APIKey != ""
		case enums.AIModelFamilyOpenWeight:
			return cfg.OpenWeight.Configured()
		}
		return false
	}
}

/*
hostKeyed reports whether the install holds a key for a model's own
host; a host it has no setting for serves nothing.
*/
func hostKeyed(cfg config.AIManagedConfig, host enums.AIProvider) bool {
	return (host == enums.AIProviderSubQ && cfg.SubQ.APIKey != "") ||
		(host == enums.AIProviderThinkingMachines && cfg.ThinkingMachines.APIKey != "") ||
		(host == enums.AIProviderGoogle && cfg.Google.APIKey != "") ||
		(host == enums.AIProviderMeta && cfg.Meta.APIKey != "")
}
