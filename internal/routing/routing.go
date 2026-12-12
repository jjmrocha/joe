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
	"github.com/jjmrocha/joe/internal/config"
)

const (
	skillID     = "skill"
	levelID     = "level"
	effortID    = "effort"
	noneOption  = "none"
	askTimeout  = 5 * time.Second
	skillPrefix = "/"
)

type option struct {
	skill       string
	description string
}

func Interceptor(classifier *decision.Decision, skillCollection *skills.Collection, userSkills []string, kbPath string, models config.Models, infos map[string]*llm.ModelInfo) agent.Interceptor {
	withKB := kbPath != ""
	options := buildOptions(skillCollection, userSkills, withKB)
	skillQuestion := decision.Choice{Instructions: instructions(withKB), Options: descriptions(options)}
	levels := buildLevels(models, infos)

	return func(ctx context.Context, history []llm.Message, userInput string) agent.Interception {
		questions := make(map[string]decision.Question)
		if !namesOption(userInput, options) {
			questions[skillID] = skillQuestion
		}

		interception, answers := decide(ctx, classifier, levels, questions, history, userInput)
		interception.Text = withSkill(options[selected(answers, skillID)].skill, userInput)

		return interception
	}
}

func SubagentInterceptor(classifier *decision.Decision, models config.Models, infos map[string]*llm.ModelInfo) agent.Interceptor {
	levels := buildLevels(models, infos)

	return func(ctx context.Context, history []llm.Message, task string) agent.Interception {
		interception, _ := decide(ctx, classifier, levels, map[string]decision.Question{}, history, task)

		return interception
	}
}

func decide(ctx context.Context, classifier *decision.Decision, levels []level, questions map[string]decision.Question, history []llm.Message, userInput string) (agent.Interception, map[string]decision.Answer) {
	fitting := fittingLevels(levels, conversationTokens(history))

	state, fits := buildState(history, userInput)
	if !fits {
		return interceptionFor(nil, fitting), nil
	}

	questions[effortID] = effortQuestion()
	if len(fitting) > 1 {
		questions[levelID] = levelQuestion(fitting)
	}

	answers := ask(ctx, classifier, state, questions)

	return interceptionFor(answers, fitting), answers
}

func interceptionFor(answers map[string]decision.Answer, fitting []level) agent.Interception {
	chosen := pickLevel(selected(answers, levelID), fitting)

	return agent.Interception{
		Model:  chosen.model,
		Effort: effortOf(selected(answers, effortID), chosen),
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

func ask(ctx context.Context, classifier *decision.Decision, state string, questions map[string]decision.Question) map[string]decision.Answer {
	askCtx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()

	resp, err := classifier.Ask(askCtx, decision.Request{State: state, Questions: questions})
	if err != nil {
		return nil
	}

	return resp.Answers
}

func selected(answers map[string]decision.Answer, id string) string {
	answer, answered := answers[id].(decision.ChoiceAnswer)
	if !answered {
		return ""
	}

	return answer.Selected
}

func withSkill(skill, userInput string) string {
	if skill == "" {
		return ""
	}

	return skillPrefix + skill + " " + userInput
}
