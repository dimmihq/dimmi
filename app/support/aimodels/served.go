/*
|--------------------------------------------------------------------------
| Served Models
|--------------------------------------------------------------------------
|
| Whether the install can answer a built-in model: a model with a host
| of its own needs that host's key, any other needs its family's
| upstream.
|
*/

package aimodels

import (
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/config"
)

/*
ServedBy reports, for the install's managed credentials, whether a
built-in model has an upstream to answer it.
*/
func ServedBy(cfg config.AIManagedConfig) func(Entry) bool {
	return func(e Entry) bool {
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
	if host == enums.AIProviderSubQ {
		return cfg.SubQ.APIKey != ""
	}
	if host == enums.AIProviderThinkingMachines {
		return cfg.ThinkingMachines.APIKey != ""
	}
	return false
}
