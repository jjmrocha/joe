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

func Protect(toolBox *tools.ToolBox, classifier *decision.Decision, paths Paths) error {
	if classifier == nil {
		return nil
	}

	interceptor, err := newInterceptor(classifier, toolBox, paths)
	if err != nil {
		return err
	}

	toolBox.SetInterceptor(interceptor)

	return nil
}

func newInterceptor(c classifier, toolBox *tools.ToolBox, paths Paths) (tools.Interceptor, error) {
	toolVerdicts, err := cache.NewLRUCache[string, bool](cache.WithCapacity(cacheCapacity))
	if err != nil {
		return nil, err
	}

	g := &interceptor{
		classifier:   c,
		toolBox:      toolBox,
		constraints:  Constraints(paths.Repo, paths.KB),
		toolVerdicts: toolVerdicts,
	}

	return g.check, nil
}

type interceptor struct {
	classifier   classifier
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

	resp, err := g.ask(ctx, input, questionsFor(classified))
	if err != nil {
		return nil
	}

	g.rememberToolVerdict(call.Name, resp)

	violation, blocked := callViolation(resp)
	if !blocked {
		return nil
	}

	return fmt.Errorf("%w (p=%.2f)", ErrToolCallRejected, violation)
}

func questionsFor(toolClassified bool) map[string]decision.Question {
	questions := map[string]decision.Question{callQuestionID: callQuestion}
	if !toolClassified {
		questions[toolQuestionID] = toolQuestion
	}

	return questions
}

func (g *interceptor) ask(ctx context.Context, input string, questions map[string]decision.Question) (*decision.Response, error) {
	askCtx, cancel := context.WithTimeout(ctx, classifyTimeout)
	defer cancel()

	return g.classifier.Ask(askCtx, decision.Request{
		State:     input,
		Questions: questions,
	})
}

func (g *interceptor) rememberToolVerdict(toolName string, resp *decision.Response) {
	risk, answered := yesNo(resp, toolQuestionID)
	if !answered {
		return
	}

	_, callBlocked := callViolation(resp)

	g.toolVerdicts.Put(toolName, risk < toolSafeThreshold && !callBlocked)
}

func callViolation(resp *decision.Response) (violation float64, blocked bool) {
	violation, answered := yesNo(resp, callQuestionID)

	return violation, answered && violation >= blockThreshold
}

func yesNo(resp *decision.Response, questionID string) (float64, bool) {
	answer, ok := resp.Answers[questionID].(decision.YesNoAnswer)

	return answer.Value, ok
}
