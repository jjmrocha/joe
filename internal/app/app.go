package app

import (
	"context"
	"fmt"

	"github.com/jjmrocha/ai-chat/chat"
	"github.com/jjmrocha/ai-chat/ui"
	"github.com/jjmrocha/joe/internal/config"
	"github.com/jjmrocha/joe/internal/routing"
	"github.com/jjmrocha/joe/internal/session"
	"github.com/jjmrocha/joe/internal/subagents"
)

type Config struct {
	Profile   *config.Config
	Dirs      config.Dirs
	SessionID string
	Debug     bool
}

func Run(ctx context.Context, cfg Config) error {
	// Initialize models
	m, err := openModels(ctx, cfg.Profile)
	if err != nil {
		return err
	}

	ws, err := loadWorkspace(ctx, cfg)
	if err != nil {
		return err
	}

	waiting := ui.StartWaiting(ctx, "Starting joe…")
	defer waiting.Stop()

	main, err := startMainAgent(ctx, cfg, ws, m, waiting)
	if err != nil {
		return err
	}

	defer main.close()

	// Start subagents
	team, err := startTeam(ctx, cfg, ws, m, main.runtime.ToolBox, waiting)
	if err != nil {
		return err
	}

	defer team.Close()

	if cfg.Debug {
		if err := attachDebugger(ws.sessions, main.runtime.Agent, team); err != nil {
			return fmt.Errorf("debug: %w", err)
		}
	}

	// Initialize the chat
	chatAgent := newChat(ws, main, team, m.levels, cfg.Profile.KBPath)

	main.startSession(ws, cfg.SessionID)

	waiting.Stop()

	return ui.Run(ctx, chatAgent)
}

func attachDebugger(sessions *session.Store, main session.IDSource, team *subagents.Team) error {
	debugger, err := sessions.Debugger(main)
	if err != nil {
		return err
	}

	team.SetDebugger(debugger)

	return nil
}

func newChat(ws *workspace, main *mainAgent, team *subagents.Team, levels routing.Levels, kbPath string) *chat.Chat {
	options := buildCommands(&commandsRequest{
		kbPath:     kbPath,
		sessions:   ws.sessions,
		mcpManager: main.mcpManager,
		skills:     ws.skills,
		agent:      main.runtime.Agent,
	})
	options = append(options,
		team.ChatOption(),
		chat.WithStatusFormatter(func(info chat.StatusInfo) string { return levels.StatusLine(info.Tokens) }),
		chat.WithTelemetryFormatter(telemetryFormatter),
	)

	return chat.New("JOE", main.runtime.Agent, options...)
}
