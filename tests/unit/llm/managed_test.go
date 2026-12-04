package llm_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/drivers/llm/fake"
	"github.com/dimmihq/dimmi/app/drivers/llm/managed"
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/support/aimodels"
	"github.com/dimmihq/dimmi/app/support/llmretry"
)

func TestManagedDriver(t *testing.T) {
	t.Parallel()

	t.Run("routes a model to its family's upstream", func(t *testing.T) {
		t.Parallel()
		claude := fake.New(contracts.LLMProviderAnthropic).Script(fake.Step{Text: "from claude"})
		families := make(map[enums.AIModelFamily]contracts.LLM)
		families[enums.AIModelFamilyAnthropic] = claude
		drv := managed.New(families, nil)

		res, err := drv.Chat(t.Context(), request("claude-sonnet-5-5"))

		require.NoError(t, err)
		assert.Equal(t, "from claude", res.Text)
		assert.Equal(t, contracts.LLMProviderDimmi, drv.Provider())
	})

	t.Run("names the host each model reaches", func(t *testing.T) {
		t.Parallel()
		families := make(map[enums.AIModelFamily]contracts.LLM)
		families[enums.AIModelFamilyOpenWeight] = fake.New(contracts.LLMProviderBaseten)
		drv := managed.New(families, nil)

		assert.Equal(t, contracts.LLMProviderBaseten, contracts.UpstreamOf(drv, "glm-5.3-flash"))
		assert.Equal(t, contracts.LLMProviderDimmi, contracts.UpstreamOf(drv, "claude-sonnet-5-5"))
		assert.Equal(t, contracts.LLMProviderEngy, contracts.UpstreamOf(fake.New(contracts.LLMProviderEngy), "glm-5.3"))
	})

	t.Run("routes savant only to subq", func(t *testing.T) {
		t.Parallel()
		glm := fake.New(contracts.LLMProviderWafer)
		savant := fake.New(contracts.LLMProviderSubQ).Script(fake.Step{Text: "from savant"})
		families := make(map[enums.AIModelFamily]contracts.LLM)
		families[enums.AIModelFamilyOpenWeight] = glm
		hosts := make(map[enums.AIProvider]contracts.LLM)
		hosts[enums.AIProviderSubQ] = savant
		drv := managed.New(families, nil).WithHosts(hosts)

		res, err := drv.Chat(t.Context(), request("subq-savant-1.4"))

		require.NoError(t, err)
		assert.Equal(t, "from savant", res.Text)
		assert.Empty(t, glm.Sent())
		assert.Equal(t, contracts.LLMProviderSubQ, contracts.UpstreamOf(drv, "subq-savant-1.4"))
	})

	t.Run("routes inkling only to thinking machines", func(t *testing.T) {
		t.Parallel()
		gpt := fake.New(contracts.LLMProviderOpenAI)
		tml := fake.New(contracts.LLMProviderThinkingMachines).Script(fake.Step{Text: "from inkling"})
		families := make(map[enums.AIModelFamily]contracts.LLM)
		families[enums.AIModelFamilyOpenAI] = gpt
		hosts := make(map[enums.AIProvider]contracts.LLM)
		hosts[enums.AIProviderThinkingMachines] = tml
		drv := managed.New(families, nil).WithHosts(hosts)

		res, err := drv.Chat(t.Context(), request("inkling-2-small"))

		require.NoError(t, err)
		assert.Equal(t, "from inkling", res.Text)
		assert.Empty(t, gpt.Sent())
	})

	t.Run("names the routed host through wrappers", func(t *testing.T) {
		t.Parallel()
		families := make(map[enums.AIModelFamily]contracts.LLM)
		families[enums.AIModelFamilyOpenAI] = fake.New(contracts.LLMProviderOpenAI)
		hosts := make(map[enums.AIProvider]contracts.LLM)
		hosts[enums.AIProviderThinkingMachines] = fake.New(contracts.LLMProviderThinkingMachines)
		wrapped := llmretry.Wrap(managed.New(families, nil).WithHosts(hosts), llmretry.Options{})

		assert.Equal(t, contracts.LLMProviderThinkingMachines, contracts.UpstreamOf(wrapped, "inkling-2-mini"))
		assert.Equal(t, contracts.LLMProviderOpenAI, contracts.UpstreamOf(wrapped, "gpt-6-luna"))
		assert.Equal(t, contracts.LLMProviderDimmi, contracts.UpstreamOf(wrapped, "unknown-model"))
	})

	t.Run("refuses savant without a subq upstream", func(t *testing.T) {
		t.Parallel()
		glm := fake.New(contracts.LLMProviderWafer)
		families := make(map[enums.AIModelFamily]contracts.LLM)
		families[enums.AIModelFamilyOpenWeight] = glm
		drv := managed.New(families, nil)

		_, err := drv.Chat(t.Context(), request("subq-savant-1.4"))

		assert.Equal(t, contracts.LLMErrorModelNotFound, llmError(t, err).Kind)
		assert.Empty(t, glm.Sent())
	})

	t.Run("refuses a model whose family has no upstream", func(t *testing.T) {
		t.Parallel()
		glm := fake.New(contracts.LLMProviderEngy)
		families := make(map[enums.AIModelFamily]contracts.LLM)
		families[enums.AIModelFamilyOpenWeight] = glm
		drv := managed.New(families, nil)

		_, err := drv.Stream(t.Context(), request("claude-sonnet-5-5"))

		assert.Equal(t, contracts.LLMErrorModelNotFound, llmError(t, err).Kind)
		assert.Empty(t, glm.Sent())
		assert.Zero(t, drv.Capabilities("claude-sonnet-5-5").ContextTokens)
	})

	t.Run("offers only the models of configured families", func(t *testing.T) {
		t.Parallel()

		offered := aimodels.ManagedFor(func(e aimodels.Entry) bool {
			return e.Family == enums.AIModelFamilyOpenWeight && e.Host == ""
		})

		require.Len(t, offered, 2)
		assert.Equal(t, "glm-5.3-flash", offered[0].ID)
		assert.Equal(t, "deepseek-v4-flash", offered[1].ID)
		assert.NotNil(t, aimodels.Find(aimodels.Anthropic(), "claude-haiku-5-5"))
		assert.Nil(t, aimodels.Find(aimodels.Anthropic(), "claude-opus-5-5"))
	})

	t.Run("keeps only the supported models a provider reports", func(t *testing.T) {
		t.Parallel()

		reported := []string{"gpt-6.1-sol", "gpt-6.1-terra", "gpt-6-luna", "gpt-6-astra"}

		kept := aimodels.KeepSupported(enums.AIProviderOpenAI, reported)
		assert.Equal(t, []string{"gpt-6-luna", "gpt-6.1-terra"}, kept)
		assert.Equal(t, []string{"my-local-model"},
			aimodels.KeepSupported(enums.AIProviderOpenAICompatible, []string{"my-local-model"}))
	})

	t.Run("gives savant the openai prompts on every provider", func(t *testing.T) {
		t.Parallel()

		providers := []enums.AIProvider{
			enums.AIProviderDimmi, enums.AIProviderSubQ, enums.AIProviderOpenAICompatible,
		}
		for _, provider := range providers {
			assert.Equal(t, enums.AIModelFamilyOpenAI, aimodels.FamilyOf(provider, "subq-savant-1.4"), provider)
		}
	})

	t.Run("gives inkling the openai prompts on every provider", func(t *testing.T) {
		t.Parallel()

		providers := []enums.AIProvider{
			enums.AIProviderDimmi, enums.AIProviderThinkingMachines, enums.AIProviderOpenAICompatible,
		}
		for _, provider := range providers {
			assert.Equal(t, enums.AIModelFamilyOpenAI, aimodels.FamilyOf(provider, "inkling-2-mini"), provider)
		}
	})

	t.Run("offers terra only on a workspace's own openai key", func(t *testing.T) {
		t.Parallel()

		assert.Nil(t, aimodels.Find(aimodels.Managed(), "gpt-6.1-terra"))
		assert.NotNil(t, aimodels.Find(aimodels.Managed(), "gpt-6-luna"))
		openai, _ := aimodels.Supported(enums.AIProviderOpenAI)
		assert.NotNil(t, aimodels.Find(openai, "gpt-6.1-terra"))
	})
}
