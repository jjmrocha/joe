package app

import (
	"context"
	"fmt"

	"github.com/jjmrocha/ai-toolkit/agent"
	"github.com/jjmrocha/ai-toolkit/mcp"
	"github.com/jjmrocha/joe/internal/agents"
	"github.com/jjmrocha/joe/internal/agents/coding"
	"github.com/jjmrocha/joe/internal/routing"
)

type progress interface {
	SetText(text string)
	Println(text string)
}

type mainAgent struct {
	definition coding.MainAgent
	runtime    *agents.Runtime
	mcpManager *mcp.Manager
}

func startMainAgent(ctx context.Context, cfg Config, ws *workspace, m *models, line progress) (*mainAgent, error) {
	profile := cfg.Profile
	definition := coding.New(promptConfig(cfg, ws))
	interceptor := routing.Interceptor(m.classifier, ws.skills, profile.KBPath != "", m.levels)

	line.SetText("Starting the coding tools for the main agent…")

	// Initialize the  toolbox
	// Register tools
	// Initialize the agent
	runtime, err := agents.Build(ctx, m.env(cfg, ws, interceptor), definition.Spec())
	if err != nil {
		return nil, err
	}

	// Initialize the  MCP manager
	mcpManager, err := newMCPManager(runtime.ToolBox, profile.MCPClients())
	if err != nil {
		runtime.Close()
		return nil, fmt.Errorf("mcp: %w", err)
	}

	// Start the MCP servers the profile boots
	startMCPs(ctx, mcpManager, profile.MCPsOn, line)

	return &mainAgent{definition: definition, runtime: runtime, mcpManager: mcpManager}, nil
}

func (a *mainAgent) startSession(ws *workspace, sessionID string) {
	// Build prompt
	toolInstructions := append(a.mcpManager.Instructions(), a.runtime.ToolInstructions()...)
	sysPrompt := a.definition.Prompt(toolInstructions)

	// Set session
	a.runtime.Agent.StartSession(agent.SessionConfig{
		Prompt:   sysPrompt,
		Skills:   ws.skills,
		ToolBox:  a.runtime.ToolBox,
		Messages: ws.history,
		ID:       sessionID,
	})
}

func (a *mainAgent) close() {
	a.runtime.Close()
	a.mcpManager.Close()
}

func promptConfig(cfg Config, ws *workspace) coding.Config {
	profile := cfg.Profile

	return coding.Config{
		UserInstructions: ws.userInstructions,
		RepoPath:         ws.repoPath,
		KBPath:           profile.KBPath,
		ProfilePath:      cfg.Dirs.Profile(cfg.ProfileName),
		WithExplorer:     profile.Subagents.Explorer.Enabled,
		WithReviewer:     profile.Subagents.Reviewer.Enabled,
		WithResearcher:   profile.Subagents.Researcher.Enabled,
	}
}
