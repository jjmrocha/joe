package instructions

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRender(t *testing.T) {
	t.Run("writes each block in the given order", func(t *testing.T) {
		// given
		blocks := []Block{
			{Path: "/home/me/.claude/CLAUDE.md", Content: terse},
			{Path: "/src/joe/CLAUDE.md", Content: useTestify},
		}
		// when
		result := Render(blocks)
		// then
		expected := "<block file=\"/home/me/.claude/CLAUDE.md\">\n" + terse + "\n</block>\n" +
			"<block file=\"/src/joe/CLAUDE.md\">\n" + useTestify + "\n</block>\n"
		assert.Equal(t, expected, result)
	})

	t.Run("writes nothing without blocks", func(t *testing.T) {
		// when
		result := Render(nil)
		// then
		assert.Empty(t, result)
	})

	t.Run("quotes a path with a double quote", func(t *testing.T) {
		// given
		blocks := []Block{{Path: `/src/a"b/CLAUDE.md`, Content: terse}}
		// when
		result := Render(blocks)
		// then
		expected := "<block file=\"/src/a\\\"b/CLAUDE.md\">\n" + terse + "\n</block>\n"
		assert.Equal(t, expected, result)
	})
}
