package engine

import (
	"testing"

	"github.com/jjmrocha/ai-chat/chat"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/joe/internal/config"
	"github.com/stretchr/testify/assert"
)

const (
	smallModel  = "small"
	mediumModel = "medium"
	largeModel  = "large"
)

func TestStatusFormatter(t *testing.T) {
	models := config.Models{Simple: smallModel, Standard: mediumModel, Complex: largeModel}
	infos := map[string]*llm.ModelInfo{
		smallModel:  {Name: smallModel, ContextSize: 100_000},
		mediumModel: {Name: mediumModel, ContextSize: 200_000},
		largeModel:  {Name: largeModel, ContextSize: 400_000},
	}

	t.Run("shows the three levels and the use of the biggest context window", func(t *testing.T) {
		// given
		format := statusFormatter(models, infos)
		expected := "complex: large · standard: medium · simple: small · ctx: 12%"
		// when
		result := format(chat.StatusInfo{Tokens: 50_000})
		// then
		assert.Equal(t, expected, result)
	})

	t.Run("shows no use before the first reply", func(t *testing.T) {
		// given
		format := statusFormatter(models, infos)
		expected := "complex: large · standard: medium · simple: small · ctx: 0%"
		// when
		result := format(chat.StatusInfo{})
		// then
		assert.Equal(t, expected, result)
	})

	t.Run("measures the use against the biggest window whatever level holds it", func(t *testing.T) {
		// given
		biggestStandard := map[string]*llm.ModelInfo{
			smallModel:  {Name: smallModel, ContextSize: 100_000},
			mediumModel: {Name: mediumModel, ContextSize: 500_000},
			largeModel:  {Name: largeModel, ContextSize: 200_000},
		}
		format := statusFormatter(models, biggestStandard)
		expected := "complex: large · standard: medium · simple: small · ctx: 10%"
		// when
		result := format(chat.StatusInfo{Tokens: 50_000})
		// then
		assert.Equal(t, expected, result)
	})
}
