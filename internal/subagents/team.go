package subagents

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/jjmrocha/ai-chat/chat"
	"github.com/jjmrocha/ai-toolkit/agent"
	"github.com/jjmrocha/ai-toolkit/decision"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/ai-toolkit/packs"
	"github.com/jjmrocha/ai-toolkit/subagent"
	"github.com/jjmrocha/ai-toolkit/tools"
	"github.com/jjmrocha/go-algo/fn"
	"github.com/jjmrocha/joe/internal/config"
	"github.com/jjmrocha/joe/internal/instructions"
	"github.com/jjmrocha/joe/internal/subagents/child"
	"github.com/jjmrocha/joe/internal/subagents/explorer"
	"github.com/jjmrocha/joe/internal/subagents/researcher"
	"github.com/jjmrocha/joe/internal/subagents/reviewer"
)

var (
	registerExplorer   = explorer.Register
	registerReviewer   = reviewer.Register
	registerResearcher = researcher.Register
)

type Team struct {
	manager      *subagent.Manager
	subagentTool packs.ToolPack
	closers      []func()
	once         sync.Once
}

type member struct {
	name     string
	enabled  bool
	register func(ctx context.Context, manager *subagent.Manager) (func(), error)
}

type Progress interface {
	SetText(text string)
}

type Request struct {
	Config           *config.Config
	LLM              *llm.LLM
	Model            string
	Effort           llm.Effort
	RepoPath         string
	UserInstructions []instructions.Block
	Classifier       *decision.Decision
	Interceptor      agent.Interceptor
	Progress         Progress
}

func Start(ctx context.Context, toolBox *tools.ToolBox, r Request) (*Team, error) {
	team := &Team{}

	enabled := fn.Filter(members(r), func(m member) bool { return m.enabled })
	if len(enabled) == 0 {
		return team, nil
	}

	manager := subagent.NewManager()

	for _, m := range enabled {
		r.Progress.SetText("Starting subagent " + m.name + "…")

		closeFn, err := m.register(ctx, manager)
		if err != nil {
			team.Close()
			return nil, fmt.Errorf("%s: %w", m.name, err)
		}

		team.closers = append(team.closers, closeFn)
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

func members(r Request) []member {
	cfg := r.Config
	env := child.Env{
		LLM:         r.LLM,
		Model:       r.Model,
		Effort:      r.Effort,
		Interceptor: r.Interceptor,
		Classifier:  r.Classifier,
		RepoPath:    r.RepoPath,
	}

	return []member{
		{
			name:    "explorer",
			enabled: cfg.Subagents.Explorer.Enabled,
			register: func(ctx context.Context, manager *subagent.Manager) (func(), error) {
				return registerExplorer(ctx, manager, explorer.Request{Env: env, KBPath: cfg.KBPath})
			},
		},
		{
			name:    "reviewer",
			enabled: cfg.Subagents.Reviewer.Enabled,
			register: func(ctx context.Context, manager *subagent.Manager) (func(), error) {
				return registerReviewer(ctx, manager, reviewer.Request{Env: env, UserInstructions: r.UserInstructions})
			},
		},
		{
			name:    "researcher",
			enabled: cfg.Subagents.Researcher.Enabled,
			register: func(ctx context.Context, manager *subagent.Manager) (func(), error) {
				return registerResearcher(ctx, manager, researcher.Request{Env: env})
			},
		},
	}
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

		for _, closeFn := range slices.Backward(t.closers) {
			closeFn()
		}
	})
}
