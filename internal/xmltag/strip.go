package xmltag

import (
	"regexp"
	"strings"

	"github.com/jjmrocha/go-algo/fn"
)

func ClosingTagStripper(names ...string) func(text string) string {
	pattern := regexp.MustCompile(`(?i)</\s*(` + strings.Join(fn.Map(names, regexp.QuoteMeta), "|") + `)\b(\s*>)?`)

	return func(text string) string {
		for pattern.MatchString(text) {
			text = pattern.ReplaceAllLiteralString(text, "")
		}

		return text
	}
}
