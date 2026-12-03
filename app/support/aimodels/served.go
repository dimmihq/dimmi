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
		switch e.Host {
		case enums.AIProviderSubQ:
			return cfg.SubQ.APIKey != ""
		case "":
		default:
			return false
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
