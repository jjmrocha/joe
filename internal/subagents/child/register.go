package child

import (
	"context"
	"fmt"

	"github.com/jjmrocha/ai-toolkit/agent"
	"github.com/jjmrocha/ai-toolkit/decision"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/ai-toolkit/mcp"
	toolkitskills "github.com/jjmrocha/ai-toolkit/skills"
	"github.com/jjmrocha/ai-toolkit/subagent"
	"github.com/jjmrocha/ai-toolkit/tools"
	"github.com/jjmrocha/joe/internal/guard"
	"github.com/jjmrocha/joe/internal/skills"
	"github.com/jjmrocha/joe/internal/toolpacks"
)

type Spec struct {
	Name        string
	Description string
	Skills      []string
	Guard       guard.Paths
	OpenPacks   func(ctx context.Context, toolBox *tools.ToolBox, toolPacks *toolpacks.Set) error
	Prompt      func(toolInstructions []mcp.Instruction) string
}

func Register(ctx context.Context, manager *subagent.Manager, llmConfig llm.Config, classifier *decision.Decision, spec Spec) (closeFn func(), err error) {
	// Initialize the model
	llmClient, err := llm.New(ctx, llmConfig)
	if err != nil {
		return nil, fmt.Errorf("model: %w", err)
	}

	// Initialize the skills collection
	skillCollection, err := loadSkills(spec.Skills)
	if err != nil {
		return nil, fmt.Errorf("skills: %w", err)
	}

	// Initialize the toolbox
	toolBox := tools.NewToolBox()

	if err = guard.Protect(toolBox, classifier, spec.Guard); err != nil {
		return nil, fmt.Errorf("guard: %w", err)
	}

	// Register tools
	var toolPacks toolpacks.Set

	defer func() {
		if err != nil {
			toolPacks.Close()
		}
	}()

	if err = spec.OpenPacks(ctx, toolBox, &toolPacks); err != nil {
		return nil, err
	}

	// Initialize the agent
	childAgent, err := agent.New(agent.Config{}, llmClient)
	if err != nil {
		return nil, fmt.Errorf("agent: %w", err)
	}

	// Register the subagent
	childConfig := subagent.Config{
		Name:        spec.Name,
		Description: spec.Description,
		Prompt:      spec.Prompt(toolPacks.Instructions()),
		Agent:       childAgent,
		ToolBox:     toolBox,
		Skills:      skillCollection,
	}

	if err = manager.Register(childConfig); err != nil {
		return nil, err
	}

	return toolPacks.Close, nil
}

func loadSkills(names []string) (*toolkitskills.Collection, error) {
	if len(names) == 0 {
		return nil, nil
	}

	return skills.LoadBuiltIn(names...)
}
