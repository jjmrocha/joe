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
	Dirs        config.Dirs
	LLM         *llm.LLM
	Model       string
	Effort      llm.Effort
	Interceptor agent.Interceptor
	Classifier  *decision.Decision
	RepoPath    string
	KBPath      string
}

type Spec struct {
	Skills []string
	Tools  []ToolSet
	Guard  guard.Paths
}

type Runtime struct {
	Agent   *agent.Agent
	ToolBox *tools.ToolBox
	Skills  *skills.Collection
	packs   []packs.ToolPack
}

func Build(ctx context.Context, env Env, spec Spec) (*Runtime, error) {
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

	// Initialize the agent
	agentCfg := agent.Config{Model: env.Model, Effort: env.Effort, Interceptor: env.Interceptor}

	ag, err := agent.New(ctx, agentCfg, env.LLM)
	if err != nil {
		closePacks(opened)
		return nil, fmt.Errorf("agent: %w", err)
	}

	return &Runtime{Agent: ag, ToolBox: toolBox, Skills: skillCollection, packs: opened}, nil
}

func (r *Runtime) ToolInstructions() []mcp.Instruction {
	var instructions []mcp.Instruction

	for _, pack := range r.packs {
		if instruction := pack.Instructions(); instruction != nil {
			instructions = append(instructions, *instruction)
		}
	}

	return instructions
}

func (r *Runtime) Close() {
	r.Agent.Close()
	r.CloseTools()
}

func (r *Runtime) CloseTools() {
	closePacks(r.packs)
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
