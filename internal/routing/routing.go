package routing

import (
	"context"
	"strings"
	"time"

	"github.com/jjmrocha/ai-toolkit/agent"
	"github.com/jjmrocha/ai-toolkit/decision"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/ai-toolkit/skills"
	"github.com/jjmrocha/joe/internal/skillset"
)

const (
	skillID     = "skill"
	levelID     = "level"
	effortID    = "effort"
	noneOption  = skillset.NoSkill
	askTimeout  = 5 * time.Second
	skillPrefix = "/"
)

type option struct {
	skill       string
	description string
}

type Classifier interface {
	Ask(ctx context.Context, req decision.Request) (*decision.Response, error)
}

func Interceptor(classifier Classifier, skillCollection *skills.Collection, withKB bool, levels Levels) agent.Interceptor {
	options := buildOptions(skillCollection, withKB)
	skillQuestion := decision.Choice{Instructions: instructions(withKB), Options: descriptions(options)}

	return func(ctx context.Context, history []llm.Message, userInput string) agent.Interception {
		var question decision.Question
		if !namesSkill(userInput, skillCollection) {
			question = skillQuestion
		}

		interception, answers := decide(ctx, classifier, levels.levels, question, history, userInput)
		interception.Text = withSkill(options[selected(answers, skillID)].skill, userInput)

		return interception
	}
}

func SubagentInterceptor(classifier Classifier, levels Levels) agent.Interceptor {
	return func(ctx context.Context, history []llm.Message, task string) agent.Interception {
		interception, _ := decide(ctx, classifier, levels.levels, nil, history, task)

		return interception
	}
}

func decide(ctx context.Context, classifier Classifier, levels []level, skillQuestion decision.Question, history []llm.Message, userInput string) (agent.Interception, map[string]decision.Answer) {
	tokens := conversationTokens(history) + estimatedTokens(userInput)
	fitting := fittingLevels(levels, tokens)

	state, fits := buildState(history, userInput)
	if !fits {
		return interceptionFor(nil, fitting), nil
	}

	questions := map[string]decision.Question{effortID: effortQuestion()}
	if skillQuestion != nil {
		questions[skillID] = skillQuestion
	}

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

func namesSkill(userInput string, skillCollection *skills.Collection) bool {
	fields := strings.Fields(userInput)
	if len(fields) == 0 {
		return false
	}

	name, isCommand := strings.CutPrefix(fields[0], skillPrefix)
	if !isCommand {
		return false
	}

	_, found := skillCollection.Description(name)

	return found
}

func ask(ctx context.Context, classifier Classifier, state string, questions map[string]decision.Question) map[string]decision.Answer {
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
