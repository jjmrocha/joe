package child

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jjmrocha/ai-toolkit/agent"
	"github.com/jjmrocha/ai-toolkit/decision"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/ai-toolkit/mcp"
	"github.com/jjmrocha/ai-toolkit/subagent"
	"github.com/jjmrocha/ai-toolkit/tools"
	"github.com/jjmrocha/joe/internal/guard"
	"github.com/jjmrocha/joe/internal/toolpacks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testName        = "helper"
	testDescription = "Helps with one task."
	testModel       = "test"
	modelInfo       = `{"model_info":{"general.architecture":"test","test.context_length":8192}}`
)

type fakePack struct {
	closed bool
}

func (p *fakePack) Close() error {
	p.closed = true
	return nil
}

func (p *fakePack) Instructions() *mcp.Instruction {
	return &mcp.Instruction{Name: "fake", Text: "Use the fake tools."}
}

func newLLM(t *testing.T, handler http.HandlerFunc) *llm.LLM {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	client, err := llm.New(llm.Config{Provider: llm.ProviderOllama, BaseURL: server.URL})
	require.NoError(t, err)

	return client
}

func knownModel(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = io.WriteString(w, modelInfo)
}

func newClassifier(t *testing.T) *decision.Decision {
	t.Helper()

	classifier, err := decision.New(decision.Config{Provider: decision.ProviderOllama, Model: "guard", BaseURL: "http://127.0.0.1:1"})
	require.NoError(t, err)

	return classifier
}

func newEnv(t *testing.T, client *llm.LLM) Env {
	t.Helper()

	return Env{LLM: client, Model: testModel, Effort: llm.EffortLow, Classifier: newClassifier(t), RepoPath: "/src/joe"}
}

func newSpec(pack *fakePack, prompts *[][]mcp.Instruction) Spec {
	return Spec{
		Name:        testName,
		Description: testDescription,
		Guard:       guard.Paths{Repo: "/src/joe"},
		OpenPacks: func(_ context.Context, _ *tools.ToolBox, toolPacks *toolpacks.Set) error {
			return toolPacks.Add(pack, nil)
		},
		Prompt: func(toolInstructions []mcp.Instruction) string {
			*prompts = append(*prompts, toolInstructions)
			return "You help."
		},
	}
}

