package routing

import (
	"testing"

	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/stretchr/testify/assert"
)

func TestNewLevels(t *testing.T) {
	t.Run("builds the complex, standard and simple levels from their models", func(t *testing.T) {
		// given
		infos := windows{simple: 100_000, standard: 200_000, complex: 400_000}.infos()
		infos[testModels.Simple].Capabilities = llm.Capabilities{}
		// when
		result := NewLevels(testModels, infos)
		// then
		expected := []level{
			{id: complexLevel, description: complexDescription, model: testModels.Complex, window: 400_000, efforts: llm.Capabilities{Reasoning: true}.Efforts()},
			{id: standardLevel, description: standardDescription, model: testModels.Standard, window: 200_000, efforts: llm.Capabilities{Reasoning: true}.Efforts()},
			{id: simpleLevel, description: simpleDescription, model: testModels.Simple, window: 100_000, efforts: []llm.Effort{llm.EffortOff}},
		}
		assert.Equal(t, expected, result.levels)
	})
}

func TestLevelsDefault(t *testing.T) {
	testCases := []struct {
		name           string
		capabilities   llm.Capabilities
		expectedEffort llm.Effort
	}{
		{name: "medium for a model that can reason", capabilities: llm.Capabilities{Reasoning: true}, expectedEffort: llm.EffortMedium},
		{name: "medium for a model that must reason", capabilities: llm.Capabilities{Reasoning: true, ReasoningRequired: true}, expectedEffort: llm.EffortMedium},
		{name: "off for a model that cannot reason", capabilities: llm.Capabilities{}, expectedEffort: llm.EffortOff},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			// given
			infos := windows{simple: 1_000_000, standard: 1_000_000, complex: 1_000_000}.infos()
			infos[testModels.Standard].Capabilities = testCase.capabilities
			levels := NewLevels(testModels, infos)
			// when
			model, effort := levels.Default()
			// then
			assert.Equal(t, testModels.Standard, model)
			assert.Equal(t, testCase.expectedEffort, effort)
		})
	}
}
