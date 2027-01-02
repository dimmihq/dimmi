/*
|--------------------------------------------------------------------------
| Managed Driver
|--------------------------------------------------------------------------
|
| The built-in provider fronts every family at once: one connection,
| no key of the workspace's own, and a model id alone decides whether
| a call lands on Anthropic, OpenAI, the open-weight host, or a host a
| model names for itself, such as SubQ for Savant or Thinking Machines
| for Inkling. The
| workspace's provider sees exactly one provider name — "dimmi" —
| while the drivers underneath stay ordinary. A model whose family the
| install has no upstream for is refused, never sent to another
| family's host under a name it does not know.
|
*/

package managed

import (
	"context"

	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/support/aimodels"
)

/*
Driver multiplexes calls to one upstream driver per family.
*/
type Driver struct {
	families map[enums.AIModelFamily]contracts.LLM
	hosts    map[enums.AIProvider]contracts.LLM
	rest     contracts.LLM
	serves   func(model string) bool
	offered  func(model string) bool
	models   []contracts.LLMModel
}

/*
New builds the multiplexer. Families maps each family to the upstream
driver built from the instance's managed credentials; models is the
curated list the connection offers.
*/
func New(families map[enums.AIModelFamily]contracts.LLM, models []contracts.LLMModel) *Driver {
	return &Driver{families: families, models: models}
}

/*
WithHosts adds the upstreams of models the catalog gives a host of
their own; such a model goes only to its host, never to its family's.
*/
func (d *Driver) WithHosts(hosts map[enums.AIProvider]contracts.LLM) *Driver {
	d.hosts = hosts
	return d
}

/*
WithRest adds the upstream asked for a model that has no key of its own,
such as OpenRouter; serves says which models it has.
*/
func (d *Driver) WithRest(rest contracts.LLM, serves func(model string) bool) *Driver {
	d.rest, d.serves = rest, serves
	return d
}

/*
WithOffered limits the built-in models to the ones offered says yes to; a
call to any other is refused, whichever upstream could answer it.
*/
func (d *Driver) WithOffered(offered func(model string) bool) *Driver {
	d.offered = offered
	return d
}

/*
Provider names the managed provider.
*/
func (d *Driver) Provider() contracts.LLMProvider { return contracts.LLMProviderDimmi }

/*
Upstream names the provider the model's family is served by, empty
for a model no upstream serves.
*/
func (d *Driver) Upstream(model string) contracts.LLMProvider {
	drv, err := d.forModel(model)
	if err != nil {
		return ""
	}
	return drv.Provider()
}

/*
Chat routes the call to the model's family driver.
*/
func (d *Driver) Chat(ctx context.Context, req contracts.ChatRequest) (*contracts.ChatResponse, error) {
	drv, err := d.forModel(req.Model)
	if err != nil {
		return nil, err
	}
	return drv.Chat(ctx, req)
}

/*
Stream routes the call to the model's family driver.
*/
func (d *Driver) Stream(ctx context.Context, req contracts.ChatRequest) (contracts.ChatStream, error) {
	drv, err := d.forModel(req.Model)
	if err != nil {
		return nil, err
	}
	return drv.Stream(ctx, req)
}

/*
ListModels returns the curated catalog.
*/
func (d *Driver) ListModels(_ context.Context) ([]contracts.LLMModel, error) {
	return d.models, nil
}

/*
Capabilities delegates to the model's family driver, and answers
nothing for a model no upstream serves.
*/
func (d *Driver) Capabilities(model string) contracts.LLMCapabilities {
	drv, err := d.forModel(model)
	if err != nil {
		return contracts.LLMCapabilities{}
	}
	return drv.Capabilities(model)
}

/*
forModel picks the driver for the model's own host, or else for its
family, or else the upstream that stands in for all of them.
*/
func (d *Driver) forModel(model string) (contracts.LLM, error) {
	if d.offered != nil && !d.offered(model) {
		return nil, &contracts.LLMError{
			Kind: contracts.LLMErrorModelNotFound, ProviderCode: "model_not_offered",
			Message: "the built-in provider does not offer " + model + "; connect a key of your own to use it",
		}
	}

	if e := aimodels.Find(aimodels.Managed(), model); e != nil && e.Host != "" {
		if drv, ok := d.hosts[e.Host]; ok {
			return drv, nil
		}
		if d.stands(model) {
			return d.rest, nil
		}
		return nil, &contracts.LLMError{
			Kind: contracts.LLMErrorModelNotFound, ProviderCode: "host_not_configured",
			Message: "the built-in provider has no " + string(e.Host) + " upstream for " + model,
		}
	}

	family := aimodels.FamilyOf(enums.AIProviderDimmi, model)
	if drv, ok := d.families[family]; ok {
		return drv, nil
	}
	if d.stands(model) {
		return d.rest, nil
	}
	return nil, &contracts.LLMError{
		Kind: contracts.LLMErrorModelNotFound, ProviderCode: "family_not_configured",
		Message: "the built-in provider has no upstream for " + model,
	}
}

/*
stands reports whether the stand-in upstream has the model.
*/
func (d *Driver) stands(model string) bool {
	return d.rest != nil && d.serves(model)
}
