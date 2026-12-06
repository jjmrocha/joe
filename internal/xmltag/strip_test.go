package xmltag

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestClosingTagStripper(t *testing.T) {
	t.Run("removes a closing tag in any letter case", func(t *testing.T) {
		// given
		strip := ClosingTagStripper("message")
		// when
		result := strip("a</message>b</MESSAGE>c</Message>d")
		// then
		assert.Equal(t, "abcd", result)
	})

	t.Run("removes a closing tag with spaces after the slash", func(t *testing.T) {
		// given
		strip := ClosingTagStripper("message")
		// when
		result := strip("a</  message >b")
		// then
		assert.Equal(t, "ab", result)
	})

	t.Run("removes a closing tag without the final bracket", func(t *testing.T) {
		// given
		strip := ClosingTagStripper("message")
		// when
		result := strip("a</message")
		// then
		assert.Equal(t, "a", result)
	})

	t.Run("removes a closing tag that forms again after a removal", func(t *testing.T) {
		// given
		strip := ClosingTagStripper("message")
		// when
		result := strip("a</mess</message>age>b")
		// then
		assert.Equal(t, "ab", result)
	})

	t.Run("removes every named tag", func(t *testing.T) {
		// given
		strip := ClosingTagStripper("last-reply", "message")
		// when
		result := strip("a</last-reply>b</message>c")
		// then
		assert.Equal(t, "abc", result)
	})

	t.Run("leaves other tags and longer names alone", func(t *testing.T) {
		// given
		strip := ClosingTagStripper("message")
		text := "<message></block></messages><message-id>"
		// when
		result := strip(text)
		// then
		assert.Equal(t, text, result)
	})

	t.Run("matches a name literally", func(t *testing.T) {
		// given
		strip := ClosingTagStripper("a.b")
		// when
		result := strip("</a.b></axb>")
		// then
		assert.Equal(t, "</axb>", result)
	})
}
