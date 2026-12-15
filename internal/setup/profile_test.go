package setup

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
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
	testKind            = "agents"
	testProvider        = "ollama"
	testOllamaModel     = "qwen3"
	testClassifierModel = "typesafe/jev-1.13"
	testKeyEnv          = "OPEN_ROUTER_KEY"
	testSimpleModel     = "qwen/qwen3.7-flash"
	testComplexModel    = "z-ai/glm-5.3"
)

var (
	testModels   = config.Models{Simple: testSimpleModel, Standard: testModel, Complex: testComplexModel}
	ollamaModels = config.Models{Simple: testOllamaModel, Standard: testOllamaModel, Complex: testOllamaModel}
)

func TestAskPath(t *testing.T) {
	t.Run("returns an existing folder", func(t *testing.T) {
		// given
		dir := t.TempDir()
		in := bufio.NewReader(strings.NewReader(dir + "\n"))
		// when
		result, err := askPath(in, &strings.Builder{}, "Folder")
		// then
		require.NoError(t, err)
		assert.Equal(t, dir, result)
	})

	t.Run("expands a leading tilde", func(t *testing.T) {
		// given
		home := t.TempDir()
		t.Setenv("HOME", home)

		require.NoError(t, os.MkdirAll(filepath.Join(home, "wiki"), 0o750))

		in := bufio.NewReader(strings.NewReader("~/wiki\n"))
		// when
		result, err := askPath(in, &strings.Builder{}, "Folder")
		// then
		require.NoError(t, err)
		assert.Equal(t, filepath.Join(home, "wiki"), result)
	})

	t.Run("asks again for an answer that is not an existing folder", func(t *testing.T) {
		// given
		dir := t.TempDir()

		file := filepath.Join(dir, "notafolder")
		require.NoError(t, os.WriteFile(file, nil, 0o600))

		var out strings.Builder

		in := bufio.NewReader(strings.NewReader("wiki\n" + filepath.Join(dir, "gone") + "\n" + file + "\n" + dir + "\n"))
		// when
		result, err := askPath(in, &out, "Folder")
		// then
		require.NoError(t, err)
		assert.Equal(t, dir, result)
		assert.Equal(t, 3, strings.Count(out.String(), "is not an existing folder"))
	})

	t.Run("reports an answer it cannot read", func(t *testing.T) {
		// given
		in := bufio.NewReader(strings.NewReader(""))
		// when
		_, err := askPath(in, &strings.Builder{}, "Folder")
		// then
		assert.ErrorIs(t, err, ErrNoAnswer)
	})
}

