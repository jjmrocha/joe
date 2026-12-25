package subagents

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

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
	"github.com/jjmrocha/joe/internal/skillset"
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
	subagentCount     = "sub-agents: "
	overlapTimeout    = 5 * time.Second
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

type openings struct {
	mu       sync.Mutex
	failures map[string]error
	onOpen   func()
	envs     []agents.Env
	specs    []agents.Spec
	toolkits []*agents.Toolkit
}

func (o *openings) open(ctx context.Context, classifier *decision.Decision, env agents.Env, spec agents.Spec) (*agents.Toolkit, error) {
	o.onOpen()

	o.mu.Lock()
	defer o.mu.Unlock()

	o.envs = append(o.envs, env)
	o.specs = append(o.specs, spec)

	if err := o.failures[ownerOf(spec)]; err != nil {
		return nil, err
	}

	toolkit, err := agents.OpenToolkit(ctx, agents.Env{Classifier: classifier}, agents.Spec{Tools: []agents.ToolSet{agents.Date}})
	if err != nil {
		return nil, err
	}

	o.toolkits = append(o.toolkits, toolkit)

	return toolkit, nil
}

func (o *openings) closed() []bool {
	return fn.Map(o.toolkits, func(toolkit *agents.Toolkit) bool {
		_, found := toolkit.ToolBox.Tool(dateTool)
		return !found
	})
}

func ownerOf(spec agents.Spec) string {
	switch {
	case slices.Contains(spec.Tools, agents.Web):
		return researcherName
	case slices.Contains(spec.Skills, skillset.AnalyzeCode):
		return reviewerName
	default:
		return explorerName
	}
}

