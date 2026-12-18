package app

import (
	"context"
	"fmt"

	"github.com/jjmrocha/ai-toolkit/tools"
	"github.com/jjmrocha/joe/internal/routing"
	"github.com/jjmrocha/joe/internal/subagents"
)

func startTeam(ctx context.Context, cfg Config, ws *workspace, m *models, toolBox *tools.ToolBox, line progress) (*subagents.Team, error) {
	interceptor := routing.SubagentInterceptor(m.classifier, m.levels)

	team, err := subagents.Start(ctx, toolBox, subagents.Config{
		Env:              m.env(cfg, ws, interceptor),
		Subagents:        cfg.Profile.Subagents,
		RepoInstructions: ws.repoInstructions,
		Progress:         line,
	})
	if err != nil {
		return nil, fmt.Errorf("subagents: %w", err)
	}

	return team, nil
}
