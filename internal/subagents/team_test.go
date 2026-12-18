package subagents

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jjmrocha/ai-chat/chat"
	"github.com/jjmrocha/ai-toolkit/agent"
	"github.com/jjmrocha/ai-toolkit/decision"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/ai-toolkit/tools"
	"github.com/jjmrocha/go-algo/fn"
	"github.com/jjmrocha/joe/internal/agents"
	"github.com/jjmrocha/joe/internal/agents/explorer"
	"github.com/jjmrocha/joe/internal/agents/researcher"
	"github.com/jjmrocha/joe/internal/agents/reviewer"
	"github.com/jjmrocha/joe/internal/config"
	"github.com/jjmrocha/joe/internal/instructions"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testStandardModel = "main"
	testChosenModel   = "chosen"
	testDefaultEffort = llm.EffortLow
	testRepoPath      = "/src/joe"
	testKBPath        = "/srv/wiki"
	answerReply       = `{"message":{"content":"the answer"},"done":true,"prompt_eval_count":20,"eval_count":10}`
	modelInfo         = `{"model_info":{"general.architecture":"test","test.context_length":8192}}`
	explorerName      = "explorer"
	reviewerName      = "reviewer"
	researcherName    = "researcher"
	dateTool          = "current_date"
)

func newModel(t *testing.T, onChat func()) *llm.LLM {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.URL.Path != "/api/chat" {
			_, _ = io.WriteString(w, modelInfo)
			return
		}

		onChat()

		_, _ = io.WriteString(w, answerReply)
	}))
	t.Cleanup(server.Close)

	model, err := llm.New(llm.Config{Provider: llm.ProviderOllama, BaseURL: server.URL})
	require.NoError(t, err)

	return model
}

type builds struct {
	envs   []agents.Env
	specs  []agents.Spec
	built  []*agents.Runtime
	onChat func()
}

func (b *builds) closed() []bool {
	return fn.Map(b.built, func(built *agents.Runtime) bool {
		_, found := built.ToolBox.Tool(dateTool)
		return !found
	})
}

func fakeBuild(t *testing.T, failures ...error) *builds {
	t.Helper()

	recorded := &builds{onChat: func() {}}

	previous := buildAgent
	t.Cleanup(func() { buildAgent = previous })

	buildAgent = func(_ context.Context, env agents.Env, spec agents.Spec) (*agents.Runtime, error) {
		index := len(recorded.specs)
		recorded.envs = append(recorded.envs, env)
		recorded.specs = append(recorded.specs, spec)

		if index < len(failures) && failures[index] != nil {
			return nil, failures[index]
		}

		fakeEnv := agents.Env{LLM: newModel(t, func() { recorded.onChat() }), Model: "test", Classifier: newClassifier(t)}

		built, err := agents.Build(t.Context(), fakeEnv, agents.Spec{Tools: []agents.ToolSet{agents.Date}})
		require.NoError(t, err)

		recorded.built = append(recorded.built, built)

		return built, nil
	}

	return recorded
}

type fakeProgress struct {
	texts []string
}

func (f *fakeProgress) SetText(text string) { f.texts = append(f.texts, text) }

func chooseModel(context.Context, []llm.Message, string) agent.Interception {
	return agent.Interception{Model: testChosenModel}
}

func newClassifier(t *testing.T) *decision.Decision {
	t.Helper()

	classifier, err := decision.New(decision.Config{Provider: decision.ProviderOllama, Model: "guard"})
	require.NoError(t, err)

	return classifier
}

func newConfig(explorerOn, reviewerOn, researcherOn bool) Config {
	return Config{
		Env: agents.Env{RepoPath: testRepoPath, KBPath: testKBPath},
		Subagents: config.Subagents{
			Explorer:   config.Subagent{Enabled: explorerOn},
			Reviewer:   config.Subagent{Enabled: reviewerOn},
			Researcher: config.Subagent{Enabled: researcherOn},
		},
		Progress: &fakeProgress{},
	}
}

func runSubagent(t *testing.T, toolBox *tools.ToolBox, name string) {
	t.Helper()

	call := llm.ToolCall{ID: "1", Name: "subagent", Arguments: map[string]any{"agent": name, "prompt": "find Run"}}
	_, err := toolBox.Execute(t.Context(), call)
	require.NoError(t, err)
}