func TestAskProfile(t *testing.T) {
	t.Run("collects every answer", func(t *testing.T) {
		// given
		dir := t.TempDir()
		in := bufio.NewReader(strings.NewReader("openrouter\n" + testSimpleModel + "\n" + testModel + "\n" + testComplexModel + "\nOPEN_ROUTER_KEY\nclaude\nyes\n" + dir + "\nopenrouter\n" + testClassifierModel + "\nOPEN_ROUTER_KEY\n"))
		// when
		result, err := askProfile(in, &strings.Builder{})
		// then
		require.NoError(t, err)
		assert.Equal(t, answers{
			instructions:        "claude",
			provider:            "openrouter",
			models:              testModels,
			apiKeyEnv:           testKeyEnv,
			kbPath:              dir,
			classifierProvider:  decision.ProviderOpenRouter,
			classifierModel:     testClassifierModel,
			classifierAPIKeyEnv: testKeyEnv,
		}, result)
	})

	t.Run("skips the classifier key question for an ollama classifier", func(t *testing.T) {
		// given
		var out strings.Builder

		in := bufio.NewReader(strings.NewReader("ollama\nqwen3\nqwen3\nqwen3\nagents\nno\nollama\nqwen3\n"))
		// when
		result, err := askProfile(in, &out)
		// then
		require.NoError(t, err)
		assert.Equal(t, answers{
			instructions:       testKind,
			provider:           testProvider,
			models:             ollamaModels,
			classifierProvider: decision.ProviderOllama,
			classifierModel:    testOllamaModel,
		}, result)
		assert.Contains(t, out.String(), "Classifier provider [llamacpp, ollama, openrouter]")
		assert.NotContains(t, out.String(), "classifier API key")
	})

	t.Run("skips the key question for a llamacpp provider", func(t *testing.T) {
		// given
		var out strings.Builder

		in := bufio.NewReader(strings.NewReader("llamacpp\nggml-org/LFM3-Omni-2B-GGUF:Q8_0\nggml-org/LFM3-Omni-2B-GGUF:Q8_0\nggml-org/Inkling-2-Mini-GGUF:IQ4_NL\nagents\nno\nollama\nqwen3\n"))
		// when
		result, err := askProfile(in, &out)
		// then
		require.NoError(t, err)
		assert.Equal(t, answers{
			instructions: testKind,
			provider:     llm.ProviderLlamaCpp,
			models: config.Models{
				Simple:   "ggml-org/LFM3-Omni-2B-GGUF:Q8_0",
				Standard: "ggml-org/LFM3-Omni-2B-GGUF:Q8_0",
				Complex:  "ggml-org/Inkling-2-Mini-GGUF:IQ4_NL",
			},
			classifierProvider: decision.ProviderOllama,
			classifierModel:    testOllamaModel,
		}, result)
		assert.NotContains(t, out.String(), "Name of the API key variable")
	})

	t.Run("skips the classifier key question for a llamacpp classifier", func(t *testing.T) {
		// given
		var out strings.Builder

		in := bufio.NewReader(strings.NewReader("ollama\nqwen3\nqwen3\nqwen3\nagents\nno\nllamacpp\nggml-org/Kev-4B-GGUF:Q4_K_M\n"))
		// when
		result, err := askProfile(in, &out)
		// then
		require.NoError(t, err)
		assert.Equal(t, answers{
			instructions:       testKind,
			provider:           testProvider,
			models:             ollamaModels,
			classifierProvider: decision.ProviderLlamaCpp,
			classifierModel:    "ggml-org/Kev-4B-GGUF:Q4_K_M",
		}, result)
		assert.NotContains(t, out.String(), "classifier API key")
	})

	t.Run("skips the folder question when no knowledge base is wanted", func(t *testing.T) {
		// given
		in := bufio.NewReader(strings.NewReader("ollama\nqwen3\nqwen3\nqwen3\nagents\nno\nollama\nqwen3\n"))
		// when
		result, err := askProfile(in, &strings.Builder{})
		// then
		require.NoError(t, err)
		assert.Equal(t, answers{instructions: testKind, provider: testProvider, models: ollamaModels, classifierProvider: decision.ProviderOllama, classifierModel: testOllamaModel}, result)
	})

	t.Run("opens with the intro and the folder it writes to", func(t *testing.T) {
		// given
		var out strings.Builder

		dir := configDir(t)
		in := bufio.NewReader(strings.NewReader("ollama\nqwen3\nqwen3\nqwen3\nclaude\nno\nollama\nqwen3\n"))
		// when
		_, err := askProfile(in, &out)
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

		in := bufio.NewReader(strings.NewReader("ollama\nqwen3\nqwen3\nqwen3\nclaude\nno\nollama\nqwen3\n"))
		// when
		_, err := askProfile(in, &out)
		// then
		require.NoError(t, err)
		assert.Contains(t, out.String(), "anthropic, llamacpp, ollama, openrouter")
		assert.Contains(t, out.String(), "agents, claude")
		assert.Contains(t, out.String(), "yes, no")
		assert.Contains(t, out.String(), "Classifier provider")
	})

	t.Run("asks again after an answer it cannot use", func(t *testing.T) {
		// given
		var out strings.Builder

		in := bufio.NewReader(strings.NewReader("openai\nanthropic\nbad name\nclaude-haiku-5\nclaude-opus-5\nclaude-opus-6\n\nANTHROPIC_KEY\ncodex\nagents\nno\nollama\nqwen3\n"))
		// when
		result, err := askProfile(in, &out)
		// then
		require.NoError(t, err)
		assert.Equal(t, answers{
			instructions: testKind,
			provider:     "anthropic",
			models:       config.Models{Simple: "claude-haiku-5", Standard: "claude-opus-5", Complex: "claude-opus-6"},
			apiKeyEnv:    "ANTHROPIC_KEY",

			classifierProvider: decision.ProviderOllama,
			classifierModel:    testOllamaModel,
		}, result)
		assert.Contains(t, out.String(), `"openai" is not one of`)
		assert.Contains(t, out.String(), `"bad name" is not a valid answer`)
		assert.Contains(t, out.String(), `"codex" is not one of`)
	})

	t.Run("separates the question groups with blank lines", func(t *testing.T) {
		// given
		var out strings.Builder

		in := bufio.NewReader(strings.NewReader("ollama\nqwen3\nqwen3\nqwen3\nclaude\nno\nollama\nqwen3\n"))
		// when
		_, err := askProfile(in, &out)
		// then
		require.NoError(t, err)

		result := out.String()
		assert.Contains(t, result, "Complex model: Instructions")
		assert.NotContains(t, result, "Complex model: \n\nInstructions")
		assert.Contains(t, result, "Instructions [agents, claude]: \nKnowledge base")
		assert.Contains(t, result, "Knowledge base [yes, no]: \nClassifier provider")
	})

	t.Run("reports answers it cannot read", func(t *testing.T) {
		// given
		in := bufio.NewReader(strings.NewReader("openrouter\n"))
		// when
		_, err := askProfile(in, &strings.Builder{})
		// then
		assert.ErrorIs(t, err, ErrNoAnswer)
	})
}

