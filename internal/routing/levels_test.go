package routing

import (
	"testing"

	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/stretchr/testify/assert"
)

func TestDefaultEffort(t *testing.T) {
	testCases := []struct {
		name         string
		capabilities llm.Capabilities
		expected     llm.Effort
	}{
		{name: "medium for a model that can reason", capabilities: llm.Capabilities{Reasoning: true}, expected: llm.EffortMedium},
		{name: "medium for a model that must reason", capabilities: llm.Capabilities{Reasoning: true, ReasoningRequired: true}, expected: llm.EffortMedium},
		{name: "off for a model that cannot reason", capabilities: llm.Capabilities{}, expected: llm.EffortOff},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			// given
			info := &llm.ModelInfo{Name: testModels.Standard, Capabilities: testCase.capabilities}
			// when
			result := DefaultEffort(info)
			// then
			assert.Equal(t, testCase.expected, result)
		})
	}
}