func TestRegister(t *testing.T) {
	t.Run("registers the subagent with its name and description", func(t *testing.T) {
		// given
		manager := subagent.NewManager()
		spec := newSpec(&fakePack{}, &[][]mcp.Instruction{})
		expected := []subagent.Info{{Name: testName, Description: testDescription}}
		// when
		closeFn, err := Register(t.Context(), manager, newEnv(t, newLLM(t, knownModel)), spec)
		// then
		require.NoError(t, err)
		t.Cleanup(closeFn)
		assert.Equal(t, expected, manager.Agents())
	})

	t.Run("builds the prompt from the instructions of the opened packs", func(t *testing.T) {
		// given
		var result [][]mcp.Instruction

		spec := newSpec(&fakePack{}, &result)
		expected := [][]mcp.Instruction{{{Name: "fake", Text: "Use the fake tools."}}}
		// when
		closeFn, err := Register(t.Context(), subagent.NewManager(), newEnv(t, newLLM(t, knownModel)), spec)
		// then
		require.NoError(t, err)
		t.Cleanup(closeFn)
		assert.Equal(t, expected, result)
	})

	t.Run("closes the packs through the function it returns", func(t *testing.T) {
		// given
		pack := &fakePack{}

		closeFn, err := Register(t.Context(), subagent.NewManager(), newEnv(t, newLLM(t, knownModel)), newSpec(pack, &[][]mcp.Instruction{}))
		require.NoError(t, err)
		// when
		closeFn()
		// then
		assert.True(t, pack.closed)
	})

	t.Run("closes the opened packs when a later step fails", func(t *testing.T) {
		// given
		pack := &fakePack{}
		spec := newSpec(pack, &[][]mcp.Instruction{})
		spec.Name = ""
		// when
		_, err := Register(t.Context(), subagent.NewManager(), newEnv(t, newLLM(t, knownModel)), spec)
		// then
		require.ErrorIs(t, err, subagent.ErrNoName)
		assert.True(t, pack.closed)
	})

	t.Run("returns the packs error and registers nothing", func(t *testing.T) {
		// given
		manager := subagent.NewManager()
		failure := errors.New("no uvx")
		spec := newSpec(&fakePack{}, &[][]mcp.Instruction{})
		spec.OpenPacks = func(context.Context, *tools.ToolBox, *toolpacks.Set) error { return failure }
		// when
		_, err := Register(t.Context(), manager, newEnv(t, newLLM(t, knownModel)), spec)
		// then
		require.ErrorIs(t, err, failure)
		assert.Empty(t, manager.Agents())
	})

	t.Run("looks up the spec's model through the given client", func(t *testing.T) {
		// given
		var looked []string
		client := newLLM(t, func(w http.ResponseWriter, r *http.Request) {
			var body struct {
				Model string `json:"model"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			looked = append(looked, body.Model)
			knownModel(w, r)
		})
		spec := newSpec(&fakePack{}, &[][]mcp.Instruction{})
		// when
		closeFn, err := Register(t.Context(), subagent.NewManager(), newEnv(t, client), spec)
		// then
		require.NoError(t, err)
		t.Cleanup(closeFn)
		assert.Equal(t, []string{testModel}, looked)
	})

	t.Run("names the agent step when the model is unknown", func(t *testing.T) {
		// given
		client := newLLM(t, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		})
		spec := newSpec(&fakePack{}, &[][]mcp.Instruction{})
		// when
		_, err := Register(t.Context(), subagent.NewManager(), newEnv(t, client), spec)
		// then
		require.ErrorIs(t, err, llm.ErrModelNotFound)
		assert.Contains(t, err.Error(), "agent: ")
	})

	t.Run("runs each task on the model and the effort the interceptor picks", func(t *testing.T) {
		testCases := []struct {
			name           string
			interceptor    agent.Interceptor
			expectedModel  string
			expectedEffort llm.Effort
		}{
			{
				name: "picked",
				interceptor: func(context.Context, []llm.Message, string) agent.Interception {
					return agent.Interception{Model: "chosen", Effort: llm.EffortMax}
				},
				expectedModel:  "chosen",
				expectedEffort: llm.EffortMax,
			},
			{
				name:           "nothing picked",
				interceptor:    func(context.Context, []llm.Message, string) agent.Interception { return agent.Interception{} },
				expectedModel:  testModel,
				expectedEffort: llm.EffortLow,
			},
		}

		for _, testCase := range testCases {
			t.Run(testCase.name, func(t *testing.T) {
				// given
				client := newLLM(t, func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Path != "/api/chat" {
						knownModel(w, r)
						return
					}

					w.Header().Set("Content-Type", "application/json")
					_, _ = io.WriteString(w, `{"message":{"content":"the answer"},"done":true}`)
				})
				manager := subagent.NewManager()

				var conversation []llm.Message

				manager.SetDebugger(func(_ string, messages []llm.Message, _ error) { conversation = messages })

				env := newEnv(t, client)
				env.Interceptor = testCase.interceptor

				closeFn, err := Register(t.Context(), manager, env, newSpec(&fakePack{}, &[][]mcp.Instruction{}))
				require.NoError(t, err)
				t.Cleanup(closeFn)
				// when
				_, err = manager.Run(t.Context(), testName, "find it")
				// then
				require.NoError(t, err)
				require.NotEmpty(t, conversation)

				result, isReply := conversation[len(conversation)-1].(llm.AssistantMessage)
				require.True(t, isReply)
				assert.Equal(t, testCase.expectedModel, result.Model)
				assert.Equal(t, testCase.expectedEffort, result.Effort)
			})
		}
	})
}
