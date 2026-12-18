package routing

import (
	"slices"
	"strings"

	"github.com/jjmrocha/ai-toolkit/skills"
	"github.com/jjmrocha/go-algo/fn"
	"github.com/jjmrocha/joe/internal/skillset"
)

const (
	noneDescription = "No skill: the message continues the work in the last reply — an answer to its question, a follow-up on the same work; or it asks for a concept or term explained, with nothing to decide and nothing to change here; or it asks only for a rename, a typo fix or a comment-only edit"

	instructionsIntro = `Pick the option that fits the user's new message to a coding agent. Each
option is a skill, and its description says when to use it. Decide on what
the user wants to end up with, not on the words they use.

The state holds the agent's last reply in <last-reply>, when there is one,
and then the new message in <message>. Pick none when the new message
continues the work in the last reply, such as an answer to a question the
reply asked.
`

	tieBreakersHeading = `
Tie-breakers, what the user wants → option:
`

	tieBreakers = `- "Review and fix" is analyze-code: the review only reports. Going through
  the findings it reported, one by one, is addressing-findings.
- Comments already on a PR are addressing-findings. A fresh review of that PR
  is analyze-code.
- Explaining how something works is research. Explaining why it is broken is
  using-software-specialists.
- Tests only is writing-unit-tests. Tests that come with a code change take
  that change's option.
- A change to an existing plan file is brainstorm, even when it adds a
  capability. Implementing an existing plan is using-software-specialists.
- A precise request for a new capability is still brainstorm: precision never
  makes it using-software-specialists.
`

	examplesHeading = `
Examples, message → option:
`

	followUps = `
Follow-ups, last reply → message → option:
(an answer about the code) "ok, now fix it" → using-software-specialists
(a review report) "go through them" → addressing-findings
(a brainstorm question) "what about rate limits?" → none
`
)

type route struct {
	wants  string
	load   string
	needKB bool
}

var routes = []route{
	{wants: "The knowledge base written to or audited — ingest, update, lint, write a manual", load: skillset.KnowledgeBase, needKB: true},
	{wants: "Findings already reported worked through one at a time — an analyze-code report, PR review comments, an audit or issue list", load: skillset.AddressingFindings},
	{wants: "A review of existing code — a diff, branch, PR, module; quality, security, tech debt", load: skillset.AnalyzeCode},
	{wants: "To be guided through testing a change by hand on a local or staging environment", load: skillset.GuidingManualTesting},
	{wants: "Style, formatting or naming checked, or a style question answered", load: skillset.StyleChecker},
	{wants: `Tests added to existing code, with no production change — "write tests for X", "cover this edge case"`, load: skillset.WritingUnitTests},
	{wants: `Something broken fixed or explained — bug, failing test, crash, vulnerability, CI or build failure — even when asked as "why does X fail?"`, load: skillset.UsingSoftwareSpecialists},
	{wants: "An existing plan file changed", load: skillset.Brainstorm},
	{wants: `An existing plan implemented — "implement plans/X.md"`, load: skillset.UsingSoftwareSpecialists},
	{wants: "A new capability, a change callers will see, or a restructuring — feature, new or widened interface, flag, contract change, refactor, migration — however precisely the user specified it", load: skillset.Brainstorm},
	{wants: "Any other code change — perf tuning, dependency bump", load: skillset.UsingSoftwareSpecialists},
	{wants: "An answer about this code base or what is documented about it, plans included", load: skillset.Research},
	{wants: `An answer from outside this code base — best practice, library choice, "is X true?"`, load: skillset.UsingSoftwareSpecialists},
}

type example struct {
	message string
	option  string
	needKB  bool
}

