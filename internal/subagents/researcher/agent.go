package researcher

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
	"github.com/jjmrocha/joe/internal/subagents/child"
	"github.com/jjmrocha/joe/internal/subagents/researcher/prompt"
	"github.com/jjmrocha/joe/internal/toolpacks"
)

const (
	name        = "researcher"
	description = "Searches the web and current library documentation to answer a question about the world outside the code base. Answers with cited URLs and a confidence for each finding."
)

var (
	webTools     = packs.WebTools
	libraryTools = packs.LibraryTools
)

type Request struct {
	LLM         *llm.LLM
	Model       string
	Interceptor agent.Interceptor
	RepoPath    string
	Classifier  *decision.Decision
}

func Register(ctx context.Context, manager *subagent.Manager, r Request) (func(), error) {
	return child.Register(ctx, manager, r.LLM, r.Classifier, child.Spec{
		Name:        name,
		Description: description,
		Model:       r.Model,
		Interceptor: r.Interceptor,
		Guard:       guard.Paths{Repo: r.RepoPath},
		OpenPacks:   openPacks,
		Prompt: func(toolInstructions []mcp.Instruction) string {
			return prompt.Build(prompt.Request{ToolInstructions: toolInstructions})
		},
	})
}

func openPacks(ctx context.Context, toolBox *tools.ToolBox, toolPacks *toolpacks.Set) error {
	webConfig := packs.WebConfig{NoToolPrefix: true}
	if err := toolPacks.Add(webTools(ctx, toolBox, webConfig)); err != nil {
		return fmt.Errorf("web tools: %w", err)
	}

	libConfig := packs.LibraryConfig{NoToolPrefix: true}
	if err := toolPacks.Add(libraryTools(ctx, toolBox, libConfig)); err != nil {
		return fmt.Errorf("library tools: %w", err)
	}

	return nil
}
