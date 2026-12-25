package agents

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/jjmrocha/ai-toolkit/agent"
	"github.com/jjmrocha/ai-toolkit/decision"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/ai-toolkit/mcp"
	"github.com/jjmrocha/ai-toolkit/packs"
	"github.com/jjmrocha/ai-toolkit/tools"
	"github.com/jjmrocha/go-algo/fn"
	"github.com/jjmrocha/joe/internal/config"
	"github.com/jjmrocha/joe/internal/guard"
	"github.com/jjmrocha/joe/internal/skillset"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testRepoPath   = "/src/joe"
	testModel      = "test"
	testSerenaTool = "find_symbol"
	serenaManual   = "Use the symbolic tools."
	answerReply    = `{"message":{"content":"the answer"},"done":true,"prompt_eval_count":20,"eval_count":10}`
	modelInfo      = `{"model_info":{"general.architecture":"test","test.context_length":8192}}`
	toolCallReply  = `{"message":{"content":"","tool_calls":[{"function":{"name":"` + testSerenaTool + `","arguments":{}}}]},"done":true,"prompt_eval_count":20,"eval_count":10}`
	safeVerdict    = `{"answers":{"violates":{"type":"noul","noul":0.01},"tool-safe":{"type":"noul","noul":0.01}},"usage":{}}`
	unsafeVerdict  = `{"answers":{"violates":{"type":"noul","noul":0.99},"tool-safe":{"type":"noul","noul":0.99}},"usage":{}}`
	serenaPack     = "serena"
	webPack        = "web"
	libraryPack    = "library"
)

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model    string        `json:"model"`
	Messages []chatMessage `json:"messages"`
}

func (r chatRequest) toolResult() string {
	for _, message := range slices.Backward(r.Messages) {
		if message.Role == "tool" {
			return message.Content
		}
	}

	return ""
}

type modelServer struct {
	mu       sync.Mutex
	requests []chatRequest
	looked   []string
	url      string
}

func (s *modelServer) lastRequest(t *testing.T) chatRequest {
	t.Helper()

	s.mu.Lock()
	defer s.mu.Unlock()

	require.NotEmpty(t, s.requests)

	return s.requests[len(s.requests)-1]
}

func newModelServer(t *testing.T, replies ...string) *modelServer {
	t.Helper()

	recorder := &modelServer{}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var request chatRequest

		_ = json.NewDecoder(r.Body).Decode(&request)

		recorder.mu.Lock()
		defer recorder.mu.Unlock()

		if r.URL.Path != "/api/chat" {
			recorder.looked = append(recorder.looked, request.Model)
			_, _ = io.WriteString(w, modelInfo)
			return
		}

		turn := len(recorder.requests)
		recorder.requests = append(recorder.requests, request)

		reply := answerReply
		if turn < len(replies) {
			reply = replies[turn]
		}

		_, _ = io.WriteString(w, reply)
	}))
	t.Cleanup(server.Close)

	recorder.url = server.URL

	return recorder
}

func newLLM(t *testing.T, url string) *llm.LLM {
	t.Helper()

	client, err := llm.New(llm.Config{Provider: llm.ProviderOllama, BaseURL: url})
	require.NoError(t, err)

	return client
}

func fakeClassifier(t *testing.T, verdict string) *decision.Decision {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, verdict)
	}))
	t.Cleanup(server.Close)

	classifier, err := decision.New(decision.Config{Provider: decision.ProviderOllama, Model: "guard", BaseURL: server.URL})
	require.NoError(t, err)

	return classifier
}

func newEnv(t *testing.T, server *modelServer) Env {
	t.Helper()

	return Env{
		Dirs:       config.DirsAt(t.TempDir()),
		LLM:        newLLM(t, server.url),
		Agent:      agent.Config{Model: testModel, Effort: llm.EffortLow},
		Classifier: fakeClassifier(t, safeVerdict),
		RepoPath:   testRepoPath,
	}
}

type fakePack struct {
	name   string
	closed *[]string
	runs   atomic.Int32
}

func (p *fakePack) Close() error {
	*p.closed = append(*p.closed, p.name)
	return nil
}

func (p *fakePack) Instructions() *mcp.Instruction {
	return &mcp.Instruction{Name: p.name, Text: "Use the " + p.name + " tools."}
}

type opened struct {
	closed  []string
	coding  []packs.CodingConfig
	web     []packs.WebConfig
	library []packs.LibraryConfig
	serena  *fakePack
}

type failures struct {
	coding  error
	web     error
	library error
}

