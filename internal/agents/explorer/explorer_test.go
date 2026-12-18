package explorer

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
	t.Run("names the explorer and describes it as read-only", func(t *testing.T) {
		// given
		expected := subagent.Info{Name: "explorer", Description: description}
		// when
		result := New(Config{RepoPath: testRepoPath}).Info()
		// then
		assert.Equal(t, expected, result)
	})
}

func TestSubagent_Spec(t *testing.T) {
	t.Run("reads the repository with no skills when there is no knowledge base", func(t *testing.T) {
		// given
		subagent := New(Config{RepoPath: testRepoPath})
		expected := agents.Spec{
			Tools: []agents.ToolSet{agents.CodingReadOnly},
			Guard: guard.Paths{Repo: testRepoPath},
		}
		// when
		result := subagent.Spec()
		// then
		assert.Equal(t, expected, result)
	})

	t.Run("also reads the knowledge base with its skill when one is configured", func(t *testing.T) {
		// given
		subagent := New(Config{RepoPath: testRepoPath, KBPath: testKBPath})
		expected := agents.Spec{
			Skills: []string{skillset.KnowledgeBase},
			Tools:  []agents.ToolSet{agents.CodingReadOnly, agents.KnowledgeBaseReadOnly},
			Guard:  guard.Paths{Repo: testRepoPath, KB: testKBPath},
		}
		// when
		result := subagent.Spec()
		// then
		assert.Equal(t, expected, result)
	})
}
