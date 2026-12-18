package coding

import (
	"testing"

	"github.com/jjmrocha/joe/internal/agents"
	"github.com/jjmrocha/joe/internal/guard"
	"github.com/stretchr/testify/assert"
)

func TestNew(t *testing.T) {
	t.Run("keeps the repository and knowledge base it is given", func(t *testing.T) {
		// given
		cfg := Config{RepoPath: testRepoPath, KBPath: testKBPath}
		// when
		result := New(cfg)
		// then
		assert.Equal(t, guard.Paths{Repo: testRepoPath, KB: testKBPath}, result.Spec().Guard)
	})
}

func TestMainAgent_Spec(t *testing.T) {
	t.Run("edits the repository, tells the date and runs commands when there is no knowledge base", func(t *testing.T) {
		// given
		cfg := Config{RepoPath: testRepoPath}
		expected := agents.Spec{
			Tools: []agents.ToolSet{agents.Coding, agents.Date, agents.Shell},
			Guard: guard.Paths{Repo: testRepoPath},
		}
		// when
		result := New(cfg).Spec()
		// then
		assert.Equal(t, expected, result)
	})

	t.Run("also edits the knowledge base when one is configured", func(t *testing.T) {
		// given
		cfg := Config{RepoPath: testRepoPath, KBPath: testKBPath}
		expected := agents.Spec{
			Tools: []agents.ToolSet{agents.Coding, agents.Date, agents.Shell, agents.KnowledgeBase},
			Guard: guard.Paths{Repo: testRepoPath, KB: testKBPath},
		}
		// when
		result := New(cfg).Spec()
		// then
		assert.Equal(t, expected, result)
	})
}
