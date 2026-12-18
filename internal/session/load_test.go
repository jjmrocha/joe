package session

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/go-algo/token"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeSession(t *testing.T, dir, id, content string) {
	t.Helper()

	require.NoError(t, os.MkdirAll(dir, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, id+".json"), []byte(content), 0o600))
}

func TestStore_Load(t *testing.T) {
	t.Run("returns the exported conversation", func(t *testing.T) {
		// given
		dirs := testDirs(t)
		src := session(conversation())
		runExport(t, dirs, src)
		// when
		result, err := testStore(dirs).Load(src.id)
		// then
		require.NoError(t, err)
		assert.Equal(t, conversation(), result)
	})

	t.Run("returns content byte for byte", func(t *testing.T) {
		cases := map[string]string{
			"leading tab lines":      "\tfoo\n\tbar\n",
			"leading tab then plain": "\tfoo\nbar",
			"lone tab":               "\t",
		}

		for name, content := range cases {
			t.Run(name, func(t *testing.T) {
				// given
				dirs := testDirs(t)
				src := session([]llm.Message{llm.ToolMessage{Content: content}})
				runExport(t, dirs, src)
				expected := []llm.Message{llm.ToolMessage{Content: content}}
				// when
				result, err := testStore(dirs).Load(src.id)
				// then
				require.NoError(t, err)
				assert.Equal(t, expected, result)
			})
		}
	})

	t.Run("rejects an id that is not a token", func(t *testing.T) {
		cases := map[string]string{
			"empty":          "",
			"parent folder":  "../x",
			"nested path":    "a/b",
			"plain sentence": "not a token",
		}

		for name, id := range cases {
			t.Run(name, func(t *testing.T) {
				// given
				dirs := testDirs(t)
				// when
				_, err := testStore(dirs).Load(id)
				// then
				require.ErrorIs(t, err, ErrInvalidSessionID)
			})
		}
	})

	t.Run("reports a session that was never exported", func(t *testing.T) {
		// given
		dirs := testDirs(t)
		// when
		_, err := testStore(dirs).Load(token.New())
		// then
		require.ErrorIs(t, err, ErrSessionNotFound)
	})

	t.Run("refuses a session from another repository", func(t *testing.T) {
		// given
		dirs := testDirs(t)
		src := session(conversation())
		runExport(t, dirs, src)
		// when
		_, err := NewStore(dirs, "/other/repo", time.Now).Load(src.id)
		// then
		require.ErrorIs(t, err, ErrRepoMismatch)
		assert.Contains(t, err.Error(), "/work/repo")
	})

	t.Run("loads a reply saved without a model or effort", func(t *testing.T) {
		// given
		dirs := testDirs(t)
		dir := dirs.Sessions
		id := token.New()
		writeSession(t, dir, id, `{"session":"`+id+`","repo":"/work/repo","messages":[{"role":"assistant","content":"hi"}]}`)
		expected := []llm.Message{llm.AssistantMessage{Content: "hi"}}
		// when
		result, err := testStore(dirs).Load(id)
		// then
		require.NoError(t, err)
		assert.Equal(t, expected, result)
	})

	t.Run("rejects an unknown role", func(t *testing.T) {
		// given
		dirs := testDirs(t)
		dir := dirs.Sessions
		id := token.New()
		writeSession(t, dir, id, `{"session":"`+id+`","repo":"/work/repo","messages":[{"role":"robot","content":"beep"}]}`)
		// when
		_, err := testStore(dirs).Load(id)
		// then
		require.ErrorIs(t, err, ErrUnknownRole)
	})

	t.Run("reports a file that is not valid json", func(t *testing.T) {
		// given
		dirs := testDirs(t)
		dir := dirs.Sessions
		id := token.New()
		writeSession(t, dir, id, `{"session": [`)
		// when
		_, err := testStore(dirs).Load(id)
		// then
		require.Error(t, err)
		assert.NotErrorIs(t, err, ErrSessionNotFound)
		assert.NotErrorIs(t, err, ErrRepoMismatch)
		assert.Contains(t, err.Error(), id)
	})
}
