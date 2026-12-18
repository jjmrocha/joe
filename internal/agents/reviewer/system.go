package reviewer

import (
	"strings"

	"github.com/jjmrocha/ai-toolkit/mcp"
	"github.com/jjmrocha/joe/internal/toolblock"
)

const (
	instructionsStartTag = "<instructions>"
	instructionsEndTag   = "</instructions>"
)

func buildInstructions(cfg Config, toolInstructions []mcp.Instruction) string {
	var builder strings.Builder

	builder.WriteString("\n")
	builder.WriteString(instructionsStartTag)
	builder.WriteString("\n")

	builder.WriteString(buildLocations(cfg.RepoPath))
	builder.WriteString(toolblock.Render(toolInstructions))
	builder.WriteString(buildSkills())
	builder.WriteString(buildReview())
	builder.WriteString(buildFindings())

	builder.WriteString(instructionsEndTag)
	builder.WriteString("\n")

	return builder.String()
}
