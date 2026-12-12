package explorer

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
	"github.com/jjmrocha/joe/internal/skills"
	"github.com/jjmrocha/joe/internal/subagents/child"
	"github.com/jjmrocha/joe/internal/subagents/explorer/prompt"
	"github.com/jjmrocha/joe/internal/toolpacks"
)

const (
	name        = "explorer"
	description = "Read-only. Searches the repository and the knowledge base, traces callers, finds existing solutions, and checks one claim. Answers with path:line citations."
)

var codingTools = packs.CodingTools

type Request struct {
	LLM         *llm.LLM
	Model       string
	Interceptor agent.Interceptor
	RepoPath    string
	KBPath      string
	Classifier  *decision.Decision
}

func Register(ctx context.Context, manager *subagent.Manager, r Request) (func(), error) {
	var skillNames []string
	if r.KBPath != "" {
		skillNames = []string{skills.KnowledgeBase}
	}

	return child.Register(ctx, manager, r.LLM, r.Classifier, child.Spec{
		Name:        name,
		Description: description,
		Model:       r.Model,
		Interceptor: r.Interceptor,
		Skills:      skillNames,
		Guard:       guard.Paths{Repo: r.RepoPath, KB: r.KBPath},
		OpenPacks: func(ctx context.Context, toolBox *tools.ToolBox, toolPacks *toolpacks.Set) error {
			return openPacks(ctx, toolBox, toolPacks, r)
		},
		Prompt: func(toolInstructions []mcp.Instruction) string {
			return prompt.Build(prompt.Request{
				RepoPath:         r.RepoPath,
				KBPath:           r.KBPath,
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

	if r.KBPath != "" {
		fileConfig := packs.FileConfig{
			Path:       r.KBPath,
			ReadOnly:   true,
			ToolPrefix: toolpacks.KBToolPrefix,
		}
		if err := toolPacks.Add(packs.FileTools(toolBox, fileConfig)); err != nil {
			return fmt.Errorf("knowledge-base tools: %w", err)
		}
	}

	return nil
}
