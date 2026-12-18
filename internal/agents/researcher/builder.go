package researcher

import (
	"strings"

	"github.com/jjmrocha/ai-toolkit/mcp"
)

func (Subagent) Prompt(toolInstructions []mcp.Instruction) string {
	var builder strings.Builder

	builder.WriteString(buildRole())
	builder.WriteString(buildInstructions(toolInstructions))

	return builder.String()
}
