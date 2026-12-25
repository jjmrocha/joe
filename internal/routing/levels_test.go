package routing

import (
	"testing"

	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewLevels(t *testing.T) {
	t.Run("builds the complex, standard and simple levels from their models", func(t *testing.T) {
		// given
		infos := windows{simple: 100_000, standard: 200_000, complex: 400_000}.infos()
		infos[testModels.Simple].Capabilities = llm.Capabilities{Efforts: []llm.Effort{llm.EffortOff}}
		expected := []level{
			{id: complexLevel, description: complexDescription, model: testModels.Complex, window: 400_000, efforts: []llm.Effort{llm.EffortOff, llm.EffortLow, llm.EffortMedium, llm.EffortMax}},
			{id: standardLevel, description: standardDescription, model: testModels.Standard, window: 200_000, efforts: []llm.Effort{llm.EffortOff, llm.EffortLow, llm.EffortMedium, llm.EffortMax}},
			{id: simpleLevel, description: simpleDescription, model: testModels.Simple, window: 100_000, efforts: []llm.Effort{llm.EffortOff}},
		}
		// when
		result, err := NewLevels(t.Context(), infos, testModels)
		// then
		require.NoError(t, err)
		assert.Equal(t, expected, result.levels)
	})

	t.Run("returns the lookup error when a model is unknown", func(t *testing.T) {
		// given
		infos := windows{simple: 100_000, standard: 200_000, complex: 400_000}.infos()
		delete(infos, testModels.Standard)
		// when
		_, err := NewLevels(t.Context(), infos, testModels)
		// then
		assert.ErrorIs(t, err, llm.ErrModelNotFound)
	})
}

func TestLevels_Default(t *testing.T) {
	testCases := []struct {
		name           string
		capabilities   llm.Capabilities
		expectedEffort llm.Effort
	}{
		{name: "medium for a model that can reason", capabilities: llm.Capabilities{Efforts: []llm.Effort{llm.EffortOff, llm.EffortLow, llm.EffortMedium, llm.EffortMax}}, expectedEffort: llm.EffortMedium},
		{name: "medium for a model that must reason", capabilities: llm.Capabilities{Efforts: []llm.Effort{llm.EffortLow, llm.EffortMedium, llm.EffortMax}}, expectedEffort: llm.EffortMedium},
		{name: "max for a model with low and max only", capabilities: llm.Capabilities{Efforts: []llm.Effort{llm.EffortOff, llm.EffortLow, llm.EffortMax}}, expectedEffort: llm.EffortMax},
		{name: "max for a model that only turns reasoning on or off", capabilities: llm.Capabilities{Efforts: []llm.Effort{llm.EffortOff, llm.EffortMax}}, expectedEffort: llm.EffortMax},
		{name: "off for a model that cannot reason", capabilities: llm.Capabilities{Efforts: []llm.Effort{llm.EffortOff}}, expectedEffort: llm.EffortOff},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			// given
			infos := windows{simple: 1_000_000, standard: 1_000_000, complex: 1_000_000}.infos()
			infos[testModels.Standard].Capabilities = testCase.capabilities
			levels, err := NewLevels(t.Context(), infos, testModels)
			require.NoError(t, err)
			// when
			model, effort := levels.Default()
			// then
			assert.Equal(t, testModels.Standard, model)
			assert.Equal(t, testCase.expectedEffort, effort)
		})
	}
}

func TestLevels_ContextUse(t *testing.T) {
	testCases := []struct {
		name     string
		sizes    windows
		tokens   int
		expected string
	}{
		{
			name:     "shows the use of the biggest context window",
			sizes:    windows{simple: 100_000, standard: 200_000, complex: 400_000},
			tokens:   50_000,
			expected: "ctx: 12%",
		},
		{
			name:     "shows no use before the first reply",
			sizes:    windows{simple: 100_000, standard: 200_000, complex: 400_000},
			tokens:   0,
			expected: "ctx: 0%",
		},
		{
			name:     "measures the use against the biggest window whatever level holds it",
			sizes:    windows{simple: 100_000, standard: 500_000, complex: 200_000},
			tokens:   50_000,
			expected: "ctx: 10%",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			// given
			levels, err := NewLevels(t.Context(), testCase.sizes.infos(), testModels)
			require.NoError(t, err)
			// when
			result := levels.ContextUse(testCase.tokens)
			// then
			assert.Equal(t, testCase.expected, result)
		})
	}
}