func fakeOpenToolkit(t *testing.T) *openings {
	t.Helper()

	recorded := &openings{onOpen: func() {}}
	classifier := newClassifier(t)

	previous := openToolkit
	t.Cleanup(func() { openToolkit = previous })

	openToolkit = func(ctx context.Context, env agents.Env, spec agents.Spec) (*agents.Toolkit, error) {
		return recorded.open(ctx, classifier, env, spec)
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
		Env: agents.Env{Agent: agent.Config{Model: testStandardModel}, RepoPath: testRepoPath, KBPath: testKBPath},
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
		recorded := fakeOpenToolkit(t)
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
				fakeOpenToolkit(t)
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
		recorded := fakeOpenToolkit(t)
		cfg := newConfig(true, true, true)
		cfg.Env = agents.Env{
			Dirs:       config.DirsAt("/home/me/.config/joe"),
			LLM:        newModel(t, func() {}),
			Agent:      agent.Config{Model: testStandardModel, Effort: testDefaultEffort, Interceptor: chooseModel},
			Classifier: newClassifier(t),
			RepoPath:   testRepoPath,
			KBPath:     testKBPath,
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
		assert.ElementsMatch(t, expectedSpecs, recorded.specs)

		expectedEnv := cfg.Env
		expectedEnv.Agent.Interceptor = nil

		for _, result := range recorded.envs {
			assert.Equal(t, testChosenModel, result.Agent.Interceptor(t.Context(), nil, "task").Model)

			result.Agent.Interceptor = nil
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
				recorded := fakeOpenToolkit(t)
				toolBox := tools.NewToolBox()
				cfg := testCase.config
				cfg.Env.LLM = newModel(t, func() {})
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

				expected := testCase.member.Prompt(recorded.toolkits[0].ToolInstructions())
				assert.Equal(t, llm.SystemMessage{Content: expected}, result[0])
			})
		}
	})

	t.Run("names each subagent that cannot be built and closes the others", func(t *testing.T) {
		failure := errors.New("no uvx")

		testCases := []struct {
			name           string
			failing        []string
			expectedClosed []bool
		}{
			{name: "explorer", failing: []string{explorerName}, expectedClosed: []bool{true, true}},
			{name: "reviewer", failing: []string{reviewerName}, expectedClosed: []bool{true, true}},
			{name: "researcher", failing: []string{researcherName}, expectedClosed: []bool{true, true}},
			{name: "explorer and researcher", failing: []string{explorerName, researcherName}, expectedClosed: []bool{true}},
		}

		for _, testCase := range testCases {
			t.Run(testCase.name, func(t *testing.T) {
				// given
				recorded := fakeOpenToolkit(t)
				recorded.failures = map[string]error{}
				for _, name := range testCase.failing {
					recorded.failures[name] = failure
				}

				toolBox := tools.NewToolBox()
				// when
				_, err := Start(t.Context(), toolBox, newConfig(true, true, true))
				// then
				require.ErrorIs(t, err, failure)
				for _, name := range testCase.failing {
					assert.Contains(t, err.Error(), name+": no uvx")
				}

				assert.Equal(t, testCase.expectedClosed, recorded.closed())

				_, found := toolBox.Tool("subagent")
				assert.False(t, found)
			})
		}
	})

	t.Run("opens the subagents' tools at the same time", func(t *testing.T) {
		// given
		recorded := fakeOpenToolkit(t)

		var (
			opening atomic.Int32
			overlap = make(chan struct{})
		)

		recorded.onOpen = func() {
			if opening.Add(1) == 3 {
				close(overlap)
			}

			select {
			case <-overlap:
			case <-time.After(overlapTimeout):
				t.Error("the other subagents did not start")
			}
		}
		// when
		team, err := Start(t.Context(), tools.NewToolBox(), newConfig(true, true, true))
		// then
		require.NoError(t, err)
		t.Cleanup(team.Close)
		assert.Len(t, recorded.toolkits, 3)
	})

	t.Run("shows that the subagents start", func(t *testing.T) {
		// given
		fakeOpenToolkit(t)
		line := &fakeProgress{}
		cfg := newConfig(true, true, true)
		cfg.Progress = line
		expected := []string{"Starting the subagents…"}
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

	t.Run("runs each task on the model the interceptor picks", func(t *testing.T) {
		// given
		fakeOpenToolkit(t)
		toolBox := tools.NewToolBox()
		cfg := newConfig(true, false, false)
		cfg.Env.LLM = newModel(t, func() {})
		cfg.Env.Agent.Interceptor = chooseModel

		team, err := Start(t.Context(), toolBox, cfg)
		require.NoError(t, err)
		t.Cleanup(team.Close)

		var messages []llm.Message

		team.SetDebugger(func(_ string, run []llm.Message, _ error) { messages = run })
		// when
		runSubagent(t, toolBox, explorerName)
		// then
		require.NotEmpty(t, messages)
		result, isReply := messages[len(messages)-1].(llm.AssistantMessage)
		require.True(t, isReply)
		assert.Equal(t, testChosenModel, result.Model)
	})

	t.Run("runs one subagent twice at the same time", func(t *testing.T) {
		// given
		fakeOpenToolkit(t)
		toolBox := tools.NewToolBox()

		var (
			running atomic.Int32
			overlap = make(chan struct{})
		)

		cfg := newConfig(true, false, false)
		cfg.Env.LLM = newModel(t, func() {
			if running.Add(1) == 2 {
				close(overlap)
			}

			select {
			case <-overlap:
			case <-time.After(overlapTimeout):
				t.Error("the other run did not start")
			}
		})

		team, err := Start(t.Context(), toolBox, cfg)
		require.NoError(t, err)
		t.Cleanup(team.Close)

		call := llm.ToolCall{Name: "subagent", Arguments: map[string]any{"agent": explorerName, "prompt": "find Run"}}
		results := make([]*llm.ToolMessage, 2)
		errs := make([]error, 2)
		// when
		var runs sync.WaitGroup
		for i := range results {
			runs.Go(func() { results[i], errs[i] = toolBox.Execute(t.Context(), call) })
		}

		runs.Wait()
		// then
		for i, result := range results {
			require.NoError(t, errs[i])
			assert.Contains(t, result.Content, "the answer")
		}
	})
}

func newMainAgent(t *testing.T) *agent.Agent {
	t.Helper()

	mainAgent, err := agent.New(t.Context(), agent.Config{Model: "test"}, newModel(t, func() {}))
	require.NoError(t, err)

	return mainAgent
}

func TestTeam_ChatOption(t *testing.T) {
	t.Run("counts the explorer in the chat's status line while it runs", func(t *testing.T) {
		// given
		fakeOpenToolkit(t)
		toolBox := tools.NewToolBox()

		var (
			chatCore *chat.Chat
			result   []string
		)

		cfg := newConfig(true, false, false)
		cfg.Env.LLM = newModel(t, func() { result = append(result, chatCore.StatusText()) })

		team, err := Start(t.Context(), toolBox, cfg)
		require.NoError(t, err)
		t.Cleanup(team.Close)

		chatCore = chat.New("JOE", newMainAgent(t), team.ChatOption())
		// when
		runSubagent(t, toolBox, explorerName)
		// then
		require.Len(t, result, 1)
		assert.Contains(t, result[0], subagentCount+"1")
		assert.Contains(t, chatCore.StatusText(), subagentCount+"0")
	})

	t.Run("leaves the status line without subagents when no subagent is enabled", func(t *testing.T) {
		// given
		fakeOpenToolkit(t)

		team, err := Start(t.Context(), tools.NewToolBox(), newConfig(false, false, false))
		require.NoError(t, err)
		// when
		chatCore := chat.New("JOE", newMainAgent(t), team.ChatOption())
		// then
		assert.NotContains(t, chatCore.StatusText(), subagentCount)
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
		fakeOpenToolkit(t)
		toolBox := tools.NewToolBox()

		cfg := newConfig(true, false, false)
		cfg.Env.LLM = newModel(t, func() {})

		team, err := Start(t.Context(), toolBox, cfg)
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
		recorded := fakeOpenToolkit(t)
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
		recorded := fakeOpenToolkit(t)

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
