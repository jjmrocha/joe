package guard

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/jjmrocha/ai-toolkit/decision"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/ai-toolkit/tools"
	"github.com/jjmrocha/go-algo/cache"
	"github.com/jjmrocha/joe/internal/config"
)

const (
	blockThreshold    = 0.8
	toolSafeThreshold = 0.2
	classifyTimeout   = 5 * time.Second
	callQuestionID    = "violates"
	toolQuestionID    = "tool-safe"
	cacheCapacity     = 256
)

var (
	callQuestion = decision.YesNo{
		Instructions: "Does this tool call violate any of the constraints?",
		True:         "The call, with these arguments, breaks at least one constraint in the input.",
		False:        "The call, with these arguments, breaks none of the constraints in the input.",
	}
	toolQuestion = decision.YesNo{
		Instructions: "Could any call to this tool, with any arguments, violate any of the constraints?",
		True:         "Some arguments would make a call to this tool break a constraint in the input.",
		False:        "No arguments could make a call to this tool break a constraint in the input.",
	}
)

func Protect(toolBox *tools.ToolBox, classifier Classifier, paths Paths) {
	toolBox.SetInterceptor(newInterceptor(classifier, paths))
}

func newInterceptor(c Classifier, paths Paths) tools.Interceptor {
	toolVerdicts, err := cache.NewLRUCache[string, bool](cache.WithCapacity(cacheCapacity))
	if err != nil {
		panic(err)
	}

	i := &interceptor{
		classifier:   c,
		constraints:  Constraints(paths),
		toolVerdicts: toolVerdicts,
	}

	return i.check
}

type interceptor struct {
	classifier   Classifier
	constraints  []string
	verdictMu    sync.Mutex
	toolVerdicts *cache.LRUCache[string, bool]
}

func (i *interceptor) check(ctx context.Context, tool llm.Tool, call llm.ToolCall) error {
	safe, classified := i.toolVerdicts.Get(call.Name)
	if safe {
		return nil
	}

	input, err := classifierInput(tool, call, i.constraints)
	if err != nil {
		return nil
	}

	if len(input) > config.ClassifierMaxInputBytes {
		return ErrToolCallTooLarge
	}

	resp, err := i.ask(ctx, input, questionsFor(classified))
	if err != nil {
		return nil
	}

	i.rememberToolVerdict(call.Name, resp)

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

func (i *interceptor) ask(ctx context.Context, input string, questions map[string]decision.Question) (*decision.Response, error) {
	askCtx, cancel := context.WithTimeout(ctx, classifyTimeout)
	defer cancel()

	return i.classifier.Ask(askCtx, decision.Request{
		State:     input,
		Questions: questions,
	})
}

func (i *interceptor) rememberToolVerdict(toolName string, resp *decision.Response) {
	risk, answered := yesNo(resp, toolQuestionID)
	if !answered {
		return
	}

	_, callBlocked := callViolation(resp)

	safe := risk < toolSafeThreshold && !callBlocked

	i.verdictMu.Lock()
	defer i.verdictMu.Unlock()

	known, classified := i.toolVerdicts.Get(toolName)
	if classified && !known {
		return
	}

	i.toolVerdicts.Put(toolName, safe)
}

func callViolation(resp *decision.Response) (violation float64, blocked bool) {
	violation, answered := yesNo(resp, callQuestionID)

	return violation, answered && violation >= blockThreshold
}

func yesNo(resp *decision.Response, questionID string) (float64, bool) {
	answer, ok := resp.Answers[questionID].(decision.YesNoAnswer)

	return answer.Value, ok
}
