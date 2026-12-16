//go:build eval

package evals

import (
	"cmp"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/jjmrocha/ai-toolkit/agent"
	"github.com/jjmrocha/ai-toolkit/decision"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/joe/internal/config"
	"github.com/jjmrocha/joe/internal/routing"
	"github.com/jjmrocha/joe/internal/skills"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type routingCase struct {
	Name      string `json:"name"`
	LastReply string `json:"last_reply"`
	Message   string `json:"message"`
	Skill     string `json:"skill"`
	NeedsKB   bool   `json:"needs_kb"`
}

func loadRoutingCases(t *testing.T) []routingCase {
	t.Helper()

	raw, err := os.ReadFile("cases/routing.json")
	require.NoError(t, err)

	var cases []routingCase
	require.NoError(t, json.Unmarshal(raw, &cases))

	return cases
}

func newInterceptor(t *testing.T, cfg *config.Config) agent.Interceptor {
	t.Helper()

	classifier, err := decision.New(cfg.ClassifierConfig())
	require.NoError(t, err)

	skillCollection, err := skills.Load(cfg.Skills)
	require.NoError(t, err)

	models := cfg.LLM.Models
	infos := map[string]*llm.ModelInfo{}

	for _, model := range []string{models.Simple, models.Standard, models.Complex} {
		infos[model] = &llm.ModelInfo{Name: model, ContextSize: 1_000_000, Capabilities: llm.Capabilities{Efforts: []llm.Effort{llm.EffortOff, llm.EffortLow, llm.EffortMedium, llm.EffortMax}}}
	}

	return routing.Interceptor(classifier, skillCollection, cfg.Skills, cfg.KBPath, routing.NewLevels(models, infos))
}

func history(lastReply string) []llm.Message {
	if lastReply == "" {
		return nil
	}

	return []llm.Message{llm.AssistantMessage{Content: lastReply}}
}

func routedSkill(text string) string {
	routed, found := strings.CutPrefix(text, "/")
	if !found {
		return ""
	}

	skill, _, _ := strings.Cut(routed, " ")

	return skill
}

func TestRouting(t *testing.T) {
	profile := cmp.Or(os.Getenv("JOE_EVAL_PROFILE"), config.DefaultProfile)
	cfg, err := config.Load(profile)
	require.NoError(t, err)

	intercept := newInterceptor(t, cfg)
	cases := loadRoutingCases(t)
	run, correct := 0, 0

	for _, testCase := range cases {
		t.Run(testCase.Name, func(t *testing.T) {
			if testCase.NeedsKB && cfg.KBPath == "" {
				t.Skip("the profile has no kb-path")
			}

			// given
			expected := testCase.Skill
			// when
			result := routedSkill(intercept(t.Context(), history(testCase.LastReply), testCase.Message).Text)
			// then
			run++

			if assert.Equal(t, expected, result, "message: %q", testCase.Message) {
				correct++
			}
		})
	}

	t.Logf("profile %s, decision model %s: %d of %d correct", profile, cfg.Classifier.Model, correct, run)
}
