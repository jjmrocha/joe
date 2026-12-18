package routing

import (
	"strings"

	"github.com/jjmrocha/ai-toolkit/skills"
	"github.com/jjmrocha/go-algo/fn"
	"github.com/jjmrocha/joe/internal/skillset"
)

const (
	noneDescription = "No skill: the message continues the work in the last reply — an answer to its question, a follow-up on the same work; or it asks for a concept or term explained, with nothing to decide and nothing to change here; or it asks only for a rename, a typo fix or a comment-only edit"

	instructionsIntro = `Pick the option that fits the user's new message to a coding agent. Each
option describes what the user wants to end up with: decide on that, not on
the words they use.

The state holds the agent's last reply in <last-reply>, when there is one,
and then the new message in <message>. Pick none when the new message
continues the work in the last reply, such as an answer to a question the
reply asked.
`

	tieBreakers = `
Tie-breakers:
- "Review and fix" is review: the review only reports. Going through the
  findings it reported, one by one, is findings.
- Comments already on a PR are findings. A fresh review of that PR is review.
- Explaining how something works is codebase-answer. Explaining why it is
  broken is broken.
- Tests only is tests-only. Tests that come with a code change take that
  change's option.
- A change to an existing plan file is plan-change, even when it adds a
  capability. Implementing an existing plan is plan-implement.
- A precise request for a new capability is still new-capability: precision
  never makes it other-change.
`

	examplesHeading = `
Examples, message → option:
`

	followUps = `
Follow-ups, last reply → message → option:
(an answer about the code) "ok, now fix it" → broken
(a review report) "go through them" → findings
(a brainstorm question) "what about rate limits?" → none
`
)

const (
	kbWriteRoute        = "kb-write"
	findingsRoute       = "findings"
	reviewRoute         = "review"
	manualTestingRoute  = "manual-testing"
	styleRoute          = "style"
	testsOnlyRoute      = "tests-only"
	brokenRoute         = "broken"
	planChangeRoute     = "plan-change"
	planImplementRoute  = "plan-implement"
	newCapabilityRoute  = "new-capability"
	otherChangeRoute    = "other-change"
	codebaseAnswerRoute = "codebase-answer"
	outsideAnswerRoute  = "outside-answer"
)

type route struct {
	id     string
	wants  string
	load   string
	needKB bool
}

var routes = []route{
	{id: kbWriteRoute, wants: "The knowledge base written to or audited — ingest, update, lint, write a manual", load: skillset.KnowledgeBase, needKB: true},
	{id: findingsRoute, wants: "Findings already reported worked through one at a time — an analyze-code report, PR review comments, an audit or issue list", load: skillset.AddressingFindings},
	{id: reviewRoute, wants: "A review of existing code — a diff, branch, PR, module; quality, security, tech debt", load: skillset.AnalyzeCode},
	{id: manualTestingRoute, wants: "To be guided through testing a change by hand on a local or staging environment", load: skillset.GuidingManualTesting},
	{id: styleRoute, wants: "Style, formatting or naming checked, or a style question answered", load: skillset.StyleChecker},
	{id: testsOnlyRoute, wants: `Tests added to existing code, with no production change — "write tests for X", "cover this edge case"`, load: skillset.WritingUnitTests},
	{id: brokenRoute, wants: `Something broken fixed or explained — bug, failing test, crash, vulnerability, CI or build failure — even when asked as "why does X fail?"`, load: skillset.UsingSoftwareSpecialists},
	{id: planChangeRoute, wants: "An existing plan file changed", load: skillset.Brainstorm},
	{id: planImplementRoute, wants: `An existing plan implemented — "implement plans/X.md"`, load: skillset.UsingSoftwareSpecialists},
	{id: newCapabilityRoute, wants: "A new capability, a change callers will see, or a restructuring — feature, new or widened interface, flag, contract change, refactor, migration — however precisely the user specified it", load: skillset.Brainstorm},
	{id: otherChangeRoute, wants: "Any other code change — perf tuning, dependency bump", load: skillset.UsingSoftwareSpecialists},
	{id: codebaseAnswerRoute, wants: "An answer about this code base or what is documented about it, plans included", load: skillset.Research},
	{id: outsideAnswerRoute, wants: `An answer from outside this code base — best practice, library choice, "is X true?"`, load: skillset.UsingSoftwareSpecialists},
}

type example struct {
	message string
	option  string
	needKB  bool
}

var examples = []example{
	{message: `"How does Load resolve the profile?"`, option: codebaseAnswerRoute},
	{message: `"Why does Load pick the wrong profile?"`, option: brokenRoute},
	{message: `"Is there a plan for PROJ-1234?"`, option: codebaseAnswerRoute},
	{message: `"Why does TestLoad fail on CI?"`, option: brokenRoute},
	{message: `"Fix the SQL injection in the search handler"`, option: brokenRoute},
	{message: `"Fix the nil panic in Load and add a test for it"`, option: brokenRoute},
	{message: `"Bump golang.org/x/net to v0.40"`, option: otherChangeRoute},
	{message: `"Which Go TUI library should we use?"`, option: outsideAnswerRoute},
	{message: `"What is the difference between a mutex and a channel?"`, option: noneOption},
	{message: `"I'd like plugin support, not sure what shape yet"`, option: newCapabilityRoute},
	{message: `"Add a --verbose flag"`, option: newCapabilityRoute},
	{message: `"Add an Instructions() method to mcp.Client"`, option: newCapabilityRoute},
	{message: `"Refactor Load into smaller functions"`, option: newCapabilityRoute},
	{message: `"Use TDD to add a --verbose flag"`, option: newCapabilityRoute},
	{message: `"Add a rollback step to plans/proj-12.md"`, option: planChangeRoute},
	{message: `"Implement plans/proj-12.md"`, option: planImplementRoute},
	{message: `"Review my branch before I open the PR"`, option: reviewRoute},
	{message: `"Review PR #12 and fix what you find"`, option: reviewRoute},
	{message: `"Go through those findings one at a time"`, option: findingsRoute},
	{message: `"Address the comments on PR #12"`, option: findingsRoute},
	{message: `"Does internal/config follow Go naming conventions?"`, option: styleRoute},
	{message: `"Write tests for config.Load"`, option: testsOnlyRoute},
	{message: `"Cover the empty-profile edge case in load_test"`, option: testsOnlyRoute},
	{message: `"Help me check the new setup flow on my machine"`, option: manualTestingRoute},
	{message: `"Update the wiki with what we just changed"`, option: kbWriteRoute, needKB: true},
	{message: `"Write a manual for running joe"`, option: kbWriteRoute, needKB: true},
	{message: `"Rename cfg to conf in config.go"`, option: noneOption},
}

func buildOptions(skillCollection *skills.Collection, withKB bool) map[string]option {
	options := map[string]option{noneOption: {description: noneDescription}}

	for _, row := range routes {
		if withKB || !row.needKB {
			options[row.id] = option{skill: row.load, description: row.wants}
		}
	}

	for _, name := range userSkills(skillCollection) {
		if description, found := skillCollection.Description(name); found {
			options[name] = option{skill: name, description: description}
		}
	}

	return options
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
	builder.WriteString(tieBreakers)
	builder.WriteString(examplesHeading)

	kept := fn.Filter(examples, func(e example) bool { return withKB || !e.needKB })
	for _, e := range kept {
		builder.WriteString(e.message + " → " + e.option + "\n")
	}

	builder.WriteString(followUps)

	return builder.String()
}
