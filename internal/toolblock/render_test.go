package toolblock

import (
	"testing"

	"github.com/jjmrocha/ai-toolkit/mcp"
	"github.com/stretchr/testify/assert"
)

const (
	shellTool = "shell"
	dateTool  = "date"
)

func TestRender(t *testing.T) {
	t.Run("writes each instruction sorted by name", func(t *testing.T) {
		// given
		instructions := []mcp.Instruction{
			{Name: shellTool, Text: "Run commands."},
			{Name: dateTool, Text: "Ask for the date."},
		}
		// when
		result := Render(instructions)
		// then
		expected := "\n<tools>\n" +
			"<tool-instructions name=\"date\">\nAsk for the date.\n</tool-instructions>\n" +
			"<tool-instructions name=\"shell\">\nRun commands.\n</tool-instructions>\n" +
			"</tools>\n"
		assert.Equal(t, expected, result)
	})

	t.Run("writes an empty block without instructions", func(t *testing.T) {
		// when
		result := Render(nil)
		// then
		assert.Equal(t, "\n<tools>\n</tools>\n", result)
	})

	t.Run("leaves the caller's slice in its order", func(t *testing.T) {
		// given
		instructions := []mcp.Instruction{{Name: shellTool}, {Name: dateTool}}
		// when
		Render(instructions)
		// then
		expected := []mcp.Instruction{{Name: shellTool}, {Name: dateTool}}
		assert.Equal(t, expected, instructions)
	})
}
