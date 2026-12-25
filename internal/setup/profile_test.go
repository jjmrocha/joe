package setup

import (
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/jjmrocha/ai-toolkit/decision"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/joe/internal/config"
	"github.com/jjmrocha/joe/internal/instructions"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testModel           = "z-ai/glm-5.3-flash"
	testOllamaModel     = "qwen3"
	testClassifierModel = "typesafe/jev-1.13"
	testKeyEnv          = "OPEN_ROUTER_KEY"
	testSimpleModel     = "qwen/qwen3.7-flash"
	testComplexModel    = "z-ai/glm-5.3"
	ollamaAnswers       = "ollama\nqwen3\nqwen3\nqwen3\nclaude\nno\nollama\nqwen3\n"
)

var (
	testModels   = config.Models{Simple: testSimpleModel, Standard: testModel, Complex: testComplexModel}
	ollamaModels = config.Models{Simple: testOllamaModel, Standard: testOllamaModel, Complex: testOllamaModel}
)

func configDir(t testing.TB) string {
	t.Helper()

	return filepath.Join(t.TempDir(), "joe")
}

func readProfile(t *testing.T, dir string) (config.Config, string) {
	t.Helper()

	raw, err := os.ReadFile(filepath.Join(dir, "default.json"))
	require.NoError(t, err)

	var result config.Config
	require.NoError(t, json.Unmarshal(raw, &result))

	return result, string(raw)
}

func fakeLookPath(t *testing.T, installed ...string) {
	t.Helper()

	previous := lookPath
	t.Cleanup(func() { lookPath = previous })

	lookPath = func(file string) (string, error) {
		if slices.Contains(installed, file) {
			return "/usr/local/bin/" + file, nil
		}

		return "", exec.ErrNotFound
	}
}

func limitFileSize(t *testing.T, bytes uint64) {
	t.Helper()

	var previous syscall.Rlimit
	require.NoError(t, syscall.Getrlimit(syscall.RLIMIT_FSIZE, &previous))
	require.NoError(t, syscall.Setrlimit(syscall.RLIMIT_FSIZE, &syscall.Rlimit{Cur: bytes, Max: previous.Max}))
	t.Cleanup(func() { require.NoError(t, syscall.Setrlimit(syscall.RLIMIT_FSIZE, &previous)) })
}

