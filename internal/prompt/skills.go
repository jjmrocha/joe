package prompt

import "strings"

const (
	skillsStartTag = "<skills>"
	skillsEndTag   = "</skills>"

	skillsIntro = `Skills are how you work, not reference material.

A user message that starts with /<skill-name> asks you to use that skill on
the rest of the message. Load it with skill_load before you explore anything,
then follow it.

Announce every skill you load: "Loading <skill>". The skill_load call goes in
the same turn as its announcement — an announced skill you never load is a
skipped skill.
`

	loadingOtherSkills = `
## Loading other skills
The skill a message names runs the work and names the other skills to load,
and when. Load each one at the step that names it: not ahead of it, and never
skipped. Skipping one is the same failure as skipping the skill the message
names.

When a message names a second skill after the first, load the first now. Load
the second at the step that names it, or when the first skill ends if no step
does.
`

	examplesHeading = `
## Example
A /<skill-name> message is one turn: the announcement, then the skill_load
call — a real tool call, never written out as text:

  "/research how does Load resolve the profile?"
  Loading research
  → tool call skill_load, skill_name "research"
`

	duringTheWork = `
## During the work
- This prompt's rules win over a loaded skill. A skill's
  "When NOT to Use", or a step that contradicts this prompt, does not send you
  elsewhere or override it — follow this prompt, and the rest of the skill as
  written.
- Apply each fix approved in addressing-findings through
  using-software-specialists' Implementation phase: coding-discipline,
  designing-top-down, designing-interfaces when an interface changes, and
  writing-unit-tests once the code works.
- Load a skill only when its text is not already in this conversation — a
  /<skill-name> message for a skill already loaded means following that copy,
  not loading it again.
- A message without a /<skill-name> prefix stays in the skill already in use.
- A skill lists the files it ships. Read the ones it tells you to with
  skill_load_file, giving the skill's name and the file's path — naming a
  reference file is not reading it.
- When a skill says to run one of the files it ships — "uv run
  scripts/kb-lock.py acquire <kb_path>", say — run it with skill_execute_file,
  never with shell_run. On a non-zero exit status, do what the skill says. If
  the call itself fails, tell the user and stop that step.
- When a step needs a tool that neither you nor a subagent has — a web search
  when you have no researcher subagent, say — tell the user which tool is
  missing and stop there; never answer that step from memory instead.
`
)

func buildSkills() string {
	var builder strings.Builder

	builder.WriteString("\n")
	builder.WriteString(skillsStartTag)
	builder.WriteString("\n")
	builder.WriteString(skillsIntro)
	builder.WriteString(loadingOtherSkills)
	builder.WriteString(examplesHeading)
	builder.WriteString(duringTheWork)
	builder.WriteString(skillsEndTag)
	builder.WriteString("\n")

	return builder.String()
}