func fakeToolSets(t *testing.T, fail failures) *opened {
	t.Helper()

	result := &opened{}
	result.serena = &fakePack{name: serenaPack, closed: &result.closed}

	previousCoding, previousWeb, previousLibrary := codingTools, webTools, libraryTools
	t.Cleanup(func() { codingTools, webTools, libraryTools = previousCoding, previousWeb, previousLibrary })

	codingTools = func(_ context.Context, m *tools.ToolBox, cfg packs.CodingConfig) (packs.ToolPack, error) {
		result.coding = append(result.coding, cfg)
		if fail.coding != nil {
			return nil, fail.coding
		}

		findSymbol := llm.Tool{Name: testSerenaTool, Description: "Finds a symbol"}
		handler := func(context.Context, map[string]any) (string, error) {
			result.serena.runs.Add(1)
			return "", nil
		}

		if err := m.Add(findSymbol, handler); err != nil {
			return nil, err
		}

		return result.serena, nil
	}

	webTools = func(_ context.Context, _ *tools.ToolBox, cfg packs.WebConfig) (packs.ToolPack, error) {
		result.web = append(result.web, cfg)
		if fail.web != nil {
			return nil, fail.web
		}

		return &fakePack{name: webPack, closed: &result.closed}, nil
	}

	libraryTools = func(_ context.Context, _ *tools.ToolBox, cfg packs.LibraryConfig) (packs.ToolPack, error) {
		result.library = append(result.library, cfg)
		if fail.library != nil {
			return nil, fail.library
		}

		return &fakePack{name: libraryPack, closed: &result.closed}, nil
	}

	return result
}

func installSkill(t *testing.T, dirs config.Dirs, name string) {
	t.Helper()

	folder := filepath.Join(dirs.CodingSkills, name)
	content := "---\nname: " + name + "\ndescription: " + name + " skill\n---\nBody.\n"
	require.NoError(t, os.MkdirAll(folder, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(folder, "SKILL.md"), []byte(content), 0o600))
}

func instructionNames(built *Toolkit) []string {
	return fn.Map(built.ToolInstructions(), func(instruction mcp.Instruction) string { return instruction.Name })
}

func ask(t *testing.T, built *Runtime, message string) {
	t.Helper()

	built.Agent.StartSession(agent.SessionConfig{Prompt: "You help.", ToolBox: built.ToolBox, Skills: built.Skills})
	t.Cleanup(built.Agent.Close)

	_, err := built.Agent.Process(t.Context(), message)
	require.NoError(t, err)
}

