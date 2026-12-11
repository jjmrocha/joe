package engine

import (
	"testing"
	"time"

	"github.com/jjmrocha/ai-toolkit/agent"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/stretchr/testify/assert"
)

const replyModel = "z-ai/glm-5.3-flash"

func TestTelemetryFormatter(t *testing.T) {
	tests := []struct {
		name     string
		meta     agent.Metadata
		expected string
	}{
		{
			name: "starts the default line with the reply's model and effort",
			meta: agent.Metadata{
				Model:       replyModel,
				Effort:      llm.EffortMedium,
				ToolCalls:   2,
				LLMDuration: 1300 * time.Millisecond,
				Stats:       llm.Stats{PromptTokens: 1200, OutputTokens: 412},
			},
			expected: " z-ai/glm-5.3-flash · medium · 2 tool calls · 1s llm · ↑1.20K ↓412 tokens",
		},
		{
			name:     "shows only the model and effort when the default line is empty",
			meta:     agent.Metadata{Model: replyModel, Effort: llm.EffortOff},
			expected: " z-ai/glm-5.3-flash · off",
		},
		{
			name:     "leaves out the effort when the reply has none",
			meta:     agent.Metadata{Model: replyModel, ToolCalls: 1},
			expected: " z-ai/glm-5.3-flash · 1 tool call",
		},
		{
			name:     "prints the default line unchanged when the reply has no model",
			meta:     agent.Metadata{Effort: llm.EffortMax, ToolCalls: 3},
			expected: " 3 tool calls",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			expected := tc.expected
			// when
			result := telemetryFormatter(tc.meta)
			// then
			assert.Equal(t, expected, result)
		})
	}
}