var examples = []example{
	{message: `"How does Load resolve the profile?"`, option: skillset.Research},
	{message: `"Why does Load pick the wrong profile?"`, option: skillset.UsingSoftwareSpecialists},
	{message: `"Is there a plan for PROJ-1234?"`, option: skillset.Research},
	{message: `"Why does TestLoad fail on CI?"`, option: skillset.UsingSoftwareSpecialists},
	{message: `"Fix the SQL injection in the search handler"`, option: skillset.UsingSoftwareSpecialists},
	{message: `"Fix the nil panic in Load and add a test for it"`, option: skillset.UsingSoftwareSpecialists},
	{message: `"Bump golang.org/x/net to v0.40"`, option: skillset.UsingSoftwareSpecialists},
	{message: `"Which Go TUI library should we use?"`, option: skillset.UsingSoftwareSpecialists},
	{message: `"What is the difference between a mutex and a channel?"`, option: noneOption},
	{message: `"I'd like plugin support, not sure what shape yet"`, option: skillset.Brainstorm},
	{message: `"Add a --verbose flag"`, option: skillset.Brainstorm},
	{message: `"Add an Instructions() method to mcp.Client"`, option: skillset.Brainstorm},
	{message: `"Refactor Load into smaller functions"`, option: skillset.Brainstorm},
	{message: `"Use TDD to add a --verbose flag"`, option: skillset.Brainstorm},
	{message: `"Add a rollback step to plans/proj-12.md"`, option: skillset.Brainstorm},
	{message: `"Implement plans/proj-12.md"`, option: skillset.UsingSoftwareSpecialists},
	{message: `"Review my branch before I open the PR"`, option: skillset.AnalyzeCode},
	{message: `"Review PR #12 and fix what you find"`, option: skillset.AnalyzeCode},
	{message: `"Go through those findings one at a time"`, option: skillset.AddressingFindings},
	{message: `"Address the comments on PR #12"`, option: skillset.AddressingFindings},
	{message: `"Does internal/config follow Go naming conventions?"`, option: skillset.StyleChecker},
	{message: `"Write tests for config.Load"`, option: skillset.WritingUnitTests},
	{message: `"Cover the empty-profile edge case in load_test"`, option: skillset.WritingUnitTests},
	{message: `"Help me check the new setup flow on my machine"`, option: skillset.GuidingManualTesting},
	{message: `"Update the wiki with what we just changed"`, option: skillset.KnowledgeBase, needKB: true},
	{message: `"Write a manual for running joe"`, option: skillset.KnowledgeBase, needKB: true},
	{message: `"Rename cfg to conf in config.go"`, option: noneOption},
}

func buildOptions(skillCollection *skills.Collection, withKB bool) map[string]option {
	options := map[string]option{noneOption: {description: noneDescription}}

	for _, name := range slices.Concat(entrySkills(withKB), userSkills(skillCollection)) {
		if description, found := skillCollection.Description(name); found {
			options[name] = option{skill: name, description: description}
		}
	}

	return options
}

func keptRoutes(withKB bool) []route {
	return fn.Filter(routes, func(row route) bool { return withKB || !row.needKB })
}

func entrySkills(withKB bool) []string {
	return fn.Map(keptRoutes(withKB), func(row route) string { return row.load })
}

func userSkills(skillCollection *skills.Collection) []string {
	return fn.Filter(skillCollection.Skills(), func(name string) bool { return !skillset.IsBuiltIn(name) })
}

func descriptions(options map[string]option) map[string]string {
	result := make(map[string]string, len(options))
	for id, entry := range options {
		result[id] = entry.description
	}

	return result
}

func instructions(withKB bool) string {
	var builder strings.Builder

	builder.WriteString(instructionsIntro)
	builder.WriteString(tieBreakersHeading)

	for _, row := range keptRoutes(withKB) {
		builder.WriteString("- " + row.wants + " → " + row.load + "\n")
	}

	builder.WriteString(tieBreakers)
	builder.WriteString(examplesHeading)

	kept := fn.Filter(examples, func(e example) bool { return withKB || !e.needKB })
	for _, e := range kept {
		builder.WriteString(e.message + " → " + e.option + "\n")
	}

	builder.WriteString(followUps)

	return builder.String()
}