func TestStart(t *testing.T) {
	t.Run("adds no subagent tool when no subagent is enabled", func(t *testing.T) {
		// given
		recorded := fakeBuild(t)
		toolBox := tools.NewToolBox()
		// when
		team, err := Start(t.Context(), toolBox, newConfig(false, false, false))
		// then
		require.NoError(t, err)
		require.NotNil(t, team)
		_, found := toolBox.Tool("subagent")
		assert.False(t, found)
		assert.Empty(t, recorded.specs)
	})

	t.Run("lists the enabled subagents in the tool's description", func(t *testing.T) {
		explorerListed := "- explorer: " + explorer.New(explorer.Config{}).Info().Description
		reviewerListed := "- reviewer: " + reviewer.New(reviewer.Config{}).Info().Description
		researcherListed := "- researcher: " + researcher.New(researcher.Config{}).Info().Description

		testCases := []struct {
			name    string
			config  Config
			listed  []string
			omitted []string
		}{
			{name: "explorer", config: newConfig(true, false, false), listed: []string{explorerListed}, omitted: []string{reviewerListed, researcherListed}},
			{name: "reviewer", config: newConfig(false, true, false), listed: []string{reviewerListed}, omitted: []string{explorerListed, researcherListed}},
			{name: "researcher", config: newConfig(false, false, true), listed: []string{researcherListed}, omitted: []string{explorerListed, reviewerListed}},
			{name: "explorer and reviewer", config: newConfig(true, true, false), listed: []string{explorerListed, reviewerListed}, omitted: []string{researcherListed}},
			{name: "all three", config: newConfig(true, true, true), listed: []string{explorerListed, reviewerListed, researcherListed}},
		}

		for _, testCase := range testCases {
			t.Run(testCase.name, func(t *testing.T) {
				// given
				fakeBuild(t)
				toolBox := tools.NewToolBox()
				// when
				team, err := Start(t.Context(), toolBox, testCase.config)
				// then
				require.NoError(t, err)
				t.Cleanup(team.Close)

				result, found := toolBox.Tool("subagent")
				require.True(t, found)
				for _, line := range testCase.listed {
					assert.Contains(t, result.Description, line)
				}
				for _, line := range testCase.omitted {
					assert.NotContains(t, result.Description, line)
				}
			})
		}
	})

	t.Run("builds every enabled subagent from the shared environment and its own spec", func(t *testing.T) {
		// given
		recorded := fakeBuild(t)
		cfg := newConfig(true, true, true)
		cfg.Env = agents.Env{
			Dirs:        config.DirsAt("/home/me/.config/joe"),
			LLM:         newModel(t, func() {}),
			Model:       testStandardModel,
			Effort:      testDefaultEffort,
			Interceptor: chooseModel,
			Classifier:  newClassifier(t),
			RepoPath:    testRepoPath,
			KBPath:      testKBPath,
		}
		expectedSpecs := []agents.Spec{
			explorer.New(explorer.Config{RepoPath: testRepoPath, KBPath: testKBPath}).Spec(),
			reviewer.New(reviewer.Config{RepoPath: testRepoPath}).Spec(),
			researcher.New(researcher.Config{RepoPath: testRepoPath}).Spec(),
		}
		// when
		team, err := Start(t.Context(), tools.NewToolBox(), cfg)
		// then
		require.NoError(t, err)
		t.Cleanup(team.Close)
		assert.Equal(t, expectedSpecs, recorded.specs)

		expectedEnv := cfg.Env
		expectedEnv.Interceptor = nil

		for _, result := range recorded.envs {
			assert.Equal(t, testChosenModel, result.Interceptor(t.Context(), nil, "task").Model)

			result.Interceptor = nil
			assert.Equal(t, expectedEnv, result)
		}
	})

	t.Run("gives each subagent the prompt built from its tools' instructions", func(t *testing.T) {
		repoInstructions := []instructions.Block{{Path: "/src/joe/CLAUDE.md", Content: "Do not write comments."}}

		testCases := []struct {
			name   string
			config Config
			member member
		}{
			{name: explorerName, config: newConfig(true, false, false), member: explorer.New(explorer.Config{RepoPath: testRepoPath, KBPath: testKBPath})},
			{name: reviewerName, config: newConfig(false, true, false), member: reviewer.New(reviewer.Config{RepoPath: testRepoPath, RepoInstructions: repoInstructions})},
			{name: researcherName, config: newConfig(false, false, true), member: researcher.New(researcher.Config{RepoPath: testRepoPath})},
		}

		for _, testCase := range testCases {
			t.Run(testCase.name, func(t *testing.T) {
				// given
				recorded := fakeBuild(t)
				toolBox := tools.NewToolBox()
				cfg := testCase.config
				cfg.RepoInstructions = repoInstructions

				team, err := Start(t.Context(), toolBox, cfg)
				require.NoError(t, err)
				t.Cleanup(team.Close)

				var result []llm.Message

				team.SetDebugger(func(_ string, messages []llm.Message, _ error) { result = messages })
				// when
				runSubagent(t, toolBox, testCase.name)
				// then
				require.NotEmpty(t, result)

				expected := testCase.member.Prompt(recorded.built[0].ToolInstructions())
				assert.Equal(t, llm.SystemMessage{Content: expected}, result[0])
			})
		}
	})

	t.Run("names the subagent that cannot be built and closes the ones built before it", func(t *testing.T) {
		failure := errors.New("no uvx")

		testCases := []struct {
			name           string
			failures       []error
			expectedClosed []bool
		}{
			{name: explorerName, failures: []error{failure}, expectedClosed: []bool{}},
			{name: reviewerName, failures: []error{nil, failure}, expectedClosed: []bool{true}},
			{name: researcherName, failures: []error{nil, nil, failure}, expectedClosed: []bool{true, true}},
		}

		for _, testCase := range testCases {
			t.Run(testCase.name, func(t *testing.T) {
				// given
				recorded := fakeBuild(t, testCase.failures...)
				toolBox := tools.NewToolBox()
				// when
				_, err := Start(t.Context(), toolBox, newConfig(true, true, true))
				// then
				require.ErrorIs(t, err, failure)
				assert.Contains(t, err.Error(), testCase.name+": ")

				assert.Equal(t, testCase.expectedClosed, recorded.closed())

				_, found := toolBox.Tool("subagent")
				assert.False(t, found)
			})
		}
	})

	t.Run("shows each subagent as it starts", func(t *testing.T) {
		// given
		fakeBuild(t)
		line := &fakeProgress{}
		cfg := newConfig(true, true, true)
		cfg.Progress = line
		expected := []string{
			"Starting subagent explorer…",
			"Starting subagent reviewer…",
			"Starting subagent researcher…",
		}
		// when
		team, err := Start(t.Context(), tools.NewToolBox(), cfg)
		// then
		require.NoError(t, err)
		t.Cleanup(team.Close)
		assert.Equal(t, expected, line.texts)
	})

	t.Run("shows nothing when no subagent is enabled", func(t *testing.T) {
		// given
		line := &fakeProgress{}
		cfg := newConfig(false, false, false)
		cfg.Progress = line
		// when
		team, err := Start(t.Context(), tools.NewToolBox(), cfg)
		// then
		require.NoError(t, err)
		t.Cleanup(team.Close)
		assert.Empty(t, line.texts)
	})
}

