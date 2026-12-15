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

	nonEntrySkills = `
## Skills that are not entry points
coding-discipline, designing-interfaces, designing-top-down and
test-driven-development are never entry skills. The entry skills load them at the step that needs them.
A message that names one of them is still routed; load the named one at its step.

Descriptions in <available-skills> say when a step inside another skill
applies. They are never a reason to load a skill the message does not name.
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
- The entry skill runs the work and names the other skills to load, and when.
  Do not load them ahead of it.
- When a skill step says to load another skill, load it at that step.
  Skipping it is the same failure as skipping the entry skill.
- When a skill hands off — analyze-code to addressing-findings or to
  using-software-specialists, addressing-findings to using-software-specialists,
  guiding-manual-testing to using-software-specialists, brainstorm to
  using-software-specialists for its Project Planner — load the skill it names.
- Apply each fix approved in addressing-findings through
  using-software-specialists' Implementation phase: coding-discipline,
  designing-top-down, test-driven-development, and designing-interfaces when an
  interface changes.
- Load a skill only when its text is not already in this conversation — a
  /<skill-name> message for a skill already loaded means following that copy,
  not loading it again.
- A message without a /<skill-name> prefix stays in the skill already in use.
- A skill lists the files it ships. Read the ones it tells you to with
  skill_load_file, giving the skill's name and the file's path — naming a
  reference file is not reading it.
- When a skill says to run one of the files it ships — "uv run
  scripts/kb-lock.py acquire <kb_path>", say — run it with skill_execute_file,
  giving the skill's name, the file's path and the arguments. Never run it with
  shell_run: the path is relative to the skill's folder, not the repository.
  A non-zero exit status is the script's answer, so do what the skill says for
  it. If the call itself fails, tell the user and stop that step.
- When a step needs a tool this session does not have — a web search to answer
  from outside the code base, say — tell the user which tool is missing and
  stop there; never answer that step from memory instead.
`
)

func buildSkills() string {
	var builder strings.Builder

	builder.WriteString("\n")
	builder.WriteString(skillsStartTag)
	builder.WriteString("\n")
	builder.WriteString(skillsIntro)
	builder.WriteString(nonEntrySkills)
	builder.WriteString(examplesHeading)
	builder.WriteString(duringTheWork)
	builder.WriteString(skillsEndTag)
	builder.WriteString("\n")

	return builder.String()
}
