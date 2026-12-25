package aimodels_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/dimmihq/dimmi/app/support/aimodels"
)

func TestMinCloseness(t *testing.T) {
	t.Parallel()

	for key, want := range map[string]float64{
		"dimmi:voyage-4-lite@1024":             0.30,
		"openrouter:voyage-4@1024":             0.30,
		"openai:text-embedding-3-small@1024":   0.30,
		"google:gemini-embedding-2@1024":       0.65,
		"openrouter:gemini-embedding-2@1024":   0.65,
		"dimmi:Qwen/Qwen3-Embedding-8B@1024":   0,
		"openai_compatible:nomic-embed-v2@768": 0,
		"":                                     0,
	} {
		got, measured := aimodels.MinCloseness(key)
		assert.InDelta(t, want, got, 0.001, key)
		assert.Equal(t, want > 0, measured, key)
	}
}