func TestEnsureProfile(t *testing.T) {
	t.Run("writes the profile every answer describes", func(t *testing.T) {
		// given
		dir := configDir(t)
		kbPath := t.TempDir()
		in := strings.NewReader("openrouter\n" + testSimpleModel + "\n" + testModel + "\n" + testComplexModel + "\nOPEN_ROUTER_KEY\nclaude\nyes\n" + kbPath + "\nopenrouter\n" + testClassifierModel + "\nOPEN_ROUTER_KEY\n")
		// when
		err := EnsureProfile(config.DirsAt(dir), in, io.Discard)
		// then
		require.NoError(t, err)

		result, _ := readProfile(t, dir)
		assert.Equal(t, instructions.KindClaude, result.Instructions)
		assert.Equal(t, config.LLM{Provider: llm.ProviderOpenRouter, APIKeyEnv: testKeyEnv, Models: testModels}, result.LLM)
		assert.Equal(t, kbPath, result.KBPath)
		assert.Equal(t, config.Classifier{Provider: decision.ProviderOpenRouter, APIKeyEnv: testKeyEnv, Model: testClassifierModel}, result.Classifier)
		assert.Empty(t, result.Skills)
		assert.Empty(t, result.MCPsOn)
		assert.Empty(t, result.MCPClients())
	})

	t.Run("creates the folder for the user's skills and an AGENTS.md", func(t *testing.T) {
		// given
		dir := configDir(t)
		// when
		err := EnsureProfile(config.DirsAt(dir), strings.NewReader(ollamaAnswers), io.Discard)
		// then
		require.NoError(t, err)
		assert.FileExists(t, filepath.Join(dir, "default.json"))
		assert.DirExists(t, filepath.Join(dir, "skills"))
		assert.FileExists(t, filepath.Join(dir, "AGENTS.md"))
	})

	t.Run("enables the explorer and the reviewer", func(t *testing.T) {
		// given
		dir := configDir(t)
		expected := config.Subagent{Enabled: true}
		// when
		err := EnsureProfile(config.DirsAt(dir), strings.NewReader(ollamaAnswers), io.Discard)
		// then
		require.NoError(t, err)

		result, _ := readProfile(t, dir)
		assert.Equal(t, expected, result.Subagents.Explorer)
		assert.Equal(t, expected, result.Subagents.Reviewer)
	})

	t.Run("enables the researcher only when donsetch and npx are installed", func(t *testing.T) {
		testCases := []struct {
			name      string
			installed []string
			expected  bool
		}{
			{name: "both installed", installed: []string{"donsetch", "npx"}, expected: true},
			{name: "donsetch missing", installed: []string{"npx"}, expected: false},
		}

		for _, testCase := range testCases {
			t.Run(testCase.name, func(t *testing.T) {
				// given
				fakeLookPath(t, testCase.installed...)
				dir := configDir(t)
				// when
				err := EnsureProfile(config.DirsAt(dir), strings.NewReader(ollamaAnswers), io.Discard)
				// then
				require.NoError(t, err)

				result, _ := readProfile(t, dir)
				assert.Equal(t, testCase.expected, result.Subagents.Researcher.Enabled)
			})
		}
	})

	t.Run("asks no key question for ollama and leaves out what the answers do not set", func(t *testing.T) {
		// given
		dir := configDir(t)

		var out strings.Builder
		// when
		err := EnsureProfile(config.DirsAt(dir), strings.NewReader(ollamaAnswers), &out)
		// then
		require.NoError(t, err)

		result, raw := readProfile(t, dir)
		assert.Equal(t, config.LLM{Provider: llm.ProviderOllama, Models: ollamaModels}, result.LLM)
		assert.Equal(t, config.Classifier{Provider: decision.ProviderOllama, Model: testOllamaModel}, result.Classifier)
		assert.NotContains(t, raw, "api-key-env")
		assert.NotContains(t, raw, "base-url")
		assert.NotContains(t, raw, "kb-path")
		assert.Contains(t, out.String(), "Classifier provider [llamacpp, ollama, openrouter]")
		assert.NotContains(t, out.String(), "API key variable")
	})

	t.Run("asks no key question for a llamacpp provider", func(t *testing.T) {
		// given
		dir := configDir(t)
		in := strings.NewReader("llamacpp\nggml-org/LFM3-Omni-2B-GGUF:Q8_0\nggml-org/LFM3-Omni-2B-GGUF:Q8_0\nggml-org/Inkling-2-Mini-GGUF:IQ4_NL\nagents\nno\nollama\nqwen3\n")
		expected := config.LLM{
			Provider: llm.ProviderLlamaCpp,
			Models: config.Models{
				Simple:   "ggml-org/LFM3-Omni-2B-GGUF:Q8_0",
				Standard: "ggml-org/LFM3-Omni-2B-GGUF:Q8_0",
				Complex:  "ggml-org/Inkling-2-Mini-GGUF:IQ4_NL",
			},
		}

		var out strings.Builder
		// when
		err := EnsureProfile(config.DirsAt(dir), in, &out)
		// then
		require.NoError(t, err)

		result, _ := readProfile(t, dir)
		assert.Equal(t, expected, result.LLM)
		assert.Equal(t, instructions.KindAgents, result.Instructions)
		assert.NotContains(t, out.String(), "Name of the API key variable")
	})

	t.Run("asks no key question for a llamacpp classifier", func(t *testing.T) {
		// given
		dir := configDir(t)
		in := strings.NewReader("ollama\nqwen3\nqwen3\nqwen3\nagents\nno\nllamacpp\nggml-org/Kev-4B-GGUF:Q4_K_M\n")

		var out strings.Builder
		// when
		err := EnsureProfile(config.DirsAt(dir), in, &out)
		// then
		require.NoError(t, err)

		result, _ := readProfile(t, dir)
		assert.Equal(t, config.Classifier{Provider: decision.ProviderLlamaCpp, Model: "ggml-org/Kev-4B-GGUF:Q4_K_M"}, result.Classifier)
		assert.NotContains(t, out.String(), "classifier API key")
	})

	t.Run("opens with the intro and the folders it writes to", func(t *testing.T) {
		// given
		dir := configDir(t)

		var out strings.Builder
		// when
		err := EnsureProfile(config.DirsAt(dir), strings.NewReader(ollamaAnswers), &out)
		// then
		require.NoError(t, err)

		result := out.String()
		assert.Contains(t, result, "First run: a few questions to set up your profile")
		assert.Contains(t, result, filepath.Join(dir, "default.json"))
		assert.Contains(t, result, filepath.Join(dir, "coding-skills"))
		assert.Less(t, strings.Index(result, "First run"), strings.Index(result, "Provider"))
	})

	t.Run("lists the options it accepts", func(t *testing.T) {
		// given
		var out strings.Builder
		// when
		err := EnsureProfile(config.DirsAt(configDir(t)), strings.NewReader(ollamaAnswers), &out)
		// then
		require.NoError(t, err)
		assert.Contains(t, out.String(), "anthropic, llamacpp, ollama, openrouter")
		assert.Contains(t, out.String(), "agents, claude")
		assert.Contains(t, out.String(), "yes, no")
		assert.Contains(t, out.String(), "Classifier provider")
	})

	t.Run("asks again after an answer it cannot use", func(t *testing.T) {
		// given
		dir := configDir(t)
		in := strings.NewReader("openai\nanthropic\nbad name\nclaude-haiku-5\nclaude-opus-5\nclaude-opus-6\n\nANTHROPIC_KEY\ncodex\nagents\nno\nollama\nqwen3\n")
		expected := config.LLM{
			Provider:  llm.ProviderAnthropic,
			APIKeyEnv: "ANTHROPIC_KEY",
			Models:    config.Models{Simple: "claude-haiku-5", Standard: "claude-opus-5", Complex: "claude-opus-6"},
		}

		var out strings.Builder
		// when
		err := EnsureProfile(config.DirsAt(dir), in, &out)
		// then
		require.NoError(t, err)

		result, _ := readProfile(t, dir)
		assert.Equal(t, expected, result.LLM)
		assert.Equal(t, instructions.KindAgents, result.Instructions)
		assert.Contains(t, out.String(), `"openai" is not one of`)
		assert.Contains(t, out.String(), `"bad name" is not a valid answer`)
		assert.Contains(t, out.String(), `"codex" is not one of`)
	})

	t.Run("separates the question groups with blank lines", func(t *testing.T) {
		// given
		var out strings.Builder
		// when
		err := EnsureProfile(config.DirsAt(configDir(t)), strings.NewReader(ollamaAnswers), &out)
		// then
		require.NoError(t, err)

		result := out.String()
		assert.Contains(t, result, "Complex model: Instructions")
		assert.NotContains(t, result, "Complex model: \n\nInstructions")
		assert.Contains(t, result, "Instructions [agents, claude]: \nKnowledge base")
		assert.Contains(t, result, "Knowledge base [yes, no]: \nClassifier provider")
	})

	t.Run("expands a leading tilde in the knowledge base folder", func(t *testing.T) {
		// given
		home := t.TempDir()
		t.Setenv("HOME", home)
		require.NoError(t, os.MkdirAll(filepath.Join(home, "wiki"), 0o750))

		dir := configDir(t)
		in := strings.NewReader("ollama\nqwen3\nqwen3\nqwen3\nclaude\nyes\n~/wiki\nollama\nqwen3\n")
		// when
		err := EnsureProfile(config.DirsAt(dir), in, io.Discard)
		// then
		require.NoError(t, err)

		result, _ := readProfile(t, dir)
		assert.Equal(t, filepath.Join(home, "wiki"), result.KBPath)
	})

	t.Run("asks again for a knowledge base folder that does not exist", func(t *testing.T) {
		// given
		kbPath := t.TempDir()

		file := filepath.Join(kbPath, "notafolder")
		require.NoError(t, os.WriteFile(file, nil, 0o600))

		dir := configDir(t)
		in := strings.NewReader("ollama\nqwen3\nqwen3\nqwen3\nclaude\nyes\nwiki\n" + filepath.Join(kbPath, "gone") + "\n" + file + "\n" + kbPath + "\nollama\nqwen3\n")

		var out strings.Builder
		// when
		err := EnsureProfile(config.DirsAt(dir), in, &out)
		// then
		require.NoError(t, err)

		result, _ := readProfile(t, dir)
		assert.Equal(t, kbPath, result.KBPath)
		assert.Equal(t, 3, strings.Count(out.String(), "is not an existing folder"))
	})

	t.Run("writes nothing when an answer cannot be read", func(t *testing.T) {
		testCases := []struct {
			name  string
			input string
		}{
			{name: "no answer at all", input: ""},
			{name: "a provider and nothing more", input: "openrouter\n"},
			{name: "no knowledge base folder", input: "ollama\nqwen3\nqwen3\nqwen3\nclaude\nyes\n"},
		}

		for _, testCase := range testCases {
			t.Run(testCase.name, func(t *testing.T) {
				// given
				dir := configDir(t)
				// when
				err := EnsureProfile(config.DirsAt(dir), strings.NewReader(testCase.input), io.Discard)
				// then
				require.ErrorIs(t, err, ErrNoAnswer)
				assert.NoFileExists(t, filepath.Join(dir, "default.json"))
				assert.NoFileExists(t, filepath.Join(dir, "AGENTS.md"))
			})
		}
	})

	t.Run("leaves no profile behind when it cannot write all of it", func(t *testing.T) {
		// given
		dir := configDir(t)
		limitFileSize(t, 100)
		// when
		err := EnsureProfile(config.DirsAt(dir), strings.NewReader(ollamaAnswers), io.Discard)
		// then
		require.ErrorIs(t, err, syscall.EFBIG)
		assert.NoFileExists(t, filepath.Join(dir, "default.json"))
	})

	t.Run("leaves an existing profile alone", func(t *testing.T) {
		// given
		dir := configDir(t)
		require.NoError(t, os.MkdirAll(dir, 0o750))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "default.json"), []byte("{}"), 0o600))
		// when
		err := EnsureProfile(config.DirsAt(dir), strings.NewReader(""), io.Discard)
		// then
		require.NoError(t, err)
		assert.NoFileExists(t, filepath.Join(dir, "AGENTS.md"))
		assert.NoDirExists(t, filepath.Join(dir, "skills"))
	})

	t.Run("finishes a setup an earlier run left half done", func(t *testing.T) {
		// given
		dir := configDir(t)
		require.NoError(t, os.MkdirAll(dir, 0o750))
		// when
		err := EnsureProfile(config.DirsAt(dir), strings.NewReader(ollamaAnswers), io.Discard)
		// then
		require.NoError(t, err)
		assert.FileExists(t, filepath.Join(dir, "default.json"))
		assert.FileExists(t, filepath.Join(dir, "AGENTS.md"))
		assert.DirExists(t, filepath.Join(dir, "skills"))
	})

	t.Run("keeps an AGENTS.md an earlier run already wrote", func(t *testing.T) {
		// given
		dir := configDir(t)
		require.NoError(t, os.MkdirAll(dir, 0o750))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "AGENTS.md"), []byte("be terse"), 0o600))
		// when
		err := EnsureProfile(config.DirsAt(dir), strings.NewReader(ollamaAnswers), io.Discard)
		// then
		require.NoError(t, err)

		content, err := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
		require.NoError(t, err)
		assert.Equal(t, "be terse", string(content))
	})

	t.Run("reports a folder it cannot create", func(t *testing.T) {
		// given
		blocked := filepath.Join(t.TempDir(), "blocked")
		require.NoError(t, os.WriteFile(blocked, nil, 0o600))
		// when
		err := EnsureProfile(config.DirsAt(filepath.Join(blocked, "joe")), strings.NewReader(""), io.Discard)
		// then
		assert.Error(t, err)
	})
}
