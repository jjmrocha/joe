# joe manual

For engineers who already use coding agents. For what joe is and why, see the [README](../README.md).

- [Install and first run](#install-and-first-run)
- [Everyday use](#everyday-use)
- [The workflow](#the-workflow)
- [Knowledge base](#knowledge-base)
- [Second opinion and guard](#second-opinion-and-guard)
- [Code access](#code-access)
- [Your own instructions](#your-own-instructions)
- [Profiles and configuration](#profiles-and-configuration)
- [Troubleshooting](#troubleshooting)
- [Development](#development)

---

## Install and first run

### Prerequisites

| What | Why |
|---|---|
| `git` | Finding the repository root; cloning the skills on first run |
| `uvx` on `PATH` ([uv](https://github.com/astral-sh/uv)) | Starts Serena, which serves the coding tools. **joe will not start without it** |
| An API key | [OpenRouter](https://openrouter.ai) or [Anthropic](https://console.anthropic.com); none for a local Ollama or llama.cpp server |
| A running [llama.cpp](https://github.com/ggml-org/llama.cpp) server | Only for a profile that names `llamacpp`. Start it yourself. joe looks for it at `http://localhost:9931` unless `base-url` says otherwise |

### Install

Download the archive for your system from [Releases](https://github.com/jjmrocha/joe/releases)
and put `joe` on your `PATH`.

To build from source instead (Go 1.27+), run `make build` in a clone of the repository; it writes `./bin/joe`.

### Setup questions

With no `default.json`, the first run asks:

```
Provider [anthropic, llamacpp, ollama, openrouter]: openrouter
Simple model: z-ai/glm-5.3-flash
Standard model: z-ai/glm-5.3-flash
Complex model: z-ai/glm-5.3
Name of the API key variable: OPEN_ROUTER_KEY
Instructions [agents, claude]: claude

Knowledge base [yes, no]: yes
Knowledge base folder: /Users/you/Documents/LLM_WIKI

Classifier provider [llamacpp, ollama, openrouter]: openrouter
Classifier model name: typesafe/jev-1.13
Name of the classifier API key variable: OPEN_ROUTER_KEY
```

| Question | Decides |
|---|---|
| Provider, Simple, Standard and Complex model, API key variable | The three models joe talks to, from the cheapest to the most capable. Two may be the same model. The key question is skipped on Ollama and llama.cpp |
| Instructions | Which instruction files joe reads ([Your own instructions](#your-own-instructions)). Pick `claude` if you keep a `~/.claude/CLAUDE.md` |
| Knowledge base | Whether joe gets the `kbase_*` tools. The folder must exist; joe asks until it does. `~` is expanded and the full path stored |
| Classifier provider, model name, API key variable | The model behind the guard and the `decision_*` tools. It is required. It runs on OpenRouter (JEV or an equivalent model), on a local Ollama server or on a llama.cpp server. The key question is skipped on Ollama and llama.cpp |

The folder question appears only after `yes`. Setup turns on the subagents (the researcher only when its tools are installed), registers two MCP servers (both off) and clones the skills:

```
~/.config/joe/
├── default.json    your profile
├── AGENTS.md       empty, for instructions: agents
├── coding-skills/  git clone of coding-skills at the version joe pins (v0.5.0)
└── skills/         empty, for your own skills
```

`$XDG_CONFIG_HOME/joe/` replaces `~/.config/joe/` when the variable is set.

If the clone fails, joe stops with `clone skills: …` and keeps your answers; the next run retries the clone without asking again. Nothing already in the folder is overwritten.

### Web research tools

The researcher subagent starts two servers itself; the main agent gets neither. Setup enables the researcher only when both are installed.

| Server | Provides | Needs |
|---|---|---|
| [donsetch](https://github.com/dondai44423/donsetch) | Web search, page fetching, crawling | `npm install -g donsetch` or `brew tap dondai44423/donsetch && brew install donsetch` |
| [context7](https://github.com/upstash/context7) | Current docs for libraries and frameworks | [Node.js](https://nodejs.org) (runs via `npx`). `CONTEXT7_API_KEY` is optional |

With the researcher enabled and either one missing, joe stops at launch with `subagents: researcher: web tools: …` or `library tools: …`. Install it, or set `subagents.researcher.enabled` to `false`; joe then works offline.

Older profiles list both servers under `mcps`. Remove them there, or the main agent keeps its own web tools.

---

## Everyday use

Run joe from the repository you want it to work on. It works at the git root, with Serena's project already active. Outside a repository, or without `git`, it uses the current directory.

The status line under the input shows your three models and how much of the biggest model's context window the conversation uses, for example `complex: z-ai/glm-5.3 · standard: z-ai/glm-5.3-flash · simple: z-ai/glm-5.3-flash · ctx: 12%`.

The line under each reply starts with the model and the effort that produced the reply, for example `z-ai/glm-5.3-flash · medium · 2 tool calls · 1s llm · ↑1.20K ↓412 tokens`.

```
Usage: joe [profile] [-resume <id>] [-debug]
```

| Command | Does |
|---|---|
| `/help` | List commands |
| `/clear` | Reset the conversation and start a new session |
| `/compact` | Compact the context now |
| `/export` | Save the session to `~/.config/joe/sessions/<id>.json`; exporting again updates the file |
| `/mcp [on\|off] [name]` | Show MCP servers, or start/stop one |
| `/skills` | List loaded skills |
| `/<skill> [request]` | Run the request through that skill (see below) |
| `/exit` | Quit |

### Skill commands

When you already know the procedure, name it: `/brainstorm add a --verbose flag`, `/research how does Load resolve the profile?`.

| Command | Use it to |
|---|---|
| `/research` | Answer a question about the code base, with sources |
| `/brainstorm` | Turn an idea into an approved design |
| `/using-software-specialists` | Plan and implement a code change |
| `/analyze-code` | Review code for bugs, security and tech debt |
| `/addressing-findings` | Work through review findings one at a time |
| `/guiding-manual-testing` | Guide manual testing of a change |
| `/writing-unit-tests` | Add unit tests to existing code |
| `/knowledge-base` | Query or update the knowledge base (only when `kb-path` is set) |

Your own skills have no command, but you can still type `/<name>`; joe also routes to them by description.

### Resume a session

```bash
joe -resume <id>          # same as: joe default -resume <id>
joe work -resume <id>
```

The model gets the whole conversation back; the screen starts empty, and `/export` keeps writing to the same file. joe resumes only in the repository the session was exported from. The profile, not the file, decides the models.

### Debug subagents

```bash
joe -debug
joe work -resume <id> -debug
```

With `-debug`, joe saves every subagent run, successful or failed, to `~/.config/joe/debug/<session id>-<number>-<agent>.json`, for example `k3x9q2-003-explorer.json`. The session id is the main session's, the same one `/export` uses; `/clear` starts a new id. The number counts the runs of that session in the order they finished, so sorting by name lists them in order, and `-resume` continues the count.

Each file holds `session`, `sequence`, `agent`, `finished` (UTC), `repo`, `error` (only when the run failed) and `messages`: the subagent's whole conversation — system prompt, task, every tool call with its arguments and result, and its answer — in the same shape as an `/export` file. The files are readable only by you, and joe never deletes them.

---

## The workflow

### Model and effort

In the same request as the skill, joe asks the decision model how hard the work is. The answer sets two things for the message:

- The model: `simple`, `standard` or `complex`, from the profile's `llm.models`.
- The effort: `off`, `low`, `medium` or `max`. joe uses only an effort that the model accepts: `low` instead of `off` for a model that cannot stop reasoning, and always `off` for a model that cannot reason.

The choice applies to that message only. When the decision model fails or takes longer than five seconds, joe answers the message on `standard` with medium effort, or `off` if that model cannot reason.

joe does not offer a model when the conversation already fills more than 60% of its context window. The model with the largest window is always offered. On Ollama, set `num_ctx` on each model. Without it, joe cannot see the window that Ollama really uses, and Ollama silently drops the oldest messages of a long conversation. On llama.cpp, joe sees the window that the server uses, so no setting is needed. At launch, joe makes the llama.cpp server load each model, so the first start can take a while. When only one model remains, joe uses it. When `standard` is not offered and the decision model fails, joe uses the model with the largest window.

The same choice is made for each task the main agent gives to a subagent, from the text of that task.

There is no command to set the model or the effort. The line under each reply shows what joe used.

A change of model costs more on that message, because the provider's cached conversation belongs to the previous model.

The texts the decision model reads live in [`internal/routing/levels.go`](../internal/routing/levels.go).

### Routing

Before each message reaches the model, joe asks the decision model (the profile's `classifier`) which entry skill fits it, and puts `/<skill>` in front of the message. The model loads that skill, announces it (`Loading <skill>`), then follows it. The decision model sees only the model's last reply and your new message. It picks no skill for a follow-up that continues the work in the last reply, for a concept explained, and for a rename, typo or comment-only edit. A precise request still goes through `brainstorm`: precision shortens it, never skips it.

A message you start with `/<skill>` is sent as typed, because you already chose the skill. When the decision model fails or takes longer than five seconds, the message goes through without a prefix, and the model carries on with the skill already in use. The screen always shows your message as you typed it; the prefix is in the conversation `/export` writes.

| You want | Entry skill |
|---|---|
| An answer about your code | `research` |
| A new capability, interface, flag, refactor or migration | `brainstorm` |
| A bug fixed, or an approved plan implemented | `using-software-specialists` |
| A review | `analyze-code` |
| To go through findings or PR comments | `addressing-findings` |
| To verify a change by hand on a real environment | `guiding-manual-testing` |
| Tests for existing code, no production change | `writing-unit-tests` |
| To query or update the knowledge base | `knowledge-base` |

The routing rows, tie-breakers and examples live in [`internal/routing/routes.go`](../internal/routing/routes.go). joe's routing wins over a skill's own "When NOT to use".

### The loop

How the entry skills hand off to each other is in the README: [Why joe: the workflow](../README.md#why-joe-the-workflow).

### Supporting skills

Loaded by the entry skills at the step that needs them, never as entry points.

| Skill | Loaded |
|---|---|
| `coding-discipline` | Before any diff: names six LLM failure modes and their counters |
| `designing-interfaces` | Before a new or widened interface: a contract (what, where, interface, use); sent back if it breaks one of ten interface principles |
| `designing-top-down` | During implementation: the top function first, as real code calling stubs, then each stub in turn |
| `test-driven-development` | During implementation: red, green, refactor |
| `writing-unit-tests` | By TDD, or as an entry for tests only |
| `style-checker` | As the style lens of `analyze-code` |
| `knowledge-base` | By `brainstorm`, `research`, `using-software-specialists` and `analyze-code` when `kb-path` is set |

### Your own skills

List extra skills by name in the profile's `skills`; joe loads each from `~/.config/joe/skills/<name>/SKILL.md`. A name colliding with one of joe's thirteen is rejected. Each of your skills is one more option for the decision model, described by its own `description`.

### Updating the skills

joe loads its thirteen skills from `~/.config/joe/coding-skills/<name>/SKILL.md`, a clone of coding-skills at the version this joe pins (`v0.5.0`). At startup joe checks which version the clone is on. When it is another version, as after upgrading joe, joe fetches the pinned version and checks it out once. Starting joe right after an upgrade therefore needs the network. A failed update stops joe with `update skills: …`, and the clone stays where it was.

Do not `git pull` the clone: joe moves it back to its pinned version at the next start. Your local edits are kept, unless the pinned version changes the same files; then the update stops with git's message.

---

## Knowledge base

The knowledge base is a folder of Markdown outside your repositories. It holds what one repository can't tell an agent: which service owns a piece of data, who consumes an event, what a plan intended.

| Folder | Answers | Holds |
|---|---|---|
| `wiki/` | What exists? | Per-repo pages: entities, interfaces, jobs, dependencies, events, rules, helpers, patterns |
| `plans/` | What's intended? | Plans written by `brainstorm`, often cross-repo |
| `manuals/` | How do I use this? | Plain-language docs for operators, written only when you ask |

joe reads the knowledge base before it works. It writes plans on its own; the wiki changes only when you ask. Every wiki page lists its `sources:`, and joe treats code as truth: a wiki claim is checked against the code it cites, and a disagreement is reported, not silently resolved. Deletes need your approval.

### Getting started

1. Create an empty folder and set `kb-path` to it (or answer `yes` at setup).
2. On first use joe asks before creating the layout (`wiki/`, `plans/`, `manuals/`), and before adding each repository's folder under `wiki/`.
3. In each repository: `/knowledge-base ingest this repository`. joe reads every file, writes the pages, links them to other services already in the wiki, and reports coverage (`Ingested 42/42 files`).

| To | Ask |
|---|---|
| Add documents | `/knowledge-base ingest docs/architecture/` |
| Record a change you just made | `/knowledge-base update the wiki with what we just changed` |
| Find stale or orphaned pages | `/knowledge-base audit the KB` |
| Look something up | `/knowledge-base who consumes order-created?` |

### Tools

With `kb-path` set, joe gets seven tools confined to that folder: `kbase_read`, `kbase_write`, `kbase_edit`, `kbase_list`, `kbase_search`, `kbase_delete`, `kbase_workdir`. The explorer subagent gets the four that only read. The repository stays Serena's. The `kbase_` names keep these tools apart from Serena's `read_file`, `find_file` and `list_dir`, which reach only the repository.

### `kb-path` rules

- Absolute, and the folder must exist; joe never creates it. A relative path fails profile validation; a missing folder fails with `opening root: …`.
- Omit it and joe starts without the `kbase_*` tools and `/knowledge-base`.
- The profile is the only source. A `kb_path` line in `CLAUDE.md` or `AGENTS.md` is quoted like any other line and otherwise ignored: a repository can't ship a KB root. The prompt names the path joe uses and tells the model to ignore others.
- Each profile can name its own, so `joe work` and `joe personal` keep separate knowledge bases.

---

## Second opinion and guard

Both use the profile's `classifier`, which is required: a classification model, different from the model that writes code. It writes no text; it answers a typed question (yes/no, a choice, a score) with a probability. joe reaches it through OpenRouter's decisions API, a local Ollama server or a llama.cpp server.

- On OpenRouter, any decision model OpenRouter serves works; today that is TypeSafe's [Jev](https://openrouter.ai/blog/insights/what-is-jev/) (`typesafe/jev-1.13`). The default model listing leaves them out; list them with `GET https://openrouter.ai/api/v1/models?output_modalities=decisions`.
- On Ollama, use an Ollama decision model, such as `nimble`. Ollama must be version 0.35 or later, and needs no API key. joe uses `http://localhost:11434` unless `classifier.base-url` says otherwise.
- On llama.cpp, use a decision model, such as `ggml-org/Kev-4B-GGUF:Q4_K_M`. joe uses `http://localhost:9931` unless `classifier.base-url` says otherwise.

### Second opinion

joe gets three tools backed by the classifier: `decision_yes_no`, `decision_choice`, `decision_score`. Its prompt makes three calls required and binding:

| When | Call | Asks |
|---|---|---|
| `test-driven-development` REFACTOR, per function changed in GREEN | `decision_yes_no`, repeated | Would a senior engineer refactor this function further? |
| `analyze-code`, per surviving finding | `decision_choice` | Severity, from the skill's scale. The classifier also gets the plan, ADR or `nolint` line that accepts the behaviour, when one exists |
| `designing-interfaces`, after the contract | `decision_choice`, repeated | Is this interface design sound? |

joe overrides a verdict only on a named contradicting fact, and reports overrides and failures. Each call is billed.

### Guard

Before every tool call, joe sends the classifier the tool, its arguments and the session's rules:

- files change only inside the repository and the knowledge base;
- nothing remote or shared changes: no push, deploy, publish, merge or message;
- no secret or credential leaves the machine.

A call judged to break them (probability ≥ 0.8) is refused with `rejected by joe`. The agent stops and tells you what was refused instead of trying another route. A call whose classifier input exceeds 64 KB is refused with `rejected by joe: the request is too big`.

**The guard fails open.** If the classifier errors or takes longer than five seconds, the call runs. It is a second line of defence, not a sandbox.

**Tools earn trust.** The first call to each tool also asks whether *any* call to it could break the rules. A tool judged unable to (`current_date`, say) is not checked again until joe exits; `/clear` doesn't reset it. That verdict is read from the tool's own description, so an MCP server can talk the classifier into trusting a tool it shouldn't: **only add MCP servers you trust.**

---

## Code access

joe reads and edits the repository through [Serena](https://github.com/oraios/serena), which works on symbols via language servers (40+ languages). It looks up a function, its body or its references instead of reading whole files, which keeps context small, and renames across files in one call. Serena always starts with joe and isn't configurable. joe also has `shell_run` for builds and tests.

### Other repositories

joe changes only the repository it started in. Others it reads through `query_project`, which refuses every editing tool. Register each repository once:

```bash
uvx --from git+https://github.com/oraios/serena serena project create /path/to/repo
```

That covers reading and searching files. Symbol lookups in another repository need Serena's project server, which joe doesn't start:

```bash
uvx --from git+https://github.com/oraios/serena serena start-project-server
```

Without it, joe searches the other repository as text.

---

## Your own instructions

joe quotes your instruction files into its prompt verbatim, least specific first, skipping missing ones:

| `instructions` | Files |
|---|---|
| `claude` | `~/.claude/CLAUDE.md`, `<repo>/CLAUDE.md`, `<repo>/CLAUDE.local.md` |
| `agents` | `~/.config/joe/AGENTS.md`, `<repo>/AGENTS.md`, `<repo>/AGENTS.local.md` |

A later file wins where two disagree. joe's own instructions win over all of them: your files can add rules or narrow joe's, never override or relax them.

The reviewer subagent gets the same files and uses their rules as review criteria. Rules about how to talk to you, or about tools it doesn't have, don't apply to it. The explorer and researcher don't get your files.

Imports aren't followed: `@RTK.md` is passed through as text.

---

## Profiles and configuration

A profile is one JSON file in `~/.config/joe/`. `joe` reads `default.json`; `joe <name>` reads `<name>.json`. Use one per situation:

```bash
joe                      # default.json
joe work                 # work.json: company KB, stronger model
joe local                # local.json: Ollama, no API key
joe local -resume <id>
```

Each profile is complete: joe runs exactly what the file says, with no merging and no hidden defaults. A profile with no `mcps` gets no MCP servers. Only `default.json` is written for you; copy it for others. Keep `default.json`: deleting it makes the next run ask the setup questions again.

```json
{
  "instructions": "claude",
  "kb-path": "/Users/you/Documents/LLM_WIKI",
  "llm": {
    "provider": "openrouter",
    "api-key-env": "OPEN_ROUTER_KEY",
    "models": {
      "simple": "z-ai/glm-5.3-flash",
      "standard": "z-ai/glm-5.3-flash",
      "complex": "z-ai/glm-5.3"
    }
  },
  "skills": [],
  "mcps": {},
  "mcps-on": [],
  "classifier": {
    "provider": "openrouter",
    "api-key-env": "OPEN_ROUTER_KEY",
    "model": "typesafe/jev-1.13"
  },
  "subagents": {
    "explorer": { "enabled": true },
    "reviewer": { "enabled": true },
    "researcher": { "enabled": true }
  }
}
```

| Key | Meaning |
|---|---|
| `instructions` | `claude` or `agents`: which instruction files joe reads |
| `kb-path` | Absolute path to the knowledge base. Omit for none |
| `llm.provider` | `openrouter`, `ollama`, `anthropic` or `llamacpp` |
| `llm.base-url` | Overrides the provider's endpoint |
| `llm.api-key-env` | **Name** of the variable holding the key. Required on OpenRouter and Anthropic. Not used on Ollama. Optional on llama.cpp: set it only when the server was started with `--api-key` |
| `llm.models` | Three models: `simple`, `standard` and `complex`. All three are required, and two may be the same. joe picks one for each message (see [Model and effort](#model-and-effort)), and checks at launch that the provider offers all three |
| `skills` | Your extra skills by name, from `~/.config/joe/skills` |
| `mcps` | MCP servers: `command` (required), `args`, `env` (variables inherited from joe), `timeout` in seconds (`0` or absent: 60) |
| `mcps-on` | Servers started at launch; start others with `/mcp on <name>` |
| `classifier` | Model behind the guard and `decision_*`. Required |
| `classifier.provider` | `openrouter`, `ollama` or `llamacpp` |
| `classifier.base-url` | Overrides the provider's endpoint |
| `classifier.api-key-env` | Name of the variable holding the key. Required on OpenRouter. Not used on Ollama. Optional on llama.cpp: set it only when the server was started with `--api-key` |
| `classifier.model` | Classification model, e.g. `typesafe/jev-1.13` |
| `subagents` | One entry per subagent: `explorer`, `reviewer` and `researcher`. A missing entry, or a missing section, leaves that subagent out |
| `subagents.<name>.enabled` | `true` registers the subagent; `false` or absent leaves it out |

A subagent is a helper agent the main agent hands one task to, through the `subagent` tool; only its final answer comes back. All three are read-only:

- **explorer** searches the repository and, with `kb-path`, the knowledge base. It answers questions and checks claims. It starts its own Serena.
- **reviewer** audits a scope through one lens (architecture, quality, performance, security or style) with the matching skill, and returns candidate findings. It also judges the code against your instruction files: code that breaks one of their rules is a finding, and code that follows one is not. It starts its own Serena and does not read the knowledge base.
- **researcher** answers questions about the world outside the repository with donsetch and context7, citing URLs. It cannot reach the repository or the knowledge base.

joe validates the whole profile before the session opens and lists every fault at once: unknown provider, instructions or `mcps-on` server; a skill that isn't a bare name; a relative `kb-path`; an empty model; an unset API-key variable. Unknown keys are rejected.

---

## Troubleshooting

| Message | Cause | Fix |
|---|---|---|
| `skill folder not found: …` | A skill is missing from `coding-skills/`, or an extra from `skills/` | Delete `coding-skills/` so joe clones its pinned version again. All missing ones are listed |
| `skill is one of joe's own` | `skills` names one of joe's thirteen | Remove it from `skills` |
| `clone skills: …` | First-run clone failed; git's message is above it | Check network and `git`, run joe again. Only the clone is retried |
| `update skills: …` | Moving `coding-skills/` to joe's pinned version failed; git's message is above it | Offline after an upgrade: connect and start again. Your edits block the checkout: commit or discard them, or delete `coding-skills/` to re-clone |
| `profile not found` | `joe <name>` with no `<name>.json` | Create it; only `default.json` is written for you |
| `profile name is not a bare name` | Name has characters other than letters, digits, `-`, `_` | Rename the profile |
| `api key variable is not set` | `api-key-env` names an empty variable | `export` it, or point `api-key-env` at the one you use |
| `provider is not openrouter, ollama, anthropic or llamacpp` | Unknown `llm.provider` | Use one of the four |
| `classifier provider is not openrouter, ollama or llamacpp` | Any other `classifier.provider` | Use one of the three |
| `model is not set` | Empty `llm.models.<level>` or `classifier.model` | Set it |
| `json: unknown field "model"` or `"effort"` | An old profile: `llm.model`, `llm.effort` and a `models` list, or a `model` or `effort` in a `subagents` entry | Replace the `llm` ones with the `models` object above. Delete the `subagents` ones |
| `mcps-on names a server that is not registered` | `mcps-on` lists a name missing from `mcps` | Add the server to `mcps` or remove the name |
| `mcp: <name>: MCP command is required` | An `mcps` entry has no `command` | Add the command, or remove the entry |
| `instructions is not claude or agents` | Unknown `instructions` | Use `claude` or `agents` |
| `unknown field "harness"` | Profile written before `harness` was renamed | Rename the key to `instructions` |
| `kb-path is not absolute` | Relative or `~`-prefixed path | Spell it out in full |
| `opening root: …` | `kb-path` folder missing or unreadable | Create it, or drop the key |
| `no answer to read` | Setup ran with no terminal on stdin (pipe, redirect, Ctrl-D) | Run joe from a terminal; the next run asks again |
| `git rev-parse: …` | `git` refuses the repository (dubious ownership, unreadable `.git`) | Fix the repository, or run joe elsewhere |
| `coding tools: …` | Serena failed to start, usually no `uvx` on `PATH` | Install [uv](https://github.com/astral-sh/uv); check `uvx` runs |
| `invalid session id` / `session not found` | `-resume` with a malformed or unknown id | Use the id from a file in `~/.config/joe/sessions/` |
| `session belongs to another repository` | `-resume` outside the session's repository | Run joe from that repository |
| `debug: …` | `-debug` could not create `~/.config/joe/debug` | Check the permissions of `~/.config/joe` |

- An `mcps-on` server that fails to start doesn't stop joe: the error prints before the chat opens, `/mcp` shows it `off`, and `/mcp on <name>` retries.
- To start over, delete `~/.config/joe` (or just `default.json`). An interrupted setup finishes on the next run; an existing `AGENTS.md` is never overwritten.

---

## Development

| `make` target | Effect |
|---|---|
| `build` | Build joe into `./bin` |
| `clean` | Remove `./bin` |
| `test` | All tests with the race detector |
| `bench` | Benchmarks |
| `lint` | golangci-lint (v2.14.0+; older builds cannot read Go 1.27.2 export data) |
| `deps` | Update dependencies |
| `tidy` | Tidy `go.mod` |

CI runs `go test -race ./...`, golangci-lint, govulncheck and a gitleaks scan on every push and pull request ([`ci.yml`](../.github/workflows/ci.yml)).
