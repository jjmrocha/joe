package coding

import (
	"strings"

	"github.com/jjmrocha/ai-toolkit/mcp"
)

func (m MainAgent) Prompt(toolInstructions []mcp.Instruction) string {
	var builder strings.Builder

	builder.WriteString(buildRole())
	builder.WriteString(buildSystemInstructions(m.cfg, toolInstructions))
	builder.WriteString(buildUserInstructions(m.cfg.UserInstructions))

	return builder.String()
}
