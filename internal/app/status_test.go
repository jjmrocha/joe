package app

import (
	"context"
	"testing"

	"github.com/jjmrocha/ai-chat/chat"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/joe/internal/config"
	"github.com/jjmrocha/joe/internal/routing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type contextWindow int

func (w contextWindow) ModelInfo(_ context.Context, model string) (llm.ModelInfo, error) {
	return llm.ModelInfo{Name: model, ContextSize: int(w)}, nil
}

type fakeRepo struct {
	branch  string
	changed bool
}

func (r fakeRepo) Branch() string { return r.branch }

func (r fakeRepo) Changed() bool { return r.changed }

func TestStatusFormatter(t *testing.T) {
	testCases := []struct {
		name      string
		repo      fakeRepo
		subagents string
		failures  int64
		expected  string
	}{
		{
			name:     "shows the profile and the folder name before the context use",
			repo:     fakeRepo{},
			expected: "profile: work · joe · ctx: 25%",
		},
		{
			name:     "shows the branch in brackets after the folder name",
			repo:     fakeRepo{branch: "main"},
			expected: "profile: work · joe (main) · ctx: 25%",
		},
		{
			name:     "marks the branch when the folder has uncommitted changes",
			repo:     fakeRepo{branch: "main", changed: true},
			expected: "profile: work · joe (main*) · ctx: 25%",
		},
		{
			name:     "leaves out the change mark when there is no branch",
			repo:     fakeRepo{changed: true},
			expected: "profile: work · joe · ctx: 25%",
		},
		{
			name:      "ends with the running subagents",
			repo:      fakeRepo{},
			subagents: "sub-agents: 2 (90.12K tokens)",
			expected:  "profile: work · joe · ctx: 25% · sub-agents: 2 (90.12K tokens)",
		},
		{
			name:      "ends with the classifier failures",
			repo:      fakeRepo{},
			subagents: "sub-agents: 0",
			failures:  3,
			expected:  "profile: work · joe · ctx: 25% · sub-agents: 0 · classifier failures: 3",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			// given
			models := config.Models{Simple: "glm-flash", Standard: "glm-air", Complex: "glm-max"}
			levels, err := routing.NewLevels(t.Context(), contextWindow(200_000), models)
			require.NoError(t, err)
			classifier := newCountingClassifier(nil)
			classifier.failures.Store(testCase.failures)
			formatter := statusFormatter("work", "/Users/dev/projects/joe", testCase.repo, levels, classifier)
			// when
			result := formatter(chat.StatusInfo{Tokens: 50_000, Subagents: testCase.subagents})
			// then
			assert.Equal(t, testCase.expected, result)
		})
	}
}
