package session

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jjmrocha/ai-toolkit/agent"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/go-algo/fn"
	"github.com/jjmrocha/go-algo/token"
	"github.com/jjmrocha/joe/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	findSymbol = "find_symbol"
	toolCallID = "toolu_01"
	testModel  = "qwen3"
)

var _ Source = (*agent.Agent)(nil)

var exportedAt = time.Date(2026, time.October, 7, 14, 30, 15, 500_000_000, time.FixedZone("WEST", 3600))

type fakeSource struct {
	id       string
	messages []llm.Message
	info     llm.ModelInfo
	effort   llm.Effort
}

func (f fakeSource) ModelInfo() *llm.ModelInfo {
	return &f.info
}

func (f fakeSource) Effort() llm.Effort {
	return f.effort
}

func (f fakeSource) SessionID() string {
	return f.id
}

func (f fakeSource) Messages() []llm.Message {
	return f.messages
}

type fakeContext struct {
	infos []string
}

func (f *fakeContext) Info(text string) {
	f.infos = append(f.infos, text)
}

func (f *fakeContext) Clear() error {
	return nil
}

func (f *fakeContext) Compact() error {
	return nil
}

func (f *fakeContext) Context() context.Context {
	return context.Background()
}

func testDirs(t *testing.T) config.Dirs {
	t.Helper()

	return config.DirsAt(t.TempDir())
}

func testStore(dirs config.Dirs) *Store {
	return NewStore(dirs, "/work/repo", func() time.Time { return exportedAt })
}

func conversation() []llm.Message {
	return []llm.Message{
		llm.SystemMessage{Content: "<role>\nYou are joe\n</role>\n"},
		llm.UserMessage{Content: "find Run"},
		llm.AssistantMessage{
			ToolCalls: []llm.ToolCall{
				{ID: toolCallID, Name: findSymbol, Arguments: map[string]any{"name_path": "Run", "depth": 1.0}},
			},
			Stats:      llm.Stats{PromptTokens: 100, OutputTokens: 20, TotalTokens: 120, CacheWriteTokens: 5, CacheReadTokens: 50},
			StopReason: "tool_use",
		},
		llm.ToolMessage{ToolCallID: toolCallID, ToolName: findSymbol, Content: `[{"name_path":"Run"}]`},
		llm.AssistantMessage{Content: "Found it.", StopReason: "end_turn", Model: testModel, Effort: llm.EffortMedium},
	}
}

func exportedConversation() []message {
	return []message{
		{Role: "system", Content: "<role>\nYou are joe\n</role>\n"},
		{Role: "user", Content: "find Run"},
		{
			Role: "assistant",
			ToolCalls: []toolCall{
				{ID: toolCallID, Name: findSymbol, Arguments: map[string]any{"name_path": "Run", "depth": 1.0}},
			},
			Stats:      &stats{PromptTokens: 100, OutputTokens: 20, TotalTokens: 120, CacheWriteTokens: 5, CacheReadTokens: 50},
			StopReason: "tool_use",
		},
		{Role: "tool", ToolCallID: toolCallID, ToolName: findSymbol, Content: `[{"name_path":"Run"}]`},
		{Role: "assistant", Content: "Found it.", StopReason: "end_turn", Model: testModel, Effort: "medium"},
	}
}

func session(msgs []llm.Message) fakeSource {
	return fakeSource{id: token.New(), messages: msgs}
}

func runExport(t *testing.T, dirs config.Dirs, src Source) *fakeContext {
	t.Helper()

	ctx := &fakeContext{}
	err := testStore(dirs).ExportCommand(src).Run(ctx, "")

	require.NoError(t, err)
	require.Len(t, ctx.infos, 1)

	return ctx
}

func fileNames(t *testing.T, dir string) []string {
	t.Helper()

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)

	return fn.Map(entries, os.DirEntry.Name)
}

func readSession(t *testing.T, dir, id string) (file, string) {
	t.Helper()

	raw, err := os.ReadFile(filepath.Join(dir, id+".json"))
	require.NoError(t, err)

	var result file
	require.NoError(t, json.Unmarshal(raw, &result))

	return result, string(raw)
}

