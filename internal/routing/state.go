package routing

import (
	"regexp"
	"slices"
	"unicode/utf8"

	"github.com/jjmrocha/ai-toolkit/llm"
)

const (
	maxStateBytes = 64_000
	lastReplyTag  = "last-reply"
	messageTag    = "message"
)

var closingTagPattern = regexp.MustCompile(`(?i)</\s*(last-reply|message)\b(\s*>)?`)

func buildState(history []llm.Message, userInput string) (string, bool) {
	message := element(messageTag, withoutClosingTags(userInput))
	if len(message) > maxStateBytes {
		return "", false
	}

	reply := withoutClosingTags(lastReply(history))
	if reply == "" {
		return message, true
	}

	room := maxStateBytes - len(message) - len(element(lastReplyTag, ""))

	return element(lastReplyTag, tail(reply, room)) + message, true
}

func lastReply(history []llm.Message) string {
	for _, message := range slices.Backward(history) {
		if reply, isReply := message.(llm.AssistantMessage); isReply && reply.Content != "" {
			return reply.Content
		}
	}

	return ""
}

func withoutClosingTags(text string) string {
	for closingTagPattern.MatchString(text) {
		text = closingTagPattern.ReplaceAllLiteralString(text, "")
	}

	return text
}

func tail(text string, size int) string {
	if size <= 0 {
		return ""
	}

	if len(text) <= size {
		return text
	}

	start := len(text) - size
	for start < len(text) && !utf8.RuneStart(text[start]) {
		start++
	}

	return text[start:]
}

func element(tag, content string) string {
	return "<" + tag + ">\n" + content + "\n</" + tag + ">\n"
}
