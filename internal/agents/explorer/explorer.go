package explorer

import (
	"github.com/jjmrocha/ai-toolkit/subagent"
	"github.com/jjmrocha/joe/internal/agents"
	"github.com/jjmrocha/joe/internal/guard"
	"github.com/jjmrocha/joe/internal/skillset"
)

const (
	name        = "explorer"
	description = "Read-only. Searches the repository and the knowledge base, traces callers, finds existing solutions, and checks one claim. Answers with path:line citations."
)

type Config struct {
	RepoPath string
	KBPath   string
}

type Subagent struct {
	cfg Config
}

func New(cfg Config) Subagent {
	return Subagent{cfg: cfg}
}

func (Subagent) Info() subagent.Info {
	return subagent.Info{Name: name, Description: description}
}

func (s Subagent) Spec() agents.Spec {
	spec := agents.Spec{
		Tools: []agents.ToolSet{agents.CodingReadOnly},
		Guard: guard.Paths{Repo: s.cfg.RepoPath, KB: s.cfg.KBPath},
	}

	if s.cfg.KBPath != "" {
		spec.Skills = []string{skillset.KnowledgeBase}
		spec.Tools = append(spec.Tools, agents.KnowledgeBaseReadOnly)
	}

	return spec
}
