//go:build cloud

package ai_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/httpclient/httpclienttest"

	"github.com/dimmihq/dimmi/app/contracts"
)

/*
TestCloudModels covers the two built-in models of dimmi Cloud: every
other one is refused where it is chosen and again where it is called.
*/
func TestCloudModels(t *testing.T) {
	t.Parallel()

	t.Run("a call to another built-in model is refused before it leaves", func(t *testing.T) {
		t.Parallel()

		for _, model := range []string{"claude-sonnet-5-5", "glm-5.3-flash"} {
			_, hosts, err := askBuiltInModel(t, model, func(*httpclienttest.Fake) {}, everyUpstream()...)

			var refused *contracts.LLMError
			require.ErrorAs(t, err, &refused)
			assert.Equal(t, "model_not_offered", refused.ProviderCode)
			assert.Empty(t, hosts)
		}
	})

	t.Run("the agent and the shared settings refuse another built-in model", func(t *testing.T) {
		t.Parallel()
		d := managedDesk(t, everyUpstream()...)
		key := d.Owner.GetJSON(agentPath(t, d)).AssertOK().String("data.keys.#(provider==\"dimmi\").id")

		for path, field := range map[string]string{
			agentPath(t, d): "answer_model", "/api/v1/ai/settings": "classifier_model",
		} {
			keyField := "answer_key_id"
			if field == "classifier_model" {
				keyField = "classifier_key_id"
			}
			d.Owner.PatchJSON(path, map[string]any{keyField: key, field: "claude-sonnet-5-5"}).
				AssertStatus(422).AssertJSONPath("code", "model_unavailable")
			d.Owner.PatchJSON(path, map[string]any{keyField: key, field: "claude-haiku-5-5"}).AssertOK()
		}
	})
}
