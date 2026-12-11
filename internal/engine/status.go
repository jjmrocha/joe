package engine

import (
	"fmt"
	"maps"

	"github.com/jjmrocha/ai-chat/chat"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/go-algo/fn"
	"github.com/jjmrocha/joe/internal/config"
)

func statusFormatter(models config.Models, infos map[string]*llm.ModelInfo) chat.StatusFormatter {
	levels := fmt.Sprintf("complex: %s · standard: %s · simple: %s", models.Complex, models.Standard, models.Simple)
	window := biggestWindow(infos)

	return func(info chat.StatusInfo) string {
		return fmt.Sprintf("%s · ctx: %.0f%%", levels, float64(info.Tokens)*100/float64(window))
	}
}

func biggestWindow(infos map[string]*llm.ModelInfo) int {
	return fn.FoldSeq(maps.Values(infos), 0, func(biggest int, info *llm.ModelInfo) int {
		return max(biggest, info.ContextSize)
	})
}
