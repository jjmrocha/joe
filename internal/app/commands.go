package app

import (
	"github.com/jjmrocha/ai-chat/chat"
	"github.com/jjmrocha/ai-toolkit/agent"
	"github.com/jjmrocha/ai-toolkit/mcp"
	"github.com/jjmrocha/ai-toolkit/skills"
	"github.com/jjmrocha/joe/internal/session"
	"github.com/jjmrocha/joe/internal/skillset"
)

type skillCommand struct {
	name   string
	help   string
	needKB bool
}

var skillCommands = []skillCommand{
	{name: skillset.AddressingFindings, help: "Work through review findings one at a time"},
	{name: skillset.AnalyzeCode, help: "Review code for bugs, security and tech debt"},
	{name: skillset.Brainstorm, help: "Turn an idea into an approved design"},
	{name: skillset.GuidingManualTesting, help: "Guide manual testing of a change"},
	{name: skillset.KnowledgeBase, help: "Query or update the knowledge base", needKB: true},
	{name: skillset.Research, help: "Answer a question about the code base, with sources"},
	{name: skillset.UsingSoftwareSpecialists, help: "Plan and implement a code change"},
	{name: skillset.WritingUnitTests, help: "Add unit tests to existing code"},
}

type commandsRequest struct {
	kbPath     string
	sessions   *session.Store
	mcpManager *mcp.Manager
	skills     *skills.Collection
	agent      *agent.Agent
}

func buildCommands(r *commandsRequest) []chat.Option {
	var options []chat.Option

	for _, cmd := range skillCommands {
		if r.kbPath != "" || !cmd.needKB {
			options = append(options, chat.WithSkillCommand(cmd.name, cmd.help))
		}
	}

	return append(options,
		chat.WithMCP(r.mcpManager),
		chat.WithClearCommand(),
		chat.WithCompactCommand(),
		chat.WithSkills(r.skills),
		chat.WithCommand(r.sessions.ExportCommand(r.agent)),
	)
}
