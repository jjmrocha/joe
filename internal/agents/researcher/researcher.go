package researcher

import (
	"github.com/jjmrocha/ai-toolkit/subagent"
	"github.com/jjmrocha/joe/internal/agents"
	"github.com/jjmrocha/joe/internal/guard"
)

const (
	name        = "researcher"
	description = "Searches the web and current library documentation to answer a question about the world outside the code base. Answers with cited URLs and a confidence for each finding."
)

type Config struct {
	RepoPath string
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
		Tools: []agents.ToolSet{agents.Web, agents.Library},
		Guard: guard.Paths{Repo: s.cfg.RepoPath},
	}
}
