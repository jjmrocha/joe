package engine

import (
	"context"
	"fmt"

	"github.com/jjmrocha/ai-chat/chat"
	"github.com/jjmrocha/ai-chat/ui"
	"github.com/jjmrocha/ai-toolkit/agent"
	"github.com/jjmrocha/ai-toolkit/decision"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/ai-toolkit/mcp"
	"github.com/jjmrocha/ai-toolkit/packs"
	toolkitskills "github.com/jjmrocha/ai-toolkit/skills"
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
	llmClient, err := llm.New(cfg.LLMConfig())
	if err != nil {
		return fmt.Errorf("model: %w", err)
	}

	models := cfg.LLM.Models

	levelInfo, err := lookupLevels(ctx, llmClient, []string{models.Simple, models.Standard, models.Complex})
	if err != nil {
		return fmt.Errorf("model: %w", err)
	}

	levels := routing.NewLevels(models, levelInfo)
	defaultModel, defaultEffort := levels.Default()

	classifier, err := decision.New(cfg.ClassifierConfig())
	if err != nil {
		return fmt.Errorf("classifier: %w", err)
	}

	ws, err := loadWorkspace(ctx, cfg, sessionID)
	if err != nil {
		return err
	}

	// Initialize the  toolbox
	toolBox := tools.NewToolBox()

	if err = guard.Protect(toolBox, classifier, guard.Paths{Repo: ws.repoPath, KB: cfg.KBPath}); err != nil {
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
		repoPath:   ws.repoPath,
		kbPath:     cfg.KBPath,
		classifier: classifier,
	}); err != nil {
		return err
	}

	// Start subagents
	team, err := subagents.Start(ctx, toolBox, subagents.Request{
		Config:           cfg,
		LLM:              llmClient,
		Model:            defaultModel,
		Effort:           defaultEffort,
		RepoPath:         ws.repoPath,
		UserInstructions: ws.repoInstructions,
		Classifier:       classifier,
		Interceptor:      routing.SubagentInterceptor(classifier, levels),
		Progress:         waiting,
	})
	if err != nil {
		return fmt.Errorf("subagents: %w", err)
	}

	defer team.Close()

	// Initialize the agent
	codingAgent, err := agent.New(ctx, agent.Config{
		Model:       defaultModel,
		Effort:      defaultEffort,
		Interceptor: routing.Interceptor(classifier, ws.skills, cfg.Skills, cfg.KBPath, levels),
	}, llmClient)
	if err != nil {
		return fmt.Errorf("agent: %w", err)
	}

	defer codingAgent.Close()

	if debug {
		debugger, err := session.Debugger(ws.repoPath, codingAgent)
		if err != nil {
			return fmt.Errorf("debug: %w", err)
		}

		team.SetDebugger(debugger)
	}

	// Initialize the chat
	options := buildCommands(&commandsRequest{
		kbPath:     cfg.KBPath,
		repoPath:   ws.repoPath,
		mcpManager: mcpManager,
		skills:     ws.skills,
		agent:      codingAgent,
	})
	options = append(options,
		team.ChatOption(),
		chat.WithStatusFormatter(statusFormatter(models, levelInfo)),
		chat.WithTelemetryFormatter(telemetryFormatter),
	)
	chatAgent := chat.New("JOE", codingAgent, options...)

	// Build prompt
	sysPrompt := buildPrompt(cfg, ws, append(mcpManager.Instructions(), toolPacks.Instructions()...))

	// Set session
	codingAgent.StartSession(agent.SessionConfig{
		Prompt:   sysPrompt,
		Skills:   ws.skills,
		ToolBox:  toolBox,
		Messages: ws.history,
		ID:       sessionID,
	})

	waiting.Stop()

	return ui.Run(ctx, chatAgent)
}

func lookupLevels(ctx context.Context, client *llm.LLM, models []string) (map[string]*llm.ModelInfo, error) {
	infos := make(map[string]*llm.ModelInfo, len(models))

	for _, model := range models {
		info, err := client.ModelInfo(ctx, model)
		if err != nil {
			return nil, err
		}

		infos[model] = &info
	}

	return infos, nil
}

type workspace struct {
	repoPath         string
	skills           *toolkitskills.Collection
	history          []llm.Message
	userInstructions []instructions.Block
	repoInstructions []instructions.Block
}

func loadWorkspace(ctx context.Context, cfg *config.Config, sessionID string) (*workspace, error) {
	// Initialize the  skills collection
	skillCollection, err := skills.Load(cfg.Skills)
	if err != nil {
		return nil, fmt.Errorf("skills: %w", err)
	}

	// Repo name
	repoPath, err := repo.Path(ctx)
	if err != nil {
		return nil, err
	}

	// Restore session
	history, err := restoreSession(sessionID, repoPath)
	if err != nil {
		return nil, fmt.Errorf("resume: %w", err)
	}

	// Load the user instructions
	instructionFiles, err := loadUserInstructions(cfg.Instructions, repoPath)
	if err != nil {
		return nil, fmt.Errorf("user instructions: %w", err)
	}

	repoInstructions, err := instructions.LoadRepository(cfg.Instructions, repoPath)
	if err != nil {
		return nil, fmt.Errorf("repository instructions: %w", err)
	}

	return &workspace{
		repoPath:         repoPath,
		skills:           skillCollection,
		history:          history,
		userInstructions: instructionFiles,
		repoInstructions: repoInstructions,
	}, nil
}

func buildPrompt(cfg *config.Config, ws *workspace, toolInstructions []mcp.Instruction) string {
	return prompt.Build(prompt.Request{
		RepoPath:         ws.repoPath,
		UserInstructions: ws.userInstructions,
		KBPath:           cfg.KBPath,
		WithExplorer:     cfg.Subagents.Explorer.Enabled,
		WithReviewer:     cfg.Subagents.Reviewer.Enabled,
		WithResearcher:   cfg.Subagents.Researcher.Enabled,
		ToolInstructions: toolInstructions,
	})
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
		if err := toolPacks.Add(packs.FileTools(toolBox, packs.FileConfig{Path: r.kbPath, ToolPrefix: toolpacks.KBToolPrefix})); err != nil {
			return fmt.Errorf("knowledge-base tools: %w", err)
		}
	}

	if err := toolPacks.Add(packs.DecisionTools(toolBox, r.classifier)); err != nil {
		return fmt.Errorf("decision tools: %w", err)
	}

	return nil
}
