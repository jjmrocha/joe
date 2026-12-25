package coding

import (
	"github.com/jjmrocha/joe/internal/agents"
	"github.com/jjmrocha/joe/internal/guard"
	"github.com/jjmrocha/joe/internal/instructions"
)

type Config struct {
	UserInstructions []instructions.Block
	RepoPath         string
	KBPath           string
	ProfilePath      string
	WithExplorer     bool
	WithReviewer     bool
	WithResearcher   bool
}

type MainAgent struct {
	cfg Config
}

func New(cfg Config) MainAgent {
	return MainAgent{cfg: cfg}
}

func (m MainAgent) Spec() agents.Spec {
	spec := agents.Spec{
		Tools: []agents.ToolSet{agents.Coding, agents.Date, agents.Shell},
		Guard: guard.Paths{Repo: m.cfg.RepoPath, KB: m.cfg.KBPath},
	}

	if m.cfg.KBPath != "" {
		spec.Tools = append(spec.Tools, agents.KnowledgeBase)
	}

	return spec
}