func TestStore_ExportCommand(t *testing.T) {
	t.Run("is named export", func(t *testing.T) {
		// given
		cmd := testStore(config.Dirs{}).ExportCommand(fakeSource{})
		// when
		result := []string{cmd.Name(), cmd.Help()}
		// then
		assert.Equal(t, []string{"export", "Export session"}, result)
	})

	t.Run("reports the session id", func(t *testing.T) {
		// given
		dirs := testDirs(t)
		dir := dirs.Sessions
		src := session(conversation())
		// when
		ctx := runExport(t, dirs, src)
		// then
		expected := []string{"Session " + src.id + " exported"}
		assert.Equal(t, expected, ctx.infos)
		assert.FileExists(t, filepath.Join(dir, src.id+".json"))
	})

	t.Run("writes the header and every message", func(t *testing.T) {
		// given
		dirs := testDirs(t)
		dir := dirs.Sessions
		src := session(conversation())
		src.info = llm.ModelInfo{Provider: llm.ProviderOllama, Name: testModel}
		src.effort = llm.EffortMedium
		cmd := NewStore(dirs, debugRepo, func() time.Time { return exportedAt }).ExportCommand(src)
		// when
		err := cmd.Run(&fakeContext{}, "")
		// then
		require.NoError(t, err)
		result, _ := readSession(t, dir, src.id)
		expected := file{
			Session:  src.id,
			Exported: time.Date(2026, time.October, 7, 13, 30, 15, 0, time.UTC),
			Repo:     "/work/repo",
			Provider: "ollama",
			Model:    testModel,
			Effort:   "medium",
			Messages: exportedConversation(),
		}
		assert.Equal(t, expected, result)
	})

	t.Run("keeps content byte for byte", func(t *testing.T) {
		cases := map[string]string{
			"xml on many lines":      "<role>\nYou are joe\n</role>\n<locations>\n  <repo>/work</repo>\n</locations>",
			"control characters":     "\x1b[31mFAIL\x1b[0m internal/config\n",
			"trailing whitespace":    "line with space \nnext\t\n",
			"json":                   `{"a":[1,2],"b":"c\"d"}`,
			"backslashes":            `path C:\tmp\new`,
			"yaml lookalike":         "key: value\n- item\n---\n",
			"leading tab lines":      "\tfoo\n\tbar\n",
			"leading tab then plain": "\tfoo\nbar",
			"lone tab":               "\t",
		}

		for name, content := range cases {
			t.Run(name, func(t *testing.T) {
				// given
				dirs := testDirs(t)
				dir := dirs.Sessions
				src := session([]llm.Message{llm.ToolMessage{Content: content}})
				// when
				runExport(t, dirs, src)
				// then
				result, _ := readSession(t, dir, src.id)
				require.Len(t, result.Messages, 1)
				assert.Equal(t, content, result.Messages[0].Content)
			})
		}
	})

	t.Run("writes markup without escaping it", func(t *testing.T) {
		// given
		dirs := testDirs(t)
		dir := dirs.Sessions
		src := session(conversation())
		// when
		runExport(t, dirs, src)
		// then
		_, result := readSession(t, dir, src.id)
		assert.Contains(t, result, `"content": "<role>\nYou are joe\n</role>\n"`)
	})

	t.Run("omits the model when it is unknown", func(t *testing.T) {
		// given
		dirs := testDirs(t)
		dir := dirs.Sessions
		src := session([]llm.Message{llm.UserMessage{Content: "hi"}, llm.AssistantMessage{Content: "hello"}})
		// when
		runExport(t, dirs, src)
		// then
		_, result := readSession(t, dir, src.id)
		assert.NotContains(t, result, `"provider":`)
		assert.NotContains(t, result, `"model":`)
		assert.NotContains(t, result, `"effort":`)
	})

	t.Run("restricts the file and the folder to the owner", func(t *testing.T) {
		// given
		dirs := testDirs(t)
		dir := dirs.Sessions
		src := session(conversation())
		// when
		runExport(t, dirs, src)
		// then
		fileInfo, fileErr := os.Stat(filepath.Join(dir, src.id+".json"))
		dirInfo, dirErr := os.Stat(dir)
		require.NoError(t, fileErr)
		require.NoError(t, dirErr)
		assert.Equal(t, os.FileMode(0o600), fileInfo.Mode().Perm())
		assert.Equal(t, os.FileMode(0o700), dirInfo.Mode().Perm())
	})

	t.Run("overwrites the export of the same session", func(t *testing.T) {
		// given
		dirs := testDirs(t)
		dir := dirs.Sessions
		src := session(conversation()[:2])
		runExport(t, dirs, src)
		src.messages = conversation()
		// when
		runExport(t, dirs, src)
		// then
		result, _ := readSession(t, dir, src.id)
		assert.Equal(t, []string{src.id + ".json"}, fileNames(t, dir))
		assert.Len(t, result.Messages, len(conversation()))
	})

	t.Run("writes a separate file per session", func(t *testing.T) {
		// given
		dirs := testDirs(t)
		dir := dirs.Sessions
		first := session(conversation())
		second := session(conversation())
		runExport(t, dirs, first)
		// when
		runExport(t, dirs, second)
		// then
		assert.ElementsMatch(t, []string{first.id + ".json", second.id + ".json"}, fileNames(t, dir))
	})

	t.Run("leaves no temp file behind", func(t *testing.T) {
		// given
		dirs := testDirs(t)
		dir := dirs.Sessions
		src := session(conversation())
		// when
		runExport(t, dirs, src)
		// then
		assert.Equal(t, []string{src.id + ".json"}, fileNames(t, dir))
	})

	t.Run("keeps the previous export when a re-export fails", func(t *testing.T) {
		// given
		dirs := testDirs(t)
		dir := dirs.Sessions
		src := session(conversation()[:2])
		runExport(t, dirs, src)
		expected, err := os.ReadFile(filepath.Join(dir, src.id+".json"))
		require.NoError(t, err)
		src.messages = append(conversation(), llm.AssistantMessage{
			ToolCalls: []llm.ToolCall{{ID: toolCallID, Name: findSymbol, Arguments: map[string]any{"unencodable": make(chan int)}}},
		})
		ctx := &fakeContext{}
		// when
		runErr := testStore(dirs).ExportCommand(src).Run(ctx, "")
		// then
		result, err := os.ReadFile(filepath.Join(dir, src.id+".json"))
		require.NoError(t, err)
		require.Error(t, runErr)
		assert.True(t, strings.HasPrefix(runErr.Error(), "export: "), runErr.Error())
		assert.Empty(t, ctx.infos)
		assert.Equal(t, expected, result)
		assert.Equal(t, []string{src.id + ".json"}, fileNames(t, dir))
	})

	t.Run("reports when there is no session", func(t *testing.T) {
		// given
		dirs := testDirs(t)
		dir := dirs.Sessions
		ctx := &fakeContext{}
		// when
		err := testStore(dirs).ExportCommand(fakeSource{}).Run(ctx, "")
		// then
		require.NoError(t, err)
		assert.Equal(t, []string{"No session to export."}, ctx.infos)
		assert.NoDirExists(t, dir)
	})

	t.Run("reports a failure to write", func(t *testing.T) {
		// given
		dirs := testDirs(t)
		dir := dirs.Sessions
		require.NoError(t, os.MkdirAll(filepath.Dir(dir), 0o700))
		require.NoError(t, os.WriteFile(dir, nil, 0o600))
		ctx := &fakeContext{}
		// when
		result := testStore(dirs).ExportCommand(session(conversation())).Run(ctx, "")
		// then
		require.Error(t, result)
		assert.True(t, strings.HasPrefix(result.Error(), "export: "), result.Error())
		assert.Empty(t, ctx.infos)
	})
}
