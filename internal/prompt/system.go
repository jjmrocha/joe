package prompt

import (
	"strings"

	"github.com/jjmrocha/joe/internal/toolblock"
)

const (
	instructionsStartTag = "<instructions>"
	instructionsEndTag   = "</instructions>"
)

func buildSystemInstructions(r Request) string {
	var builder strings.Builder

	builder.WriteString("\n")
	builder.WriteString(instructionsStartTag)
	builder.WriteString("\n")

	builder.WriteString(buildLocations(r.RepoPath, r.KBPath))
	builder.WriteString(buildBoundaries(r.RepoPath, r.KBPath))
	builder.WriteString(buildGuard())
	builder.WriteString(buildUntrusted())
	builder.WriteString(toolblock.Render(r.ToolInstructions))
	builder.WriteString(buildSkills())
	builder.WriteString(buildKnowledgeBase(r.KBPath))

	if r.WithExplorer || r.WithReviewer || r.WithResearcher {
		builder.WriteString(buildSubagents(r))
	}

	builder.WriteString(buildClassifier())
	builder.WriteString(buildOtherRepositories())
	builder.WriteString(buildContradictions())
	builder.WriteString(buildWorkingWithUser())

	builder.WriteString(instructionsEndTag)
	builder.WriteString("\n")

	return builder.String()
}
