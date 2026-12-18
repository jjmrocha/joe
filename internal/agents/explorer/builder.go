package explorer

import (
	"strings"

	"github.com/jjmrocha/ai-toolkit/mcp"
)

func (s Subagent) Prompt(toolInstructions []mcp.Instruction) string {
	var builder strings.Builder

	builder.WriteString(buildRole())
	builder.WriteString(buildInstructions(s.cfg, toolInstructions))

	return builder.String()
}
