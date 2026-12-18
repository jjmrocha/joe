package routing

import (
	"context"
	"fmt"
	"slices"

	"github.com/jjmrocha/ai-toolkit/decision"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/joe/internal/config"
)

const (
	simpleLevel   = "simple"
	standardLevel = "standard"
	complexLevel  = "complex"
)

const (
	simpleDescription   = "Small, clear work with one obvious way to do it — a question answered from one or two files, a small edit, a command to run."
	standardDescription = "Everyday engineering — a feature or a fix in a few files, tests, a review of a small change, research across the code base."
	complexDescription  = "Work where a wrong decision is expensive — a design, a bug with no clear cause, a change across many parts, security."

	continuedWork = `
The state holds the agent's last reply in <last-reply>, when there is one,
and then the new message in <message>. When the message continues the work
in the last reply, such as "yes" or "go ahead", judge that work.
`

	levelInstructions = `Pick the model level for the user's new message to a coding agent. Judge the
work the message asks for, not its length.
` + continuedWork + `
When two levels fit, pick the higher one.
`

	effortInstructions = `Pick how much the agent should reason before it acts on the user's new
message. Judge how hard the thinking is, not how much text or code it produces.
` + continuedWork
)

var effortDescriptions = map[string]string{
	string(llm.EffortOff):    "Nothing to work out — the message already states the exact action",
	string(llm.EffortLow):    "One or two things to check — a direct question, a small edit",
	string(llm.EffortMedium): "Several steps or options to weigh — a normal feature, fix or review",
	string(llm.EffortMax):    "Hard reasoning — a design with trade-offs, a bug with no clear cause, a concurrency or security problem",
}

type level struct {
	id          string
	description string
	model       string
	window      int
	efforts     []llm.Effort
}

type Levels struct {
	levels []level
}

type ModelLookup interface {
	ModelInfo(ctx context.Context, model string) (llm.ModelInfo, error)
}

func NewLevels(ctx context.Context, lookup ModelLookup, models config.Models) (Levels, error) {
	var result Levels

	for _, definition := range []struct{ id, description, model string }{
		{id: complexLevel, description: complexDescription, model: models.Complex},
		{id: standardLevel, description: standardDescription, model: models.Standard},
		{id: simpleLevel, description: simpleDescription, model: models.Simple},
	} {
		info, err := lookup.ModelInfo(ctx, definition.model)
		if err != nil {
			return Levels{}, err
		}

		result.levels = append(result.levels, newLevel(definition.id, definition.description, info))
	}

	return result, nil
}

func (l Levels) Default() (model string, effort llm.Effort) {
	standard := pickLevel(standardLevel, l.levels)

	return standard.model, acceptedEffort(llm.EffortMedium, standard.efforts)
}

func (l Levels) StatusLine(tokens int) string {
	models := fmt.Sprintf("complex: %s · standard: %s · simple: %s", l.model(complexLevel), l.model(standardLevel), l.model(simpleLevel))

	percent := float64(tokens) * 100 / float64(largestWindow(l.levels).window)

	return fmt.Sprintf("%s · ctx: %.0f%%", models, percent)
}

func (l Levels) model(id string) string {
	return pickLevel(id, l.levels).model
}

func newLevel(id, description string, info llm.ModelInfo) level {
	return level{
		id:          id,
		description: description,
		model:       info.Name,
		window:      info.ContextSize,
		efforts:     info.Capabilities.Efforts,
	}
}

func levelQuestion(levels []level) decision.Choice {
	options := make(map[string]string, len(levels))
	for _, l := range levels {
		options[l.id] = l.description
	}

	return decision.Choice{Instructions: levelInstructions, Options: options}
}

func effortQuestion() decision.Choice {
	return decision.Choice{Instructions: effortInstructions, Options: effortDescriptions}
}

func effortOf(selected string, chosen level) llm.Effort {
	if _, known := effortDescriptions[selected]; !known {
		selected = string(llm.EffortMedium)
	}

	return acceptedEffort(llm.Effort(selected), chosen.efforts)
}

func acceptedEffort(wanted llm.Effort, efforts []llm.Effort) llm.Effort {
	if slices.Contains(efforts, wanted) {
		return wanted
	}

	return efforts[0]
}
