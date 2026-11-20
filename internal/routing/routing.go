package routing

import (
	"context"
	"maps"
	"strings"
	"time"

	"github.com/jjmrocha/ai-toolkit/agent"
	"github.com/jjmrocha/ai-toolkit/decision"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/ai-toolkit/skills"
	"github.com/jjmrocha/go-algo/fn"
)

const (
	questionID  = "skill"
	noneOption  = "none"
	askTimeout  = 5 * time.Second
	skillPrefix = "/"
)

type option struct {
	skill       string
	description string
}

func Interceptor(classifier *decision.Decision, skillCollection *skills.Collection, userSkills []string, kbPath string) agent.Interceptor {
	withKB := kbPath != ""
	options := buildOptions(skillCollection, userSkills, withKB)
	question := decision.Choice{Instructions: instructions(withKB), Options: descriptions(options)}

	return func(ctx context.Context, history []llm.Message, userInput string) string {
		if namesOption(userInput, options) {
			return ""
		}

		state, fits := buildState(history, userInput)
		if !fits {
			return ""
		}

		skill, chosen := ask(ctx, classifier, state, question, options)
		if !chosen {
			return ""
		}

		return skillPrefix + skill + " " + userInput
	}
}

func namesOption(userInput string, options map[string]option) bool {
	fields := strings.Fields(userInput)
	if len(fields) == 0 {
		return false
	}

	name, isCommand := strings.CutPrefix(fields[0], skillPrefix)
	if !isCommand || name == "" {
		return false
	}

	return fn.AnySeq(maps.Values(options), func(candidate option) bool { return candidate.skill == name })
}

func ask(ctx context.Context, classifier *decision.Decision, state string, question decision.Choice, options map[string]option) (string, bool) {
	askCtx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()

	resp, err := classifier.Ask(askCtx, decision.Request{
		State:     state,
		Questions: map[string]decision.Question{questionID: question},
	})
	if err != nil {
		return "", false
	}

	answer, answered := resp.Answers[questionID].(decision.ChoiceAnswer)
	if !answered {
		return "", false
	}

	chosen, known := options[answer.Selected]
	if !known || chosen.skill == "" {
		return "", false
	}

	return chosen.skill, true
}
