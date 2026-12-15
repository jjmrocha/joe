package prompt

import (
	"strings"

	"github.com/jjmrocha/joe/internal/toolblock"
)

const (
	instructionsStartTag = "<instructions>"
	instructionsEndTag   = "</instructions>"
)

func buildInstructions(r Request) string {
	var builder strings.Builder

	builder.WriteString("\n")
	builder.WriteString(instructionsStartTag)
	builder.WriteString("\n")

	builder.WriteString(buildLocations(r.RepoPath, r.KBPath))
	builder.WriteString(toolblock.Render(r.ToolInstructions))
	builder.WriteString(buildResearch(r.KBPath))
	builder.WriteString(buildAnswer())

	builder.WriteString(instructionsEndTag)
	builder.WriteString("\n")

	return builder.String()
}
