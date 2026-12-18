package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jjmrocha/joe/internal/instructions"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testKeyEnv = "JOE_TEST_KEY"
	testModel  = "z-ai/glm-5.3-flash"

	testSimpleModel  = "qwen/qwen3.7-flash"
	testComplexModel = "z-ai/glm-5.3"
	testModels       = `{"simple": "` + testSimpleModel + `", "standard": "` + testModel + `", "complex": "` + testComplexModel + `"}`

	testClassifierModel = "typesafe/jev-1.13"
)

func validProfile() string {
	return `{
  "instructions": "claude",
  "llm": {
    "provider": "openrouter",
    "api-key-env": "` + testKeyEnv + `",
    "models": ` + testModels + `
  },
  "skills": ["removing-ai-tells"],
  "mcps": {
    "context7": {"command": "npx", "args": ["-y", "@upstash/context7-mcp"], "timeout": 60}
  },
  "mcps-on": ["context7"],
  "classifier": {"provider": "ollama", "model": "` + testClassifierModel + `"},
  "subagents": {
    "explorer": {"enabled": true},
    "reviewer": {"enabled": true},
    "researcher": {"enabled": true}
  }
}`
}

func configDir(t testing.TB) string {
	t.Helper()

	return filepath.Join(t.TempDir(), "joe")
}

func writeProfile(t testing.TB, dir, profile, content string) {
	t.Helper()

	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("MkdirAll(%s): %v", dir, err)
	}

	path := filepath.Join(dir, profile+".json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile(%s): %v", path, err)
	}
}

