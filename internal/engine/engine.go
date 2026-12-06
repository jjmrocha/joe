package engine

import (
	"context"
	"fmt"

	"github.com/jjmrocha/ai-chat/chat"
	"github.com/jjmrocha/ai-chat/ui"
	"github.com/jjmrocha/ai-toolkit/agent"
	"github.com/jjmrocha/ai-toolkit/decision"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/ai-toolkit/packs"
	"github.com/jjmrocha/ai-toolkit/tools"
	"github.com/jjmrocha/joe/internal/config"
	"github.com/jjmrocha/joe/internal/guard"
	"github.com/jjmrocha/joe/internal/instructions"
	"github.com/jjmrocha/joe/internal/prompt"
	"github.com/jjmrocha/joe/internal/repo"
	"github.com/jjmrocha/joe/internal/routing"
	"github.com/jjmrocha/joe/internal/session"
	"github.com/jjmrocha/joe/internal/skills"
	"github.com/jjmrocha/joe/internal/subagents"
	"github.com/jjmrocha/joe/internal/toolpacks"
)

func Run(ctx context.Context, cfg *config.Config, sessionID string, debug bool) error {
	// Initialize models
	llmClient, err := llm.New(ctx, cfg.LLMConfig())
	if err != nil {
		return fmt.Errorf("model: %w", err)
	}

	classifier, err := decision.New(cfg.ClassifierConfig())
	if err != nil {
		return fmt.Errorf("classifier: %w", err)
	}

	// Initialize the  skills collection
	skillCollection, err := skills.Load(cfg.Skills)
	if err != nil {
		return fmt.Errorf("skills: %w", err)
	}

	// Repo name
	repoPath, err := repo.Path(ctx)
	if err != nil {
		return err
	}

	// Restore session
	history, err := restoreSession(sessionID, repoPath)
	if err != nil {
		return fmt.Errorf("resume: %w", err)
	}

	// Load the user instructions
	instructionFiles, err := loadUserInstructions(cfg.Instructions, repoPath)
	if err != nil {
		return fmt.Errorf("user instructions: %w", err)
	}

	repoInstructions, err := instructions.LoadRepository(cfg.Instructions, repoPath)
	if err != nil {
		return fmt.Errorf("repository instructions: %w", err)
	}

	// Initialize the  toolbox
	toolBox := tools.NewToolBox()

	if err = guard.Protect(toolBox, classifier, guard.Paths{Repo: repoPath, KB: cfg.KBPath}); err != nil {
		return fmt.Errorf("guard: %w", err)
	}

	// Initialize the  MCP manager
	mcpManager, err := newMCPManager(toolBox, cfg.MCPClients())
	if err != nil {
		return fmt.Errorf("mcp: %w", err)
	}

	defer mcpManager.Close()

	waiting := ui.StartWaiting(ctx, "Starting joe…")
	defer waiting.Stop()

	// Start the MCP servers the profile boots
	startMCPs(ctx, mcpManager, cfg.MCPsOn, waiting)

	// Register tools
	var toolPacks toolpacks.Set

	defer toolPacks.Close()

	waiting.SetText("Starting the coding tools for the main agent…")

	if err = addMainAgentTools(ctx, &toolPacks, toolBox, &mainToolsRequest{
		repoPath:   repoPath,
		kbPath:     cfg.KBPath,
		classifier: classifier,
	}); err != nil {
		return err
	}

	// Start subagents
	team, err := subagents.Start(ctx, toolBox, subagents.Request{
		Config:           cfg,
		RepoPath:         repoPath,
		UserInstructions: repoInstructions,
		Classifier:       classifier,
		Progress:         waiting,
	})
	if err != nil {
		return fmt.Errorf("subagents: %w", err)
	}

	defer team.Close()

	// Initialize the agent
	codingAgent, err := agent.New(agent.Config{
		Interceptor: routing.Interceptor(classifier, skillCollection, cfg.Skills, cfg.KBPath),
	}, llmClient)
	if err != nil {
		return fmt.Errorf("agent: %w", err)
	}

	defer codingAgent.Close()

	if debug {
		debugger, err := session.Debugger(repoPath, codingAgent)
		if err != nil {
			return fmt.Errorf("debug: %w", err)
		}

		team.SetDebugger(debugger)
	}

	// Initialize the chat
	commands := buildCommands(&commandsRequest{
		kbPath:     cfg.KBPath,
		repoPath:   repoPath,
		mcpManager: mcpManager,
		skills:     skillCollection,
		agent:      codingAgent,
		model:      llmClient,
	})
	chatAgent := chat.New("JOE", codingAgent, llmClient, append(commands, team.ChatOption())...)

	// Build prompt
	sysPrompt := prompt.Build(prompt.Request{
		RepoPath:         repoPath,
		UserInstructions: instructionFiles,
		KBPath:           cfg.KBPath,
		WithExplorer:     cfg.Subagents.Explorer.Enabled,
		WithReviewer:     cfg.Subagents.Reviewer.Enabled,
		WithResearcher:   cfg.Subagents.Researcher.Enabled,
		ToolInstructions: append(mcpManager.Instructions(), toolPacks.Instructions()...),
	})

	// Set session
	codingAgent.StartSession(agent.SessionConfig{
		Prompt:   sysPrompt,
		Skills:   skillCollection,
		ToolBox:  toolBox,
		Messages: history,
		ID:       sessionID,
	})

	waiting.Stop()

	return ui.Run(ctx, chatAgent)
}

func restoreSession(sessionID, repoPath string) ([]llm.Message, error) {
	if sessionID == "" {
		return nil, nil
	}

	return session.Load(sessionID, repoPath)
}

type mainToolsRequest struct {
	repoPath   string
	kbPath     string
	classifier *decision.Decision
}

func addMainAgentTools(ctx context.Context, toolPacks *toolpacks.Set, toolBox *tools.ToolBox, r *mainToolsRequest) error {
	codeConfig := packs.CodingConfig{
		Project:      r.repoPath,
		NoToolPrefix: true,
	}
	if err := toolPacks.Add(packs.CodingTools(ctx, toolBox, codeConfig)); err != nil {
		return fmt.Errorf("coding tools: %w", err)
	}

	if err := toolPacks.Add(packs.DateTools(toolBox)); err != nil {
		return fmt.Errorf("date tools: %w", err)
	}

	if err := toolPacks.Add(packs.ShellTools(toolBox)); err != nil {
		return fmt.Errorf("shell tools: %w", err)
	}

	if r.kbPath != "" {
		if err := toolPacks.Add(packs.FileTools(toolBox, packs.FileConfig{Path: r.kbPath})); err != nil {
			return fmt.Errorf("knowledge-base tools: %w", err)
		}
	}

	if err := toolPacks.Add(packs.DecisionTools(toolBox, r.classifier)); err != nil {
		return fmt.Errorf("decision tools: %w", err)
	}

	return nil
}
