package engine

import (
	"strings"
	"testing"

	"github.com/jjmrocha/ai-toolkit/mcp"
	"github.com/jjmrocha/ai-toolkit/tools"
	"github.com/jjmrocha/go-algo/fn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	brokenServer  = "broken"
	firstServer   = "first"
	secondServer  = "second"
	missingBinary = "definitely-not-a-binary"
)

type fakeProgress struct {
	texts []string
	lines []string
}

func (f *fakeProgress) SetText(text string) { f.texts = append(f.texts, text) }

func (f *fakeProgress) Println(text string) { f.lines = append(f.lines, text) }

func TestNewMCPManager(t *testing.T) {
	t.Run("registers every server without starting it", func(t *testing.T) {
		// given
		clients := []mcp.ClientConfig{
			{Name: firstServer, Command: missingBinary},
			{Name: secondServer, Command: missingBinary},
		}
		// when
		mcpManager, err := newMCPManager(tools.NewToolBox(), clients)
		// then
		require.NoError(t, err)
		t.Cleanup(mcpManager.Close)

		result := fn.Map(mcpManager.Status(), func(status mcp.Status) string { return status.Name })
		assert.Equal(t, []string{firstServer, secondServer}, result)
	})

	t.Run("rejects a server without a command", func(t *testing.T) {
		// given
		clients := []mcp.ClientConfig{{Name: brokenServer}}
		// when
		_, err := newMCPManager(tools.NewToolBox(), clients)
		// then
		require.ErrorIs(t, err, mcp.ErrCommandRequired)
		assert.True(t, strings.HasPrefix(err.Error(), brokenServer+": "), err.Error())
	})
}

func TestStartMCPs(t *testing.T) {
	t.Run("carries on when a boot server fails to start", func(t *testing.T) {
		// given
		clients := []mcp.ClientConfig{{Name: brokenServer, Command: missingBinary}}

		mcpManager, err := newMCPManager(tools.NewToolBox(), clients)
		require.NoError(t, err)
		t.Cleanup(mcpManager.Close)
		// when
		startMCPs(t.Context(), mcpManager, []string{brokenServer}, &fakeProgress{})
		// then
		result := mcpManager.Status()
		require.Len(t, result, 1)
		assert.Equal(t, brokenServer, result[0].Name)
		assert.False(t, result[0].Active)
	})

	t.Run("shows each server as it starts", func(t *testing.T) {
		// given
		clients := []mcp.ClientConfig{
			{Name: firstServer, Command: missingBinary},
			{Name: secondServer, Command: missingBinary},
		}

		mcpManager, err := newMCPManager(tools.NewToolBox(), clients)
		require.NoError(t, err)
		t.Cleanup(mcpManager.Close)

		line := &fakeProgress{}
		// when
		startMCPs(t.Context(), mcpManager, []string{firstServer, secondServer}, line)
		// then
		expected := []string{"Starting MCP server first…", "Starting MCP server second…"}
		assert.Equal(t, expected, line.texts)
	})

	t.Run("prints a lasting line for a server that fails to start", func(t *testing.T) {
		// given
		clients := []mcp.ClientConfig{{Name: brokenServer, Command: missingBinary}}

		mcpManager, err := newMCPManager(tools.NewToolBox(), clients)
		require.NoError(t, err)
		t.Cleanup(mcpManager.Close)

		line := &fakeProgress{}
		// when
		startMCPs(t.Context(), mcpManager, []string{brokenServer}, line)
		// then
		require.Len(t, line.lines, 1)
		assert.True(t, strings.HasPrefix(line.lines[0], "starting mcp broken: "), line.lines[0])
	})

	t.Run("shows nothing when no server is turned on", func(t *testing.T) {
		// given
		mcpManager, err := newMCPManager(tools.NewToolBox(), nil)
		require.NoError(t, err)
		t.Cleanup(mcpManager.Close)

		line := &fakeProgress{}
		// when
		startMCPs(t.Context(), mcpManager, nil, line)
		// then
		assert.Empty(t, line.texts)
		assert.Empty(t, line.lines)
	})
}
