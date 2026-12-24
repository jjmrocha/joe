package agents

import (
	"context"
	"fmt"
	"slices"

	"github.com/jjmrocha/ai-toolkit/agent"
	"github.com/jjmrocha/ai-toolkit/decision"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/ai-toolkit/mcp"
	"github.com/jjmrocha/ai-toolkit/packs"
	"github.com/jjmrocha/ai-toolkit/skills"
	"github.com/jjmrocha/ai-toolkit/tools"
	"github.com/jjmrocha/joe/internal/config"
	"github.com/jjmrocha/joe/internal/guard"
	"github.com/jjmrocha/joe/internal/skillset"
)

type Env struct {
	Dirs       config.Dirs
	LLM        *llm.LLM
	Agent      agent.Config
	Classifier *decision.Decision
	RepoPath   string
	KBPath     string
}

type Spec struct {
	Skills []string
	Tools  []ToolSet
	Guard  guard.Paths
}

type Runtime struct {
	*Toolkit
	Agent *agent.Agent
}

type Toolkit struct {
	ToolBox *tools.ToolBox
	Skills  *skills.Collection
	packs   []packs.ToolPack
}

func Build(ctx context.Context, env Env, spec Spec) (*Runtime, error) {
	toolkit, err := OpenToolkit(ctx, env, spec)
	if err != nil {
		return nil, err
	}

	// Initialize the agent
	ag, err := agent.New(ctx, env.Agent, env.LLM)
	if err != nil {
		toolkit.Close()
		return nil, fmt.Errorf("agent: %w", err)
	}

	return &Runtime{Toolkit: toolkit, Agent: ag}, nil
}

func (r *Runtime) Close() {
	r.Agent.Close()
	r.Toolkit.Close()
}

func OpenToolkit(ctx context.Context, env Env, spec Spec) (*Toolkit, error) {
	// Initialize the skills collection
	skillCollection, err := loadSkills(env.Dirs, spec.Skills)
	if err != nil {
		return nil, fmt.Errorf("skills: %w", err)
	}

	// Initialize the toolbox
	toolBox := tools.NewToolBox()

	guard.Protect(toolBox, env.Classifier, spec.Guard)

	// Register tools
	opened, err := openToolSets(ctx, toolBox, env, spec.Tools)
	if err != nil {
		return nil, err
	}

	return &Toolkit{ToolBox: toolBox, Skills: skillCollection, packs: opened}, nil
}

func (t *Toolkit) ToolInstructions() []mcp.Instruction {
	var instructions []mcp.Instruction

	for _, pack := range t.packs {
		if instruction := pack.Instructions(); instruction != nil {
			instructions = append(instructions, *instruction)
		}
	}

	return instructions
}

func (t *Toolkit) Close() {
	closePacks(t.packs)
}

func loadSkills(dirs config.Dirs, names []string) (*skills.Collection, error) {
	if len(names) == 0 {
		return nil, nil
	}

	return skillset.LoadBuiltIn(dirs, names...)
}

func closePacks(opened []packs.ToolPack) {
	for _, pack := range slices.Backward(opened) {
		_ = pack.Close()
	}
}
