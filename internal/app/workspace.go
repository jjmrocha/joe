package app

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/ai-toolkit/skills"
	"github.com/jjmrocha/joe/internal/config"
	"github.com/jjmrocha/joe/internal/instructions"
	"github.com/jjmrocha/joe/internal/repo"
	"github.com/jjmrocha/joe/internal/session"
	"github.com/jjmrocha/joe/internal/skillset"
)

const repoRefresh = 3 * time.Second

type workspace struct {
	repoPath         string
	repoStatus       *repo.Status
	sessions         *session.Store
	skills           *skills.Collection
	history          []llm.Message
	userInstructions []instructions.Block
	repoInstructions []instructions.Block
}

func loadWorkspace(ctx context.Context, cfg Config) (*workspace, error) {
	profile := cfg.Profile

	// Load the skills
	skillCollection, err := skillset.Load(cfg.Dirs, profile.Skills)
	if err != nil {
		return nil, fmt.Errorf("skills: %w", err)
	}

	// Find the repository root
	repoPath, err := repo.Path(ctx)
	if err != nil {
		return nil, err
	}

	sessions := session.NewStore(cfg.Dirs, repoPath, time.Now)

	// Load the messages of a resumed session
	history, err := restoreSession(sessions, cfg.SessionID)
	if err != nil {
		return nil, fmt.Errorf("resume: %w", err)
	}

	// Load the instruction files
	instructionFiles, err := loadUserInstructions(profile.Instructions, cfg.Dirs, repoPath)
	if err != nil {
		return nil, fmt.Errorf("user instructions: %w", err)
	}

	repoInstructions, err := instructions.LoadRepository(profile.Instructions, repoPath)
	if err != nil {
		return nil, fmt.Errorf("repository instructions: %w", err)
	}

	return &workspace{
		repoPath:         repoPath,
		repoStatus:       repo.Watch(ctx, repoPath, repoRefresh),
		sessions:         sessions,
		skills:           skillCollection,
		history:          history,
		userInstructions: instructionFiles,
		repoInstructions: repoInstructions,
	}, nil
}

func restoreSession(sessions *session.Store, sessionID string) ([]llm.Message, error) {
	if sessionID == "" {
		return nil, nil
	}

	return sessions.Load(sessionID)
}

func loadUserInstructions(kind instructions.Kind, dirs config.Dirs, repoPath string) ([]instructions.Block, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	return instructions.Load(kind, instructions.Paths{
		ConfigDir: dirs.Config,
		Home:      home,
		Repo:      repoPath,
	})
}