func TestOpenToolkit(t *testing.T) {
	t.Run("opens the spec's tool sets in its order", func(t *testing.T) {
		// given
		fakeToolSets(t, failures{})
		env := newEnv(t, newModelServer(t))
		spec := Spec{Tools: []ToolSet{CodingReadOnly, Date, Shell, Web, Library}, Guard: guard.Paths{Repo: testRepoPath}}
		expected := []string{serenaPack, "date", "shell", webPack, libraryPack}
		// when
		result, err := OpenToolkit(t.Context(), env, spec)
		// then
		require.NoError(t, err)
		t.Cleanup(result.Close)
		assert.Equal(t, expected, instructionNames(result))
	})

	t.Run("starts the coding tools on the repository, without a prefix, read-only only when asked", func(t *testing.T) {
		testCases := []struct {
			name     string
			set      ToolSet
			expected packs.CodingConfig
		}{
			{name: "read-write", set: Coding, expected: packs.CodingConfig{Project: testRepoPath, NoToolPrefix: true}},
			{name: "read-only", set: CodingReadOnly, expected: packs.CodingConfig{Project: testRepoPath, ReadOnly: true, NoToolPrefix: true}},
		}

		for _, testCase := range testCases {
			t.Run(testCase.name, func(t *testing.T) {
				// given
				result := fakeToolSets(t, failures{})
				env := newEnv(t, newModelServer(t))
				// when
				built, err := OpenToolkit(t.Context(), env, Spec{Tools: []ToolSet{testCase.set}})
				// then
				require.NoError(t, err)
				t.Cleanup(built.Close)
				assert.Equal(t, []packs.CodingConfig{testCase.expected}, result.coding)
			})
		}
	})

	t.Run("runs shell commands in the repository", func(t *testing.T) {
		// given
		env := newEnv(t, newModelServer(t))
		env.RepoPath = t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(env.RepoPath, "go.mod"), []byte("module example"), 0o600))

		built, err := OpenToolkit(t.Context(), env, Spec{Tools: []ToolSet{Shell}})
		require.NoError(t, err)
		t.Cleanup(built.Close)

		call := llm.ToolCall{ID: "call-1", Name: "shell_run", Arguments: map[string]any{"command": "cat go.mod"}}
		// when
		result, err := built.ToolBox.Execute(t.Context(), call)
		// then
		require.NoError(t, err)
		assert.Contains(t, result.Content, "module example")
	})

	t.Run("starts the web and library tools without a prefix", func(t *testing.T) {
		// given
		result := fakeToolSets(t, failures{})
		env := newEnv(t, newModelServer(t))
		// when
		built, err := OpenToolkit(t.Context(), env, Spec{Tools: []ToolSet{Web, Library}})
		// then
		require.NoError(t, err)
		t.Cleanup(built.Close)
		assert.Equal(t, []packs.WebConfig{{NoToolPrefix: true}}, result.web)
		assert.Equal(t, []packs.LibraryConfig{{NoToolPrefix: true}}, result.library)
	})

	t.Run("offers the knowledge-base tools under their prefix, without the write tools when read-only", func(t *testing.T) {
		readTools := []string{"kbase_read", "kbase_list", "kbase_search"}
		writeTools := []string{"kbase_write", "kbase_edit", "kbase_delete"}

		testCases := []struct {
			name    string
			set     ToolSet
			offered []string
			missing []string
		}{
			{name: "read-write", set: KnowledgeBase, offered: slices.Concat(readTools, writeTools)},
			{name: "read-only", set: KnowledgeBaseReadOnly, offered: readTools, missing: writeTools},
		}

		for _, testCase := range testCases {
			t.Run(testCase.name, func(t *testing.T) {
				// given
				env := newEnv(t, newModelServer(t))
				env.KBPath = t.TempDir()
				// when
				result, err := OpenToolkit(t.Context(), env, Spec{Tools: []ToolSet{testCase.set}})
				// then
				require.NoError(t, err)
				t.Cleanup(result.Close)

				for _, name := range testCase.offered {
					_, found := result.ToolBox.Tool(name)
					assert.True(t, found, name)
				}

				for _, name := range testCase.missing {
					_, found := result.ToolBox.Tool(name)
					assert.False(t, found, name)
				}
			})
		}
	})

	t.Run("loads the spec's skills from joe's coding skills", func(t *testing.T) {
		// given
		env := newEnv(t, newModelServer(t))
		installSkill(t, env.Dirs, skillset.KnowledgeBase)
		// when
		result, err := OpenToolkit(t.Context(), env, Spec{Skills: []string{skillset.KnowledgeBase}})
		// then
		require.NoError(t, err)
		assert.Equal(t, []string{skillset.KnowledgeBase}, result.Skills.Skills())
	})

	t.Run("has no skills when the spec names none", func(t *testing.T) {
		// given
		env := newEnv(t, newModelServer(t))
		// when
		result, err := OpenToolkit(t.Context(), env, Spec{})
		// then
		require.NoError(t, err)
		assert.Nil(t, result.Skills)
	})

	t.Run("starts no tools when a skill is missing", func(t *testing.T) {
		// given
		result := fakeToolSets(t, failures{})
		env := newEnv(t, newModelServer(t))
		// when
		_, err := OpenToolkit(t.Context(), env, Spec{Skills: []string{skillset.KnowledgeBase}, Tools: []ToolSet{CodingReadOnly}})
		// then
		require.Error(t, err)
		assert.Contains(t, err.Error(), "skills: ")
		assert.Empty(t, result.coding)
	})

	t.Run("names the tool set that fails to open and closes the ones opened before it", func(t *testing.T) {
		failure := errors.New("no uvx")

		testCases := []struct {
			name           string
			fail           failures
			kbPath         string
			tools          []ToolSet
			expectedPrefix string
			expectedClosed []string
		}{
			{name: "coding", fail: failures{coding: failure}, tools: []ToolSet{Coding}, expectedPrefix: "coding tools: "},
			{name: webPack, fail: failures{web: failure}, tools: []ToolSet{Web, Library}, expectedPrefix: "web tools: "},
			{name: libraryPack, fail: failures{library: failure}, tools: []ToolSet{Web, Library}, expectedPrefix: "library tools: ", expectedClosed: []string{webPack}},
			{name: "knowledge base", kbPath: "/missing/wiki", tools: []ToolSet{CodingReadOnly, KnowledgeBaseReadOnly}, expectedPrefix: "knowledge-base tools: ", expectedClosed: []string{serenaPack}},
		}

		for _, testCase := range testCases {
			t.Run(testCase.name, func(t *testing.T) {
				// given
				result := fakeToolSets(t, testCase.fail)
				env := newEnv(t, newModelServer(t))
				env.KBPath = testCase.kbPath
				// when
				_, err := OpenToolkit(t.Context(), env, Spec{Tools: testCase.tools})
				// then
				require.Error(t, err)
				assert.Contains(t, err.Error(), testCase.expectedPrefix)
				assert.Equal(t, testCase.expectedClosed, result.closed)
			})
		}
	})
}

