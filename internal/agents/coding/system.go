package coding

import (
	"strings"

	"github.com/jjmrocha/ai-toolkit/mcp"
	"github.com/jjmrocha/joe/internal/toolblock"
)

const (
	instructionsStartTag = "<instructions>"
	instructionsEndTag   = "</instructions>"
)

func buildSystemInstructions(cfg Config, toolInstructions []mcp.Instruction) string {
	var builder strings.Builder

	builder.WriteString("\n")
	builder.WriteString(instructionsStartTag)
	builder.WriteString("\n")

	builder.WriteString(buildLocations(cfg.RepoPath, cfg.KBPath))
	builder.WriteString(buildBoundaries(cfg.RepoPath, cfg.KBPath))
	builder.WriteString(buildGuard())
	builder.WriteString(buildUntrusted())
	builder.WriteString(toolblock.Render(toolInstructions))
	builder.WriteString(buildSkills())
	builder.WriteString(buildKnowledgeBase(cfg.KBPath, cfg.ProfilePath))
	builder.WriteString(buildSubagents(cfg))
	builder.WriteString(buildOtherRepositories())
	builder.WriteString(buildContradictions())
	builder.WriteString(buildWorkingWithUser())

	builder.WriteString(instructionsEndTag)
	builder.WriteString("\n")

	return builder.String()
}
