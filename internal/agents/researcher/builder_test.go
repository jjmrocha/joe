package researcher

import (
	"strings"
	"testing"

	"github.com/jjmrocha/ai-toolkit/mcp"
	"github.com/stretchr/testify/assert"
)

func TestSubagent_Prompt(t *testing.T) {
	t.Run("starts with the role, followed by the instructions", func(t *testing.T) {
		// given
		subagent := New(Config{})
		// when
		result := subagent.Prompt(nil)
		// then
		assert.True(t, strings.HasPrefix(result, "\n<role>\n"))
		assert.Less(t, strings.Index(result, "</role>"), strings.Index(result, "<instructions>"))
		assert.True(t, strings.HasSuffix(result, "</instructions>\n"))
	})

	t.Run("limits a query to the public search terms the question needs", func(t *testing.T) {
		// given
		subagent := New(Config{})
		// when
		result := subagent.Prompt(nil)
		// then
		assert.Contains(t, result, "only the search terms the question needs")
		assert.Contains(t, result, "Never code, file paths")
	})

	t.Run("cites context7 by library ID and names the version each finding applies to", func(t *testing.T) {
		// given
		subagent := New(Config{})
		// when
		result := subagent.Prompt(nil)
		// then
		assert.Contains(t, result, "context7 library ID")
		assert.Contains(t, result, "name the version each finding applies to")
	})

	t.Run("orders the blocks: tools, research, answer", func(t *testing.T) {
		// given
		subagent := New(Config{})
		// when
		result := subagent.Prompt(nil)
		// then
		tools := strings.Index(result, "<tools>")
		research := strings.Index(result, "<how-to-research>")
		answer := strings.Index(result, "<answer>")
		assert.Positive(t, tools)
		assert.Less(t, tools, research)
		assert.Less(t, research, answer)
	})

	t.Run("names no location, because the researcher reaches no repository", func(t *testing.T) {
		// given
		subagent := New(Config{})
		// when
		result := subagent.Prompt(nil)
		// then
		assert.NotContains(t, result, "<locations>")
	})

	t.Run("renders each tool's instructions under its name, in name order", func(t *testing.T) {
		// given
		subagent := New(Config{})
		toolInstructions := []mcp.Instruction{
			{Name: "donsetch", Text: "Search the web."},
			{Name: "context7", Text: "Query library docs."},
		}
		// when
		result := subagent.Prompt(toolInstructions)
		// then
		expected := "<tools>\n" +
			"<tool-instructions name=\"context7\">\nQuery library docs.\n</tool-instructions>\n" +
			"<tool-instructions name=\"donsetch\">\nSearch the web.\n</tool-instructions>\n" +
			"</tools>\n"
		assert.Contains(t, result, expected)
	})

	t.Run("leaves no format verb unfilled", func(t *testing.T) {
		// given
		subagent := New(Config{})
		// when
		result := subagent.Prompt(nil)
		// then
		assert.NotContains(t, result, "%!")
		assert.NotContains(t, result, "%s")
	})
}
