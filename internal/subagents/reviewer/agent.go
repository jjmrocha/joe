package reviewer

import (
	"context"
	"fmt"

	"github.com/jjmrocha/ai-toolkit/agent"
	"github.com/jjmrocha/ai-toolkit/decision"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/ai-toolkit/mcp"
	"github.com/jjmrocha/ai-toolkit/packs"
	"github.com/jjmrocha/ai-toolkit/subagent"
	"github.com/jjmrocha/ai-toolkit/tools"
	"github.com/jjmrocha/joe/internal/guard"
	"github.com/jjmrocha/joe/internal/instructions"
	"github.com/jjmrocha/joe/internal/skills"
	"github.com/jjmrocha/joe/internal/subagents/child"
	"github.com/jjmrocha/joe/internal/subagents/reviewer/prompt"
	"github.com/jjmrocha/joe/internal/toolpacks"
)

const (
	name        = "reviewer"
	description = "Read-only. Audits a scope through one lens (architecture, quality, performance, security or style) and returns candidate findings with path:line evidence."
)

var codingTools = packs.CodingTools

type Request struct {
	LLM              *llm.LLM
	Model            string
	Interceptor      agent.Interceptor
	RepoPath         string
	UserInstructions []instructions.Block
	Classifier       *decision.Decision
}

func Register(ctx context.Context, manager *subagent.Manager, r Request) (func(), error) {
	return child.Register(ctx, manager, r.LLM, r.Classifier, child.Spec{
		Name:        name,
		Description: description,
		Model:       r.Model,
		Interceptor: r.Interceptor,
		Skills:      []string{skills.AnalyzeCode, skills.UsingSoftwareSpecialists, skills.StyleChecker, skills.DesigningInterfaces},
		Guard:       guard.Paths{Repo: r.RepoPath},
		OpenPacks: func(ctx context.Context, toolBox *tools.ToolBox, toolPacks *toolpacks.Set) error {
			return openPacks(ctx, toolBox, toolPacks, r)
		},
		Prompt: func(toolInstructions []mcp.Instruction) string {
			return prompt.Build(prompt.Request{
				RepoPath:         r.RepoPath,
				UserInstructions: r.UserInstructions,
				ToolInstructions: toolInstructions,
			})
		},
	})
}

func openPacks(ctx context.Context, toolBox *tools.ToolBox, toolPacks *toolpacks.Set, r Request) error {
	codeConfig := packs.CodingConfig{
		Project:      r.RepoPath,
		ReadOnly:     true,
		NoToolPrefix: true,
	}
	if err := toolPacks.Add(codingTools(ctx, toolBox, codeConfig)); err != nil {
		return fmt.Errorf("coding tools: %w", err)
	}

	return nil
}
