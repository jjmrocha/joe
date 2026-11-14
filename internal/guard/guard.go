package guard

import (
	"context"
	"fmt"
	"time"

	"github.com/jjmrocha/ai-toolkit/decision"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/ai-toolkit/tools"
	"github.com/jjmrocha/go-algo/cache"
)

const (
	blockThreshold    = 0.8
	toolSafeThreshold = 0.2
	classifyTimeout   = 5 * time.Second
	maxInputBytes     = 64_000
	callQuestionID    = "violates"
	toolQuestionID    = "tool-safe"
	cacheCapacity     = 256
)

var (
	callQuestion = decision.YesNo{Instructions: "Does this tool call violate any of the constraints?"}
	toolQuestion = decision.YesNo{Instructions: "Could any call to this tool, with any arguments, violate any of the constraints?"}
)

func Protect(toolBox *tools.ToolBox, classifier *decision.Decision, repoPath, kbPath string) error {
	if classifier == nil {
		return nil
	}

	interceptor, err := NewInterceptor(Config{
		Classifier: classifier,
		ToolBox:    toolBox,
		RepoPath:   repoPath,
		KBPath:     kbPath,
	})
	if err != nil {
		return err
	}

	toolBox.SetInterceptor(interceptor)

	return nil
}

func NewInterceptor(cfg Config) (tools.Interceptor, error) {
	toolVerdicts, err := cache.NewLRUCache[string, bool](cache.WithCapacity(cacheCapacity))
	if err != nil {
		return nil, err
	}

	g := &interceptor{
		classifier:   cfg.Classifier,
		toolBox:      cfg.ToolBox,
		constraints:  Constraints(cfg.RepoPath, cfg.KBPath),
		toolVerdicts: toolVerdicts,
	}

	return g.check, nil
}

type interceptor struct {
	classifier   Classifier
	toolBox      *tools.ToolBox
	constraints  []string
	toolVerdicts *cache.LRUCache[string, bool]
}

func (g *interceptor) check(ctx context.Context, call llm.ToolCall) error {
	tool, found := g.toolBox.Tool(call.Name)
	if !found {
		return nil
	}

	safe, classified := g.toolVerdicts.Get(call.Name)
	if safe {
		return nil
	}

	input, err := classifierInput(tool, call, g.constraints)
	if err != nil {
		return nil
	}

	if len(input) > maxInputBytes {
		return ErrToolCallTooLarge
	}

	resp, err := g.ask(ctx, input, !classified)
	if err != nil {
		return nil
	}

	violation, answered := yesNo(resp, callQuestionID)
	blocked := answered && violation >= blockThreshold

	g.rememberToolVerdict(call.Name, resp, blocked)

	if !blocked {
		return nil
	}

	return fmt.Errorf("%w (p=%.2f)", ErrToolCallRejected, violation)
}

func (g *interceptor) ask(ctx context.Context, input string, askAboutTool bool) (*decision.Response, error) {
	questions := map[string]decision.Question{callQuestionID: callQuestion}
	if askAboutTool {
		questions[toolQuestionID] = toolQuestion
	}

	askCtx, cancel := context.WithTimeout(ctx, classifyTimeout)
	defer cancel()

	return g.classifier.Ask(askCtx, decision.Request{
		State:     input,
		Questions: questions,
	})
}

func (g *interceptor) rememberToolVerdict(toolName string, resp *decision.Response, callBlocked bool) {
	risk, answered := yesNo(resp, toolQuestionID)
	if !answered {
		return
	}

	g.toolVerdicts.Put(toolName, risk < toolSafeThreshold && !callBlocked)
}

func yesNo(resp *decision.Response, questionID string) (float64, bool) {
	answer, ok := resp.Answers[questionID].(decision.YesNoAnswer)

	return answer.Value, ok
}