func TestRenderProfile(t *testing.T) {
	t.Run("writes the profile the answers describe", func(t *testing.T) {
		// given
		given := answers{
			instructions: "claude",
			provider:     "openrouter",
			models:       testModels,
			apiKeyEnv:    testKeyEnv,
		}
		// when
		content, err := renderProfile(given)
		// then
		require.NoError(t, err)

		var result config.Config

		require.NoError(t, json.Unmarshal(content, &result))
		assert.Equal(t, instructions.KindClaude, result.Instructions)
		assert.Equal(t, llm.ProviderOpenRouter, result.LLM.Provider)
		assert.Equal(t, testKeyEnv, result.LLM.APIKeyEnv)
		assert.Equal(t, testModels, result.LLM.Models)
		assert.Empty(t, result.Skills)
		assert.Empty(t, result.MCPsOn)
		assert.Empty(t, result.MCPClients())
	})

	t.Run("leaves out what the answers do not set", func(t *testing.T) {
		// given
		given := answers{instructions: testKind, provider: testProvider, models: ollamaModels}
		// when
		content, err := renderProfile(given)
		// then
		require.NoError(t, err)
		assert.NotContains(t, string(content), "api-key-env")
		assert.NotContains(t, string(content), "base-url")
		assert.NotContains(t, string(content), "kb-path")
	})

	t.Run("writes the classifier block the answers set", func(t *testing.T) {
		// given
		given := answers{instructions: testKind, provider: testProvider, models: ollamaModels, classifierProvider: decision.ProviderOpenRouter, classifierModel: testClassifierModel, classifierAPIKeyEnv: testKeyEnv}
		expected := config.Classifier{Provider: decision.ProviderOpenRouter, APIKeyEnv: testKeyEnv, Model: testClassifierModel}
		// when
		content, err := renderProfile(given)
		// then
		require.NoError(t, err)

		var result config.Config

		require.NoError(t, json.Unmarshal(content, &result))
		assert.Equal(t, expected, result.Classifier)
	})

	t.Run("writes an ollama classifier block without an api key variable", func(t *testing.T) {
		// given
		given := answers{instructions: testKind, provider: testProvider, models: ollamaModels, classifierProvider: decision.ProviderOllama, classifierModel: testOllamaModel}
		expected := config.Classifier{Provider: decision.ProviderOllama, Model: testOllamaModel}
		// when
		content, err := renderProfile(given)
		// then
		require.NoError(t, err)

		var result config.Config

		require.NoError(t, json.Unmarshal(content, &result))
		assert.Equal(t, expected, result.Classifier)
		assert.NotContains(t, string(content), "api-key-env")
	})

	t.Run("writes the kb path the answers set", func(t *testing.T) {
		// given
		given := answers{instructions: testKind, provider: testProvider, models: ollamaModels, kbPath: "/srv/wiki"}
		// when
		content, err := renderProfile(given)
		// then
		require.NoError(t, err)

		var result config.Config

		require.NoError(t, json.Unmarshal(content, &result))
		assert.Equal(t, "/srv/wiki", result.KBPath)
	})

	t.Run("enables the explorer", func(t *testing.T) {
		// given
		given := answers{instructions: testKind, provider: testProvider, models: testModels}
		expected := config.Subagent{Enabled: true}
		// when
		content, err := renderProfile(given)
		// then
		require.NoError(t, err)

		var result config.Config

		require.NoError(t, json.Unmarshal(content, &result))
		assert.Equal(t, expected, result.Subagents.Explorer)
	})

	t.Run("enables the researcher when its tools were found", func(t *testing.T) {
		// given
		given := answers{instructions: testKind, provider: testProvider, models: ollamaModels, researchTools: true}
		expected := config.Subagent{Enabled: true}
		// when
		content, err := renderProfile(given)
		// then
		require.NoError(t, err)

		var result config.Config

		require.NoError(t, json.Unmarshal(content, &result))
		assert.Equal(t, expected, result.Subagents.Researcher)
	})

	t.Run("writes the researcher disabled when its tools were not found", func(t *testing.T) {
		// given
		given := answers{instructions: testKind, provider: testProvider, models: ollamaModels}
		expected := config.Subagent{Enabled: false}
		// when
		content, err := renderProfile(given)
		// then
		require.NoError(t, err)

		var result config.Config

		require.NoError(t, json.Unmarshal(content, &result))
		assert.Equal(t, expected, result.Subagents.Researcher)
	})

	t.Run("enables the reviewer", func(t *testing.T) {
		// given
		given := answers{instructions: testKind, provider: testProvider, models: ollamaModels}
		expected := config.Subagent{Enabled: true}
		// when
		content, err := renderProfile(given)
		// then
		require.NoError(t, err)

		var result config.Config

		require.NoError(t, json.Unmarshal(content, &result))
		assert.Equal(t, expected, result.Subagents.Reviewer)
	})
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

func TestWriteProfile(t *testing.T) {
	t.Run("writes a profile that loads back", func(t *testing.T) {
		// given
		t.Setenv(testKeyEnv, "sk-test")

		dir := configDir(t)
		require.NoError(t, os.MkdirAll(dir, 0o750))
		in := strings.NewReader("openrouter\n" + testSimpleModel + "\n" + testModel + "\n" + testComplexModel + "\nOPEN_ROUTER_KEY\nclaude\nno\nopenrouter\n" + testClassifierModel + "\nOPEN_ROUTER_KEY\n")
		// when
		err := writeProfile(in, io.Discard)
		// then
		require.NoError(t, err)

		result, err := config.Load("default")
		require.NoError(t, err)
		assert.Equal(t, llm.ProviderOpenRouter, result.LLMConfig().Provider)
		assert.Equal(t, "sk-test", result.LLMConfig().APIKey)
		assert.Equal(t, instructions.KindClaude, result.Instructions)
		assert.Equal(t, testClassifierModel, result.ClassifierConfig().Model)
	})

	t.Run("enables the researcher when donsetch and npx are installed", func(t *testing.T) {
		// given
		t.Setenv(testKeyEnv, "sk-test")
		fakeLookPath(t, "donsetch", "npx")

		dir := configDir(t)
		require.NoError(t, os.MkdirAll(dir, 0o750))
		in := strings.NewReader("ollama\nqwen3\nqwen3\nqwen3\nclaude\nno\nollama\nqwen3\n")
		// when
		err := writeProfile(in, io.Discard)
		// then
		require.NoError(t, err)

		result, err := config.Load("default")
		require.NoError(t, err)
		assert.True(t, result.Subagents.Researcher.Enabled)
	})

	t.Run("disables the researcher when donsetch is missing", func(t *testing.T) {
		// given
		t.Setenv(testKeyEnv, "sk-test")
		fakeLookPath(t, "npx")

		dir := configDir(t)
		require.NoError(t, os.MkdirAll(dir, 0o750))
		in := strings.NewReader("ollama\nqwen3\nqwen3\nqwen3\nclaude\nno\nollama\nqwen3\n")
		// when
		err := writeProfile(in, io.Discard)
		// then
		require.NoError(t, err)

		result, err := config.Load("default")
		require.NoError(t, err)
		assert.False(t, result.Subagents.Researcher.Enabled)
	})

	t.Run("refuses to overwrite a profile", func(t *testing.T) {
		// given
		dir := configDir(t)
		require.NoError(t, os.MkdirAll(dir, 0o750))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "default.json"), []byte("{}"), 0o600))
		in := strings.NewReader("ollama\nqwen3\nqwen3\nqwen3\nclaude\nno\nollama\nqwen3\n")
		// when
		err := writeProfile(in, io.Discard)
		// then
		assert.Error(t, err)
	})
}