func TestLoad(t *testing.T) {
	t.Run("reads the named profile", func(t *testing.T) {
		// given
		t.Setenv(testKeyEnv, "sk-test")

		dir := configDir(t)
		writeProfile(t, dir, "local", validProfile())
		// when
		result, err := Load(DirsAt(dir), "local")
		// then
		require.NoError(t, err)
		assert.Equal(t, Models{Simple: testSimpleModel, Standard: testModel, Complex: testComplexModel}, result.LLM.Models)
		assert.Equal(t, "sk-test", result.LLMConfig().APIKey)
		assert.Equal(t, []string{"removing-ai-tells"}, result.Skills)
		assert.Equal(t, []string{"context7"}, result.MCPsOn)
		assert.Equal(t, instructions.KindClaude, result.Instructions)
	})

	t.Run("reports a missing named profile", func(t *testing.T) {
		// given
		dir := configDir(t)
		// when
		_, err := Load(DirsAt(dir), "nope")
		// then
		assert.ErrorIs(t, err, ErrProfileNotFound)
	})

	t.Run("rejects a profile name that is not a bare name", func(t *testing.T) {
		testCases := []struct {
			name    string
			profile string
		}{
			{name: "empty", profile: ""},
			{name: "separator", profile: "sub/local"},
			{name: "parent", profile: ".."},
			{name: "traversal", profile: "../../etc/hosts"},
			{name: "extension", profile: "local.json"},
		}

		for _, testCase := range testCases {
			t.Run(testCase.name, func(t *testing.T) {
				// given
				dir := configDir(t)
				// when
				_, err := Load(DirsAt(dir), testCase.profile)
				// then
				assert.ErrorIs(t, err, ErrInvalidProfileName)
			})
		}
	})

	t.Run("rejects a file it cannot read as a profile", func(t *testing.T) {
		testCases := []struct {
			name    string
			content string
		}{
			{name: "malformed json", content: "{"},
			{name: "unknown key", content: `{"instructions": "claude", "mcp": {}}`},
		}

		for _, testCase := range testCases {
			t.Run(testCase.name, func(t *testing.T) {
				// given
				dir := configDir(t)
				writeProfile(t, dir, "local", testCase.content)
				// when
				_, err := Load(DirsAt(dir), "local")
				// then
				require.Error(t, err)
				assert.Contains(t, err.Error(), filepath.Join(dir, "local.json"))
			})
		}
	})

	t.Run("rejects invalid values", func(t *testing.T) {
		testCases := []struct {
			name     string
			content  string
			expected error
		}{
			{
				name:     "instructions",
				content:  profileWith(`"instructions": "codex"`),
				expected: instructions.ErrInvalidKind,
			},
			{
				name:     "provider",
				content:  profileWith(`"llm": {"provider": "openai", "api-key-env": "` + testKeyEnv + `", "models": ` + testModels + `}`),
				expected: ErrInvalidProvider,
			},
			{
				name:     "model",
				content:  profileWith(`"llm": {"provider": "openrouter", "api-key-env": "` + testKeyEnv + `", "models": {"simple": "s", "standard": "", "complex": "c"}}`),
				expected: ErrMissingModel,
			},
			{
				name:     "unset api key variable",
				content:  profileWith(`"llm": {"provider": "openrouter", "api-key-env": "JOE_TEST_UNSET", "models": ` + testModels + `}`),
				expected: ErrMissingAPIKey,
			},
			{
				name:     "no api key variable",
				content:  profileWith(`"llm": {"provider": "anthropic", "models": ` + testModels + `}`),
				expected: ErrMissingAPIKey,
			},
			{
				name:     "boot server not registered",
				content:  profileWith(`"mcps-on": ["github"]`),
				expected: ErrUnknownMCP,
			},
			{
				name:     "skill name that is not a bare name",
				content:  profileWith(`"skills": ["../../etc/hosts"]`),
				expected: ErrInvalidSkillName,
			},
			{
				name:     "kb path that is not absolute",
				content:  profileWith(`"kb-path": "wiki"`),
				expected: ErrInvalidKBPath,
			},
			{
				name:     "kb path that is a tilde",
				content:  profileWith(`"kb-path": "~/wiki"`),
				expected: ErrInvalidKBPath,
			},
			{
				name:     "classifier provider",
				content:  profileWith(`"classifier": {"provider": "typesafe", "api-key-env": "` + testKeyEnv + `", "model": "` + testClassifierModel + `"}`),
				expected: ErrInvalidClassifierProvider,
			},
			{
				name:     "classifier model",
				content:  profileWith(`"classifier": {"provider": "openrouter", "api-key-env": "` + testKeyEnv + `", "model": ""}`),
				expected: ErrMissingModel,
			},
			{
				name:     "ollama classifier model",
				content:  profileWith(`"classifier": {"provider": "ollama", "model": ""}`),
				expected: ErrMissingModel,
			},
			{
				name:     "classifier unset api key variable",
				content:  profileWith(`"classifier": {"provider": "openrouter", "api-key-env": "JOE_TEST_UNSET", "model": "` + testClassifierModel + `"}`),
				expected: ErrMissingAPIKey,
			},
			{
				name:     "classifier no api key variable",
				content:  profileWith(`"classifier": {"provider": "openrouter", "model": "` + testClassifierModel + `"}`),
				expected: ErrMissingAPIKey,
			},
		}

		for _, testCase := range testCases {
			t.Run(testCase.name, func(t *testing.T) {
				// given
				t.Setenv(testKeyEnv, "sk-test")

				dir := configDir(t)
				writeProfile(t, dir, "local", testCase.content)
				// when
				_, err := Load(DirsAt(dir), "local")
				// then
				assert.ErrorIs(t, err, testCase.expected)
			})
		}
	})

	t.Run("reports every fault in one pass", func(t *testing.T) {
		// given
		dir := configDir(t)
		content := profileWith(`"instructions": "codex"`, `"llm": {"provider": "openai", "models": {"simple": "", "standard": "", "complex": ""}}`)
		writeProfile(t, dir, "local", content)
		// when
		_, err := Load(DirsAt(dir), "local")
		// then
		assert.ErrorIs(t, err, instructions.ErrInvalidKind)
		assert.ErrorIs(t, err, ErrInvalidProvider)
		assert.ErrorIs(t, err, ErrMissingModel)
	})

	t.Run("names each level that has no model", func(t *testing.T) {
		// given
		t.Setenv(testKeyEnv, "sk-test")

		dir := configDir(t)
		writeProfile(t, dir, "local", profileWith(`"llm": {"provider": "openrouter", "api-key-env": "`+testKeyEnv+`", "models": {"simple": "", "standard": "", "complex": ""}}`))
		// when
		_, err := Load(DirsAt(dir), "local")
		// then
		require.ErrorIs(t, err, ErrMissingModel)
		for _, level := range []string{"simple", "standard", "complex"} {
			assert.ErrorContains(t, err, "llm.models."+level+": ")
		}
	})

	t.Run("rejects a profile with a single model and an effort", func(t *testing.T) {
		// given
		t.Setenv(testKeyEnv, "sk-test")

		dir := configDir(t)
		writeProfile(t, dir, "local", profileWith(`"llm": {"provider": "openrouter", "api-key-env": "`+testKeyEnv+`", "model": "`+testModel+`", "effort": "medium"}`))
		// when
		_, err := Load(DirsAt(dir), "local")
		// then
		assert.ErrorContains(t, err, `unknown field "model"`)
	})

	t.Run("accepts ollama without an api key", func(t *testing.T) {
		// given
		dir := configDir(t)
		content := profileWith(`"llm": {"provider": "ollama", "base-url": "http://localhost:11434", "models": ` + testModels + `}`)
		writeProfile(t, dir, "local", content)
		// when
		result, err := Load(DirsAt(dir), "local")
		// then
		require.NoError(t, err)
		assert.Empty(t, result.LLMConfig().APIKey)
		assert.Equal(t, "http://localhost:11434", result.LLMConfig().BaseURL)
	})

	t.Run("accepts llamacpp without an api key", func(t *testing.T) {
		// given
		dir := configDir(t)
		content := profileWith(`"llm": {"provider": "llamacpp", "base-url": "http://localhost:9931", "models": ` + testModels + `}`)
		writeProfile(t, dir, "local", content)
		// when
		result, err := Load(DirsAt(dir), "local")
		// then
		require.NoError(t, err)
		assert.Empty(t, result.LLMConfig().APIKey)
		assert.Equal(t, "http://localhost:9931", result.LLMConfig().BaseURL)
	})

	t.Run("carries the api key of a llamacpp provider", func(t *testing.T) {
		// given
		dir := configDir(t)
		content := profileWith(`"llm": {"provider": "llamacpp", "api-key-env": "` + testKeyEnv + `", "models": ` + testModels + `}`)
		writeProfile(t, dir, "local", content)

		t.Setenv(testKeyEnv, "sk-test")
		// when
		result, err := Load(DirsAt(dir), "local")
		// then
		require.NoError(t, err)
		assert.Equal(t, "sk-test", result.LLMConfig().APIKey)
	})

	t.Run("rejects a llamacpp provider whose api key variable is empty", func(t *testing.T) {
		// given
		dir := configDir(t)
		content := profileWith(`"llm": {"provider": "llamacpp", "api-key-env": "` + testKeyEnv + `", "models": ` + testModels + `}`)
		writeProfile(t, dir, "local", content)

		t.Setenv(testKeyEnv, "")
		// when
		_, err := Load(DirsAt(dir), "local")
		// then
		assert.ErrorIs(t, err, ErrMissingAPIKey)
		assert.NotContains(t, err.Error(), "classifier:")
	})

	t.Run("carries an absolute kb path", func(t *testing.T) {
		// given
		dir := configDir(t)
		content := profileWith(`"kb-path": "/srv/wiki"`)
		writeProfile(t, dir, "local", content)

		t.Setenv(testKeyEnv, "sk-test")
		// when
		result, err := Load(DirsAt(dir), "local")
		// then
		require.NoError(t, err)
		assert.Equal(t, "/srv/wiki", result.KBPath)
	})

	t.Run("leaves the kb path empty when the profile omits it", func(t *testing.T) {
		// given
		dir := configDir(t)
		writeProfile(t, dir, "local", profileWith())

		t.Setenv(testKeyEnv, "sk-test")
		// when
		result, err := Load(DirsAt(dir), "local")
		// then
		require.NoError(t, err)
		assert.Empty(t, result.KBPath)
	})

	t.Run("carries the classifier block", func(t *testing.T) {
		// given
		dir := configDir(t)
		content := profileWith(`"classifier": {"provider": "openrouter", "api-key-env": "` + testKeyEnv + `", "model": "` + testClassifierModel + `"}`)
		writeProfile(t, dir, "local", content)

		t.Setenv(testKeyEnv, "sk-test")
		// when
		result, err := Load(DirsAt(dir), "local")
		// then
		require.NoError(t, err)
		assert.Equal(t, testClassifierModel, result.Classifier.Model)
	})

	t.Run("accepts an ollama classifier without an api key", func(t *testing.T) {
		// given
		dir := configDir(t)
		content := profileWith(`"classifier": {"provider": "ollama", "model": "qwen3"}`)
		writeProfile(t, dir, "local", content)

		t.Setenv(testKeyEnv, "sk-test")
		// when
		result, err := Load(DirsAt(dir), "local")
		// then
		require.NoError(t, err)
		assert.Empty(t, result.ClassifierConfig().APIKey)
		assert.Equal(t, "qwen3", result.ClassifierConfig().Model)
	})

	t.Run("accepts a llamacpp classifier without an api key", func(t *testing.T) {
		// given
		dir := configDir(t)
		content := profileWith(`"classifier": {"provider": "llamacpp", "model": "ggml-org/Kev-4B-GGUF:Q4_K_M"}`)
		writeProfile(t, dir, "local", content)

		t.Setenv(testKeyEnv, "sk-test")
		// when
		result, err := Load(DirsAt(dir), "local")
		// then
		require.NoError(t, err)
		assert.Empty(t, result.ClassifierConfig().APIKey)
		assert.Equal(t, "ggml-org/Kev-4B-GGUF:Q4_K_M", result.ClassifierConfig().Model)
	})

	t.Run("carries the api key of a llamacpp classifier", func(t *testing.T) {
		// given
		dir := configDir(t)
		content := profileWith(`"classifier": {"provider": "llamacpp", "api-key-env": "` + testKeyEnv + `", "model": "ggml-org/Kev-4B-GGUF:Q4_K_M"}`)
		writeProfile(t, dir, "local", content)

		t.Setenv(testKeyEnv, "sk-test")
		// when
		result, err := Load(DirsAt(dir), "local")
		// then
		require.NoError(t, err)
		assert.Equal(t, "sk-test", result.ClassifierConfig().APIKey)
	})

	t.Run("rejects a llamacpp classifier whose api key variable is empty", func(t *testing.T) {
		// given
		dir := configDir(t)
		content := profileWith(`"llm": {"provider": "ollama", "models": `+testModels+`}`, `"classifier": {"provider": "llamacpp", "api-key-env": "`+testKeyEnv+`", "model": "ggml-org/Kev-4B-GGUF:Q4_K_M"}`)
		writeProfile(t, dir, "local", content)

		t.Setenv(testKeyEnv, "")
		// when
		_, err := Load(DirsAt(dir), "local")
		// then
		assert.ErrorIs(t, err, ErrMissingAPIKey)
		assert.ErrorContains(t, err, "classifier:")
	})

	t.Run("rejects a profile without a classifier", func(t *testing.T) {
		// given
		dir := configDir(t)
		writeProfile(t, dir, "local", profileWith(`"classifier":`))

		t.Setenv(testKeyEnv, "sk-test")
		// when
		_, err := Load(DirsAt(dir), "local")
		// then
		assert.ErrorIs(t, err, ErrInvalidClassifierProvider)
		assert.ErrorIs(t, err, ErrMissingModel)
	})

	t.Run("carries the subagents section", func(t *testing.T) {
		// given
		t.Setenv(testKeyEnv, "sk-test")

		dir := configDir(t)
		writeProfile(t, dir, "local", validProfile())
		// when
		result, err := Load(DirsAt(dir), "local")
		// then
		require.NoError(t, err)
		expected := Subagents{
			Explorer:   Subagent{Enabled: true},
			Reviewer:   Subagent{Enabled: true},
			Researcher: Subagent{Enabled: true},
		}
		assert.Equal(t, expected, result.Subagents)
	})

	t.Run("leaves the explorer disabled when the profile omits enabled", func(t *testing.T) {
		// given
		dir := configDir(t)
		content := profileWith(`"subagents": {"explorer": {}, "reviewer": {}, "researcher": {}}`)
		writeProfile(t, dir, "local", content)

		t.Setenv(testKeyEnv, "sk-test")
		// when
		result, err := Load(DirsAt(dir), "local")
		// then
		require.NoError(t, err)
		assert.False(t, result.Subagents.Explorer.Enabled)
	})

	t.Run("leaves every subagent disabled without a subagents section", func(t *testing.T) {
		// given
		t.Setenv(testKeyEnv, "sk-test")

		dir := configDir(t)
		writeProfile(t, dir, "local", profileWith(`"subagents":`))
		// when
		result, err := Load(DirsAt(dir), "local")
		// then
		require.NoError(t, err)
		assert.Equal(t, Subagents{}, result.Subagents)
	})

	t.Run("rejects a subagent that names a model or an effort", func(t *testing.T) {
		for _, setting := range []string{"model", "effort"} {
			t.Run(setting, func(t *testing.T) {
				// given
				t.Setenv(testKeyEnv, "sk-test")

				dir := configDir(t)
				writeProfile(t, dir, "local", profileWith(`"subagents": {"explorer": {"`+setting+`": "low", "enabled": true}}`))
				// when
				_, err := Load(DirsAt(dir), "local")
				// then
				require.Error(t, err)
				assert.Contains(t, err.Error(), `unknown field "`+setting+`"`)
			})
		}
	})
}
