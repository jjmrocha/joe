package researcher

import (
	"testing"

	"github.com/jjmrocha/ai-toolkit/subagent"
	"github.com/jjmrocha/joe/internal/agents"
	"github.com/jjmrocha/joe/internal/guard"
	"github.com/stretchr/testify/assert"
)

const testRepoPath = "/src/joe"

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
	t.Run("names the researcher and describes what it searches", func(t *testing.T) {
		// given
		expected := subagent.Info{Name: "researcher", Description: description}
		// when
		result := New(Config{RepoPath: testRepoPath}).Info()
		// then
		assert.Equal(t, expected, result)
	})
}

func TestSubagent_Spec(t *testing.T) {
	t.Run("searches the web and library documentation with no skills", func(t *testing.T) {
		// given
		subagent := New(Config{RepoPath: testRepoPath})
		expected := agents.Spec{
			Tools: []agents.ToolSet{agents.Web, agents.Library},
			Guard: guard.Paths{Repo: testRepoPath},
		}
		// when
		result := subagent.Spec()
		// then
		assert.Equal(t, expected, result)
	})
}
