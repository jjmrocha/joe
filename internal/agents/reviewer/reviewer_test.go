package reviewer

import (
	"testing"

	"github.com/jjmrocha/ai-toolkit/subagent"
	"github.com/jjmrocha/joe/internal/agents"
	"github.com/jjmrocha/joe/internal/guard"
	"github.com/jjmrocha/joe/internal/skillset"
	"github.com/stretchr/testify/assert"
)

func TestNew(t *testing.T) {
	t.Run("keeps the repository it is given", func(t *testing.T) {
		// given
		cfg := Config{RepoPath: testRepoPath}
		// when
		result := New(cfg)
		// then
		assert.Equal(t, guard.Paths{Repo: testRepoPath}, result.Spec().Guard)
	})
}

func TestSubagent_Info(t *testing.T) {
	t.Run("names the reviewer and describes it as read-only", func(t *testing.T) {
		// given
		expected := subagent.Info{Name: "reviewer", Description: description}
		// when
		result := New(Config{RepoPath: testRepoPath}).Info()
		// then
		assert.Equal(t, expected, result)
	})
}

func TestSubagent_Spec(t *testing.T) {
	t.Run("reads the repository with the skills of every lens", func(t *testing.T) {
		// given
		subagent := New(Config{RepoPath: testRepoPath})
		expected := agents.Spec{
			Skills: []string{skillset.AnalyzeCode, skillset.UsingSoftwareSpecialists, skillset.StyleChecker, skillset.DesigningInterfaces},
			Tools:  []agents.ToolSet{agents.CodingReadOnly},
			Guard:  guard.Paths{Repo: testRepoPath},
		}
		// when
		result := subagent.Spec()
		// then
		assert.Equal(t, expected, result)
	})
}