func newMainAgent(t *testing.T) *agent.Agent {
	t.Helper()

	mainAgent, err := agent.New(t.Context(), agent.Config{Model: "test"}, newModel(t, func() {}))
	require.NoError(t, err)

	return mainAgent
}

func TestTeam_ChatOption(t *testing.T) {
	t.Run("shows the explorer's progress in the chat while it runs", func(t *testing.T) {
		// given
		recorded := fakeBuild(t)
		toolBox := tools.NewToolBox()

		team, err := Start(t.Context(), toolBox, newConfig(true, false, false))
		require.NoError(t, err)
		t.Cleanup(team.Close)

		chatCore := chat.New("JOE", newMainAgent(t), team.ChatOption())

		var result []string

		recorded.onChat = func() { result = append(result, chatCore.Progress().Subagent) }
		// when
		runSubagent(t, toolBox, explorerName)
		// then
		require.Len(t, result, 1)
		assert.NotEmpty(t, result[0])
		assert.Empty(t, chatCore.Progress().Subagent)
	})

	t.Run("leaves the chat without a subagent line when no subagent is enabled", func(t *testing.T) {
		// given
		fakeBuild(t)

		team, err := Start(t.Context(), tools.NewToolBox(), newConfig(false, false, false))
		require.NoError(t, err)
		// when
		chatCore := chat.New("JOE", newMainAgent(t), team.ChatOption())
		// then
		assert.Empty(t, chatCore.Progress().Subagent)
	})
}

type debuggedRun struct {
	agentName   string
	hasMessages bool
	err         error
}

func TestTeam_SetDebugger(t *testing.T) {
	t.Run("gives the debugger each run of an enabled subagent", func(t *testing.T) {
		// given
		fakeBuild(t)
		toolBox := tools.NewToolBox()

		team, err := Start(t.Context(), toolBox, newConfig(true, false, false))
		require.NoError(t, err)
		t.Cleanup(team.Close)

		var result []debuggedRun

		team.SetDebugger(func(agentName string, messages []llm.Message, err error) {
			result = append(result, debuggedRun{agentName: agentName, hasMessages: len(messages) > 0, err: err})
		})
		expected := []debuggedRun{{agentName: explorerName, hasMessages: true}}
		// when
		runSubagent(t, toolBox, explorerName)
		// then
		assert.Equal(t, expected, result)
	})

	t.Run("does nothing when no subagent is enabled", func(t *testing.T) {
		// given
		team, err := Start(t.Context(), tools.NewToolBox(), newConfig(false, false, false))
		require.NoError(t, err)
		// when
		setDebugger := func() { team.SetDebugger(func(string, []llm.Message, error) {}) }
		// then
		assert.NotPanics(t, setDebugger)
	})
}

func TestTeam_Close(t *testing.T) {
	t.Run("removes the subagent tool and closes the explorer's tools", func(t *testing.T) {
		// given
		recorded := fakeBuild(t)
		toolBox := tools.NewToolBox()

		team, err := Start(t.Context(), toolBox, newConfig(true, false, false))
		require.NoError(t, err)
		// when
		team.Close()
		// then
		_, found := toolBox.Tool("subagent")
		assert.False(t, found)
		assert.Equal(t, []bool{true}, recorded.closed())
	})

	t.Run("does nothing when called again", func(t *testing.T) {
		// given
		recorded := fakeBuild(t)

		team, err := Start(t.Context(), tools.NewToolBox(), newConfig(true, false, false))
		require.NoError(t, err)

		team.Close()
		// when
		closeAgain := team.Close
		// then
		assert.NotPanics(t, closeAgain)
		assert.Equal(t, []bool{true}, recorded.closed())
	})
}
