package reviewer

import (
	"github.com/jjmrocha/ai-toolkit/subagent"
	"github.com/jjmrocha/joe/internal/agents"
	"github.com/jjmrocha/joe/internal/guard"
	"github.com/jjmrocha/joe/internal/instructions"
	"github.com/jjmrocha/joe/internal/skillset"
)

const (
	name        = "reviewer"
	description = "Read-only. Audits a scope through one lens (architecture, quality, performance, security or style) and returns candidate findings with path:line evidence."
)

type Config struct {
	RepoPath         string
	RepoInstructions []instructions.Block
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
	return agents.Spec{
		Skills: []string{skillset.AnalyzeCode, skillset.UsingSoftwareSpecialists, skillset.StyleChecker, skillset.DesigningInterfaces},
		Tools:  []agents.ToolSet{agents.CodingReadOnly},
		Guard:  guard.Paths{Repo: s.cfg.RepoPath},
	}
}
