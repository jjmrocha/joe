package app

import (
	"context"
	"fmt"

	"github.com/jjmrocha/ai-toolkit/agent"
	"github.com/jjmrocha/ai-toolkit/decision"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/joe/internal/agents"
	"github.com/jjmrocha/joe/internal/config"
	"github.com/jjmrocha/joe/internal/routing"
)

type models struct {
	llm        *llm.LLM
	levels     routing.Levels
	classifier *countingClassifier
}

func openModels(ctx context.Context, profile *config.Config) (*models, error) {
	llmClient, err := llm.New(profile.LLMConfig())
	if err != nil {
		return nil, fmt.Errorf("model: %w", err)
	}

	levels, err := routing.NewLevels(ctx, llmClient, profile.LLM.Models)
	if err != nil {
		return nil, fmt.Errorf("model: %w", err)
	}

	classifier, err := decision.New(profile.ClassifierConfig())
	if err != nil {
		return nil, fmt.Errorf("classifier: %w", err)
	}

	return &models{llm: llmClient, levels: levels, classifier: newCountingClassifier(classifier)}, nil
}

func (m *models) env(cfg Config, ws *workspace, interceptor agent.Interceptor) agents.Env {
	model, effort := m.levels.Default()

	return agents.Env{
		Dirs:       cfg.Dirs,
		LLM:        m.llm,
		Agent:      agent.Config{Model: model, Effort: effort, Interceptor: interceptor},
		Classifier: m.classifier,
		RepoPath:   ws.repoPath,
		KBPath:     cfg.Profile.KBPath,
	}
}
