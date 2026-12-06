package child

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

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

func llmConfig(t *testing.T) llm.Config {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, modelInfo)
	}))
	t.Cleanup(server.Close)

	return llm.Config{Provider: llm.ProviderOllama, Model: "test", BaseURL: server.URL}
}

func newClassifier(t *testing.T) *decision.Decision {
	t.Helper()

	classifier, err := decision.New(decision.Config{Provider: decision.ProviderOllama, Model: "guard", BaseURL: "http://127.0.0.1:1"})
	require.NoError(t, err)

	return classifier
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
		closeFn, err := Register(t.Context(), manager, llmConfig(t), newClassifier(t), spec)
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
		closeFn, err := Register(t.Context(), subagent.NewManager(), llmConfig(t), newClassifier(t), spec)
		// then
		require.NoError(t, err)
		t.Cleanup(closeFn)
		assert.Equal(t, expected, result)
	})

	t.Run("closes the packs through the function it returns", func(t *testing.T) {
		// given
		pack := &fakePack{}

		closeFn, err := Register(t.Context(), subagent.NewManager(), llmConfig(t), newClassifier(t), newSpec(pack, &[][]mcp.Instruction{}))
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
		_, err := Register(t.Context(), subagent.NewManager(), llmConfig(t), newClassifier(t), spec)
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
		_, err := Register(t.Context(), manager, llmConfig(t), newClassifier(t), spec)
		// then
		require.ErrorIs(t, err, failure)
		assert.Empty(t, manager.Agents())
	})

	t.Run("names the model step when the model client cannot be created", func(t *testing.T) {
		// given
		spec := newSpec(&fakePack{}, &[][]mcp.Instruction{})
		// when
		_, err := Register(t.Context(), subagent.NewManager(), llm.Config{}, newClassifier(t), spec)
		// then
		require.Error(t, err)
		assert.Contains(t, err.Error(), "model: ")
	})
}