func TestBuild(t *testing.T) {
	t.Run("looks up the model through the given client", func(t *testing.T) {
		// given
		server := newModelServer(t)
		env := newEnv(t, server)
		// when
		_, err := Build(t.Context(), env, Spec{})
		// then
		require.NoError(t, err)
		assert.Equal(t, []string{testModel}, server.looked)
	})

	t.Run("names the agent step and closes the tools when the model is unknown", func(t *testing.T) {
		// given
		result := fakeToolSets(t, failures{})
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		t.Cleanup(server.Close)

		env := newEnv(t, newModelServer(t))
		env.LLM = newLLM(t, server.URL)
		// when
		_, err := Build(t.Context(), env, Spec{Tools: []ToolSet{CodingReadOnly}})
		// then
		require.ErrorIs(t, err, llm.ErrModelNotFound)
		assert.Contains(t, err.Error(), "agent: ")
		assert.Equal(t, []string{serenaPack}, result.closed)
	})

	t.Run("answers on the model and the effort the interceptor picks", func(t *testing.T) {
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
				env := newEnv(t, newModelServer(t))
				env.Agent.Interceptor = testCase.interceptor

				built, err := Build(t.Context(), env, Spec{})
				require.NoError(t, err)
				// when
				ask(t, built, "find it")
				// then
				messages := built.Agent.Messages()
				result, isReply := messages[len(messages)-1].(llm.AssistantMessage)
				require.True(t, isReply)
				assert.Equal(t, testCase.expectedModel, result.Model)
				assert.Equal(t, testCase.expectedEffort, result.Effort)
			})
		}
	})

	t.Run("refuses a tool call the classifier judges unsafe", func(t *testing.T) {
		// given
		result := fakeToolSets(t, failures{})
		server := newModelServer(t, toolCallReply, answerReply)
		env := newEnv(t, server)
		env.Classifier = fakeClassifier(t, unsafeVerdict)

		built, err := Build(t.Context(), env, Spec{Tools: []ToolSet{CodingReadOnly}, Guard: guard.Paths{Repo: testRepoPath}})
		require.NoError(t, err)
		t.Cleanup(built.Close)
		// when
		ask(t, built, "find Run")
		// then
		assert.Zero(t, result.serena.runs.Load())
		assert.Contains(t, server.lastRequest(t).toolResult(), guard.ErrToolCallRejected.Error())
	})
}

type noInstructionsPack struct{}

func (noInstructionsPack) Close() error { return nil }

func (noInstructionsPack) Instructions() *mcp.Instruction { return nil }

func TestToolkit_ToolInstructions(t *testing.T) {
	t.Run("lists the instructions of the packs that have some, in their order", func(t *testing.T) {
		// given
		var closed []string

		built := &Toolkit{packs: []packs.ToolPack{
			&fakePack{name: serenaPack, closed: &closed},
			noInstructionsPack{},
			&fakePack{name: webPack, closed: &closed},
		}}
		expected := []mcp.Instruction{
			{Name: serenaPack, Text: "Use the serena tools."},
			{Name: webPack, Text: "Use the web tools."},
		}
		// when
		result := built.ToolInstructions()
		// then
		assert.Equal(t, expected, result)
	})
}

func TestRuntime_Close(t *testing.T) {
	t.Run("ends the agent's session, then closes the packs, last opened first", func(t *testing.T) {
		// given
		recorded := fakeToolSets(t, failures{})
		runtime, err := Build(t.Context(), newEnv(t, newModelServer(t)), Spec{Tools: []ToolSet{CodingReadOnly, Web}})
		require.NoError(t, err)
		runtime.Agent.StartSession(agent.SessionConfig{ID: "session-1", ToolBox: runtime.ToolBox})
		// when
		runtime.Close()
		// then
		assert.Empty(t, runtime.Agent.SessionID())
		assert.Equal(t, []string{webPack, serenaPack}, recorded.closed)
	})
}

func TestToolkit_Close(t *testing.T) {
	t.Run("closes the packs, last opened first", func(t *testing.T) {
		// given
		var result []string

		built := &Toolkit{packs: []packs.ToolPack{
			&fakePack{name: serenaPack, closed: &result},
			&fakePack{name: webPack, closed: &result},
		}}
		// when
		built.Close()
		// then
		assert.Equal(t, []string{webPack, serenaPack}, result)
	})
}
