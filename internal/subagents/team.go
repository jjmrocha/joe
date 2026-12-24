package subagents

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/jjmrocha/ai-chat/chat"
	"github.com/jjmrocha/ai-toolkit/mcp"
	"github.com/jjmrocha/ai-toolkit/packs"
	"github.com/jjmrocha/ai-toolkit/subagent"
	"github.com/jjmrocha/ai-toolkit/tools"
	"github.com/jjmrocha/joe/internal/agents"
	"github.com/jjmrocha/joe/internal/agents/explorer"
	"github.com/jjmrocha/joe/internal/agents/researcher"
	"github.com/jjmrocha/joe/internal/agents/reviewer"
	"github.com/jjmrocha/joe/internal/config"
	"github.com/jjmrocha/joe/internal/instructions"
)

var openToolkit = agents.OpenToolkit

type Team struct {
	manager      *subagent.Manager
	subagentTool packs.ToolPack
	toolkits     []*agents.Toolkit
	once         sync.Once
}

type member interface {
	Info() subagent.Info
	Spec() agents.Spec
	Prompt(toolInstructions []mcp.Instruction) string
}

type Progress interface {
	SetText(text string)
}

type Config struct {
	Env              agents.Env
	Subagents        config.Subagents
	RepoInstructions []instructions.Block
	Progress         Progress
}

func Start(ctx context.Context, toolBox *tools.ToolBox, cfg Config) (*Team, error) {
	team := &Team{}

	enabled := enabledMembers(cfg)
	if len(enabled) == 0 {
		return team, nil
	}

	manager := subagent.NewManager()

	for _, m := range enabled {
		cfg.Progress.SetText("Starting subagent " + m.Info().Name + "…")

		if err := team.register(ctx, manager, cfg.Env, m); err != nil {
			team.Close()
			return nil, fmt.Errorf("%s: %w", m.Info().Name, err)
		}
	}

	subagentTool, err := packs.SubAgentTools(toolBox, manager)
	if err != nil {
		team.Close()
		return nil, err
	}

	team.manager = manager
	team.subagentTool = subagentTool

	return team, nil
}

func enabledMembers(cfg Config) []member {
	var enabled []member

	if cfg.Subagents.Explorer.Enabled {
		enabled = append(enabled, explorer.New(explorer.Config{RepoPath: cfg.Env.RepoPath, KBPath: cfg.Env.KBPath}))
	}

	if cfg.Subagents.Reviewer.Enabled {
		enabled = append(enabled, reviewer.New(reviewer.Config{RepoPath: cfg.Env.RepoPath, RepoInstructions: cfg.RepoInstructions}))
	}

	if cfg.Subagents.Researcher.Enabled {
		enabled = append(enabled, researcher.New(researcher.Config{RepoPath: cfg.Env.RepoPath}))
	}

	return enabled
}

func (t *Team) register(ctx context.Context, manager *subagent.Manager, env agents.Env, m member) error {
	toolkit, err := openToolkit(ctx, env, m.Spec())
	if err != nil {
		return err
	}

	t.toolkits = append(t.toolkits, toolkit)

	// Register the subagent
	info := m.Info()

	return manager.Register(subagent.Config{
		Name:        info.Name,
		Description: info.Description,
		Prompt:      m.Prompt(toolkit.ToolInstructions()),
		LLM:         env.LLM,
		Agent:       env.Agent,
		ToolBox:     toolkit.ToolBox,
		Skills:      toolkit.Skills,
	})
}

func (t *Team) ChatOption() chat.Option {
	return chat.WithSubagents(t.manager)
}

func (t *Team) SetDebugger(d subagent.Debugger) {
	if t.manager == nil {
		return
	}

	t.manager.SetDebugger(d)
}

func (t *Team) Close() {
	t.once.Do(func() {
		if t.subagentTool != nil {
			_ = t.subagentTool.Close()
		}

		for _, toolkit := range slices.Backward(t.toolkits) {
			toolkit.Close()
		}
	})
}
