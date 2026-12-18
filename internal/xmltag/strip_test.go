package xmltag

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

const messageTag = "message"

func TestClosingTagStripper(t *testing.T) {
	testCases := []struct {
		name     string
		tags     []string
		text     string
		expected string
	}{
		{name: "removes a closing tag in any letter case", tags: []string{messageTag}, text: "a</message>b</MESSAGE>c</Message>d", expected: "abcd"},
		{name: "removes a closing tag with spaces after the slash", tags: []string{messageTag}, text: "a</  message >b", expected: "ab"},
		{name: "removes a closing tag without the final bracket", tags: []string{messageTag}, text: "a</message", expected: "a"},
		{name: "removes a closing tag that forms again after a removal", tags: []string{messageTag}, text: "a</mess</message>age>b", expected: "ab"},
		{name: "removes every named tag", tags: []string{"last-reply", messageTag}, text: "a</last-reply>b</message>c", expected: "abc"},
		{name: "leaves other tags and longer names alone", tags: []string{messageTag}, text: "<message></block></messages><message-id>", expected: "<message></block></messages><message-id>"},
		{name: "matches a name literally", tags: []string{"a.b"}, text: "</a.b></axb>", expected: "</axb>"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			// given
			strip := ClosingTagStripper(testCase.tags...)
			// when
			result := strip(testCase.text)
			// then
			assert.Equal(t, testCase.expected, result)
		})
	}
}
