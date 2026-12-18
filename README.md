<div align="center">

<img src="logo.svg" alt="joe" width="360">

**The Opinionated Coding Agent**

Named after [Joe Armstrong](https://en.wikipedia.org/wiki/Joe_Armstrong_(programmer)), the creator of Erlang.

[![CI](https://github.com/jjmrocha/joe/actions/workflows/ci.yml/badge.svg)](https://github.com/jjmrocha/joe/actions/workflows/ci.yml)
[![Go](https://img.shields.io/badge/go-1.27%2B-00ADD8)](https://go.dev/dl/)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

[Why joe](#why-joe-the-workflow) · [What makes it practical](#what-makes-it-practical) · [Is joe for you?](#is-joe-for-you) · [Quickstart](#quickstart) · [Manual](docs/manual.md)

</div>

joe is one engineer's way of building software, made into a coding agent. It brings its own
workflow and follows it on each request, so it does not adapt to the way that you work. If
the workflow fits you, joe enforces it for you.

```
$ joe

❯ add a /version command that prints joe's version

  Loading brainstorm

● skill_load(skill_name="brainstorm")
  ⎿ <6.5 KB> · 379ms

  Loading knowledge-base (kb_path configured)

● kbase_read(path="wiki/joe/index.md")
  ⎿ <10.5 KB> · 240ms

● find_symbol(include_body=true, name_path_pattern="buildCommands", relative_path="internal/app/commands.go")
  ⎿ <755 B> · 303ms

  ⋮ 10 more tool calls

  Findings from the repo and KB:

  • No version string exists anywhere in joe's code — no const, no ldflags, no debug.ReadBuildInfo use.
  • Slash commands are registered in internal/app/commands.go (buildCommands, line 39) — the
    pattern in wiki/ai-chat/patterns/add-slash-command.

  The one real design decision is where the version value comes from:

  1. Hardcoded const — bumped by hand. Simple, drifts if forgotten. (my default)
  2. ldflags -X — set at build time. Accurate, but go run / go install print empty.
  3. runtime/debug.ReadBuildInfo — reports (devel) for local make build.

  Where should the version number come from?

──────────────────────────────────────────────────────────────────────────
 13 tool calls · 26s llm · 3s tools · ↑33.08K (87% cached) ↓616 tokens
```

---

## Why joe: the workflow

joe sends each request to a skill, which is a written procedure for that type of work, and
it tells you which skill it loaded. The skills give the work to each other, so the work goes
through the same loop each time:

```mermaid
flowchart TD
    Q([A question]) --> RS[research]
    Idea([An idea]) --> BS[brainstorm]
    PR([PR comments]) --> AF[addressing-findings]
    RS -->|findings| BS
    BS -->|approved plan| USS[using-software-specialists]
    USS -->|implemented| AC[analyze-code]
    AC -->|findings| AF
    AF -->|approved fix| USS
    AC -->|plan changes| BS
    AC -->|clean| Ship([Ship])
    USS -.->|on request| GT[guiding-manual-testing]
    GT -->|bug proven| USS
```

| Skill | What joe does |
|---|---|
| `research` | Answers questions about your code. It reads the code and cites the lines, and it never answers from memory |
| `brainstorm` | Asks one question at a time and agrees on a design with you before it writes code. The design becomes a saved plan. joe divides large work into parts and builds one part at a time |
| `using-software-specialists` | Builds the plan as a team would. It applies the view of an architect, a security engineer and a tester where each one applies. It writes the tests when the code works, and it checks the depth of each new interface |
| `analyze-code` | Reviews the change from five angles, checks each finding a second time and reports. It never fixes the code |
| `addressing-findings` | Goes through the findings one at a time and recommends a fix for each one. Nothing changes until you decide |
| `guiding-manual-testing` | Guides you through a test on a real environment, one step at a time. You run each step, and joe reads the result |

"Too small to need a skill" is never an excuse. A precise request also gets a short design
conversation. This conversation confirms that joe understood you, and it shows you what you
did not think about.

---

## What makes it practical

### A knowledge base of your organisation

One repository seldom has all the information that an agent needs. Give joe a folder, and
ask it to ingest each repository. joe reads the code and writes a wiki of what it finds:
entities, interfaces, events, jobs, dependencies and rules. When all your services are in
the wiki, joe knows, before it changes anything, which service owns some data and who
consumes an event.

joe also saves the plans from `brainstorm` in the knowledge base, so the work continues from
where it stopped. The code is always the truth. If a wiki page does not agree with the code,
joe tells you and uses the code.

### A classification model for routine decisions

joe asks a classification model for the routine decisions, so the model that writes your
code does not make them. A classification model writes no text, and it answers a typed
question (yes or no, a choice, a score) with a probability. joe uses TypeSafe's
[Jev](https://openrouter.ai/blog/insights/what-is-jev/), the first model of this type,
through OpenRouter. It can also use a decision model on a local Ollama or llama.cpp server.

- Before each message, the classifier selects the skill that fits the message. It also
  selects the model and the effort that the work needs.
- Before each tool call, the classifier checks the call against three rules:
  - Files change only in your repository and your knowledge base.
  - Nothing remote changes.
  - The agent does not read secrets or send them anywhere.

If the classifier fails or is slow, the tool call runs. Thus, the tool-call check is only a
second line of defence.

### Code access by symbol

joe works through [Serena](https://github.com/oraios/serena), which supports more than 40
languages. Serena uses language servers to find a function, its body or its references. It
does not read full files, so joe uses less context and makes more precise changes. joe can
read your other repositories, but it changes only the repository that it started in.

### Profiles for each situation

A profile is one JSON file that holds the models, the knowledge base, the MCP servers and
the classifier. Keep one profile for each situation. For example, `joe work` can use the company
knowledge base and a frontier model, and `joe local` can use Ollama or llama.cpp with no
cloud model.

joe supports OpenRouter, Anthropic, Ollama and llama.cpp. You name three models, and joe
selects one for each message from the difficulty of the work. With Anthropic and OpenRouter,
joe caches the prompt between calls. The line below each reply shows how much of the prompt
came from the cache.

joe also reads the `CLAUDE.md` or `AGENTS.md` files that you already keep, and it can save
and resume sessions.

---

## Is joe for you?

**Yes, if you:**

- want to agree on the design before joe writes code
- want to approve each change, one decision at a time
- work across many services and want the agent to remember how they connect
- prefer a fixed and predictable process to a process with many settings

**No, if you:**

- want an agent that adapts to the way you work
- want a general-purpose assistant or a replacement for Claude Code
- want to vibe code the application
- want quick changes without a conversation first

---

## Quickstart

You need `git`, [uv](https://github.com/astral-sh/uv) (`uvx` on `PATH`) and an API key. A
local Ollama or llama.cpp server needs no API key.

1. Download the archive for your system from [Releases](https://github.com/jjmrocha/joe/releases).
2. Put `joe` on your `PATH`.
3. Go to a repository and run `joe`.

The first run asks some questions and writes your profile to `~/.config/joe/`. Then it
clones the skills and opens the chat (see the [manual](docs/manual.md#install-and-first-run)).

---

## Learn more

The [manual](docs/manual.md) tells you about everyday use, the workflow, the knowledge base,
the guard, the configuration and troubleshooting.

joe itself is small. It contains the prompt, the configuration and the code that connects
the parts. It uses these projects:

- [ai-toolkit](https://github.com/jjmrocha/ai-toolkit) for the agent loop, the LLM clients
  and the tools
- [ai-chat](https://github.com/jjmrocha/ai-chat) for the terminal UI and the commands
- [coding-skills](https://github.com/jjmrocha/coding-skills) for the skills

---

[MIT](LICENSE) © 2026 Joaquim Rocha
