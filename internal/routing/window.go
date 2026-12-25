package routing

import (
	"cmp"
	"slices"

	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/go-algo/fn"
)

const (
	maxWindowPercent = 60
	bytesPerToken    = 4
)

func conversationTokens(history []llm.Message) int {
	for _, message := range slices.Backward(history) {
		if reply, isReply := message.(llm.AssistantMessage); isReply {
			return reply.Stats.TotalTokens
		}
	}

	return 0
}

func estimatedTokens(text string) int {
	return len(text) / bytesPerToken
}

func fittingLevels(levels []level, tokens int) []level {
	largest := largestWindow(levels).window

	return fn.Filter(levels, func(l level) bool {
		return l.window == largest || l.window == 0 || tokens*100 <= l.window*maxWindowPercent
	})
}

func largestWindow(levels []level) level {
	return slices.MaxFunc(levels, func(a, b level) int { return cmp.Compare(a.window, b.window) })
}

func pickLevel(selected string, fitting []level) level {
	for _, id := range []string{selected, standardLevel} {
		if i := slices.IndexFunc(fitting, func(l level) bool { return l.id == id }); i >= 0 {
			return fitting[i]
		}
	}

	return largestWindow(fitting)
}
