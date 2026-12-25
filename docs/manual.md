# joe manual

This manual is for engineers who already use coding agents. The [README](../README.md) tells you what joe is and why it exists.

- [Install and first run](#install-and-first-run)
- [Everyday use](#everyday-use)
- [The workflow](#the-workflow)
- [Knowledge base](#knowledge-base)
- [Classifier and guard](#classifier-and-guard)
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
| `git` | joe uses `git` to find the repository root. On the first run, setup uses it to clone the skills |
| `uvx` on `PATH` ([uv](https://github.com/astral-sh/uv)) | `uvx` starts Serena, which supplies the coding tools. joe does not start without `uvx` |
| An API key | You need a key from [OpenRouter](https://openrouter.ai) or [Anthropic](https://console.anthropic.com). A local Ollama or llama.cpp server needs no key |
| A running [llama.cpp](https://github.com/ggml-org/llama.cpp) server | You need it only for a profile that names `llamacpp`. You must start the server yourself. joe uses `http://localhost:9931` unless `base-url` gives a different address |

### Install

Download the archive for your system from [Releases](https://github.com/jjmrocha/joe/releases).
Put `joe` on your `PATH`.

To build from source, you need Go 1.27 or later. In a clone of the repository, run `make build`. The command writes the binary to `./bin/joe`.

### Setup questions

If `default.json` does not exist, the first run asks these questions:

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
| Provider, Simple, Standard and Complex model, API key variable | The three models that joe uses, from the least expensive to the most capable. Two of them can be the same model. On Ollama and llama.cpp, setup does not ask for the key |
| Instructions | The instruction files that joe reads (see [Your own instructions](#your-own-instructions)). If you keep a `~/.claude/CLAUDE.md`, select `claude` |
| Knowledge base | Whether joe gets the `kbase_*` tools. Setup asks for the folder only after `yes`. The folder must exist, and setup asks again until it does. Setup expands `~` and stores the full path |
| Classifier provider, model name, API key variable | The model that runs the guard and selects the skill, model and effort for each message. It is required. It runs on OpenRouter (Jev or an equivalent model), on a local Ollama server or on a llama.cpp server. On Ollama and llama.cpp, setup does not ask for the key |

After the questions, setup does these steps:

- It enables the explorer and reviewer subagents. It enables the researcher only if `donsetch` and `npx` are on `PATH`.
- It writes an empty `mcps` object, so the profile has no MCP servers.
- It clones the skills.

```
~/.config/joe/
├── default.json    your profile
├── AGENTS.md       empty, for instructions: agents
├── coding-skills/  git clone of coding-skills at the version joe pins (v0.6.0)
└── skills/         empty, for your own skills
```

If `XDG_CONFIG_HOME` is set, joe uses `$XDG_CONFIG_HOME/joe/` instead of `~/.config/joe/`.

If the clone fails, joe stops with `clone skills: …` and keeps your answers. The next run tries the clone again and does not ask the questions again. Setup does not overwrite a file that is already in the folder.

### Web research tools

The researcher subagent starts two servers itself, and the main agent gets neither of them. Setup enables the researcher only when both are installed.

| Server | Provides | Needs |
|---|---|---|
| [donsetch](https://github.com/dondai44423/donsetch) | Web search, page fetch and crawl | `npm install -g donsetch` or `brew tap dondai44423/donsetch && brew install donsetch` |
| [context7](https://github.com/upstash/context7) | Current documentation for libraries and frameworks | [Node.js](https://nodejs.org), because joe starts context7 with `npx`. `CONTEXT7_API_KEY` is optional |

If the researcher is enabled and one of the two is missing, joe stops at launch. The message is `subagents: researcher: web tools: …` or `library tools: …`. Install the missing tool, or set `subagents.researcher.enabled` to `false`. Without the researcher, joe has no web tools.

Older profiles list both servers under `mcps`. If your profile does this, remove the two servers from `mcps`. If you keep them there, the main agent keeps its own web tools.

---

## Everyday use

Run joe from the repository that you want it to work on. joe works at the git root, and Serena's project is already active. Outside a repository, or without `git`, joe uses the current directory.

The status line below the input shows the profile in use, the name of the folder joe works in, and its git branch. A `*` after the branch means that the folder has changes that are not committed, new files included. It also shows how much of the context window of the largest model the conversation uses. For example: `profile: default · joe (main*) · ctx: 12% · sub-agents: 0`. joe reads the branch and the changes again every 3 seconds. Outside a git repository, the status line shows no branch. The line ends with the number of subagents that are running. While they run, it also shows the tokens that they use, for example `sub-agents: 2 (90.12K tokens)`. If the profile enables no subagent, the line leaves this part out. If the classifier fails, the line ends with the number of failed requests, for example `classifier failures: 3` (see [Guard](#guard)).

The line below each reply starts with the model and the effort that joe used for that reply. For example: `z-ai/glm-5.3-flash · medium · 2 tool calls · 1s llm · ↑1.20K ↓412 tokens`.

```
Usage: joe [profile] [-resume <id>] [-debug]
```

| Command | Does |
|---|---|
| `/help` | Shows the commands |
| `/clear` | Clears the conversation and starts a new session |
| `/compact` | Compacts the context immediately |
| `/export` | Saves the session to `~/.config/joe/sessions/<id>.json`. A second export updates the same file |
| `/mcp [on\|off] [name]` | Shows the MCP servers, or starts or stops one server |
| `/skills` | Shows the loaded skills |
| `/<skill> [request]` | Sends the request through that skill (see below) |
| `/exit` | Stops joe |

### Skill commands

If you already know the procedure, type its name before the request. For example: `/brainstorm add a --verbose flag` or `/research how does Load resolve the profile?`.

| Command | Use it to |
|---|---|
| `/research` | Answer a question about the code base, with sources |
| `/brainstorm` | Turn an idea into an approved design |
| `/using-software-specialists` | Plan and implement a code change |
| `/analyze-code` | Review code for bugs, security and tech debt |
| `/addressing-findings` | Work through review findings one at a time |
| `/guiding-manual-testing` | Guide manual testing of a change |
| `/writing-unit-tests` | Add unit tests to existing code |
| `/knowledge-base` | Query or update the knowledge base. This command is available only when `kb-path` is set |

Your own skills have no command. You can still type `/<name>` for them, and joe also selects them by their description.

### Resume a session

```bash
joe -resume <id>          # same as: joe default -resume <id>
joe work -resume <id>
```

The model gets the full conversation back, but the screen starts empty. `/export` continues to write to the same file. joe resumes a session only in the repository that you exported it from. The profile that you start decides the models, and the session file does not change them.

### Debug subagents

```bash
joe -debug
joe work -resume <id> -debug
```

With `-debug`, joe saves each subagent run to `~/.config/joe/debug/<session id>-<number>-<agent>.json`. It saves the failed runs too. An example file name is `k3x9q2-003-explorer.json`.

The session id is the id of the main session, which is also the id that `/export` uses. `/clear` starts a new id. The number counts the runs of the session in the order that they finished. Thus, when you sort the files by name, they are in run order. `-resume` continues the count.

Each file contains the fields `session`, `sequence`, `agent`, `finished` (UTC), `repo`, `error` and `messages`. The `error` field is present only when the run failed. The `messages` field holds the full conversation of the subagent. This includes the system prompt, the task, each tool call with its arguments and result, and the answer. It has the same shape as an `/export` file. Only you can read the files, and joe never deletes them.

---

## The workflow

### Model and effort

In the same request that selects the skill, joe asks the decision model how difficult the work is. The answer sets two things for the message:

- The model: `simple`, `standard` or `complex`, from `llm.models` in the profile.
- The effort: `off`, `low`, `medium` or `max`. joe uses only an effort that the model accepts. If the model does not accept the selected effort, joe uses the next higher effort that it accepts. If the model cannot stop reasoning, joe uses `low` instead of `off`. If the model cannot reason, joe always uses `off`.

The selection applies only to that message. If the decision model fails or takes more than five seconds, joe uses `standard` with `medium` effort. If `standard` cannot reason, the effort is `off`.

joe does not offer a model when the conversation and your new message fill more than 60% of the context window of that model. joe estimates the size of the new message. joe always offers the model with the largest window.

On Ollama, set `num_ctx` on each model. Without it, joe cannot see the window size that Ollama really uses. Ollama then drops the oldest messages of a long conversation and gives no warning.

On llama.cpp, joe sees the window size that the server uses, so you do not need a setting. At launch, joe makes the llama.cpp server load each model, so the first start can be slow.

If only one model remains, joe uses it. If joe does not offer `standard` and the decision model fails, joe uses the model with the largest window.

For each task that the main agent gives to a subagent, joe makes the same selection from the text of that task.

You cannot set the model or the effort with a command. The line below each reply shows what joe used.

A change of model makes that message more expensive, because the provider cached the conversation for the previous model.

The texts that the decision model reads are in [`internal/routing/levels.go`](../internal/routing/levels.go).

### Routing

Before each message goes to the model, joe asks the decision model (the `classifier` in the profile) which entry skill fits the message. joe then puts `/<skill>` before the message. The model loads that skill, announces it (`Loading <skill>`) and follows it.

The decision model sees only the last reply of the model and your new message. It selects no skill for these messages:

- a follow-up that continues the work of the last reply
- a request to explain a concept
- a rename, a typo fix or a change to comments only

A precise request also goes through `brainstorm`, and the brainstorm is then shorter.

If you start a message with `/<skill>`, joe sends it as you typed it, because you already selected the skill. If the decision model fails or takes more than five seconds, the message goes without a prefix. The model then continues with the skill that is already in use. The screen always shows your message as you typed it. The prefix is in the conversation that `/export` writes.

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

The decision model chooses a skill by its name and by the `description` in its `SKILL.md`. The tie-breakers and the examples are in [`internal/routing/routes.go`](../internal/routing/routes.go). joe's routing has priority over the "When NOT to use" section of a skill.

### The loop

The README tells how the entry skills give work to each other: [Why joe: the workflow](../README.md#why-joe-the-workflow).

### Supporting skills

The entry skills load these skills at the step that needs them.

| Skill | Loaded |
|---|---|
| `coding-discipline` | Before each diff. It names six failure modes of LLMs and the counter for each one |
| `designing-interfaces` | Before a new or wider interface. It writes a contract (what, where, interface, use). If the contract breaks one of ten interface principles, the skill sends it back |
| `designing-top-down` | During implementation. It writes the top function first, as real code that calls stubs. Then it writes each stub |
| `writing-unit-tests` | `using-software-specialists` loads it when the code works. `analyze-code` loads it to review the tests that a change adds. It is also the entry skill when you want only tests |
| `style-checker` | `analyze-code` uses it for the style review |
| `knowledge-base` | `brainstorm`, `research`, `using-software-specialists` and `analyze-code` load it when `kb-path` is set |

### Your own skills

To add your own skills, list their names in `skills` in the profile. joe loads each one from `~/.config/joe/skills/<name>/SKILL.md`. joe rejects a name that is the same as one of its twelve skills, and it rejects the name `none`. Each of your skills is one more option for the decision model, and its `description` tells the decision model what it does.

### Skill updates

joe loads its twelve skills from `~/.config/joe/coding-skills/<name>/SKILL.md`. This folder is a clone of coding-skills at the version that joe pins (`v0.6.0`).

At startup, joe checks the version of the clone. If the clone has a different version, for example after you upgrade joe, joe fetches the pinned version and checks it out. Thus, the first start after an upgrade needs the network. If the update fails, joe stops with `update skills: …` and does not change the clone.

Do not run `git pull` in the clone, because joe moves it back to its pinned version at the next start. joe keeps your local changes. If the pinned version changes the same files, the update stops with the message from git.

---

## Knowledge base

The knowledge base is a folder of Markdown files outside your repositories. It holds the information that one repository cannot give to an agent. Examples are the service that owns some data, the consumers of an event and the intention of a plan.

| Folder | Answers | Holds |
|---|---|---|
| `wiki/` | What exists? | Pages for each repository: entities, interfaces, jobs, dependencies, events, rules, helpers, patterns |
| `plans/` | What is intended? | Plans that `brainstorm` writes, often across repositories |
| `manuals/` | How do I use this? | Plain-language documents for operators. joe writes them only when you ask |

joe reads the knowledge base before it starts work. It writes plans when it needs them, but it changes the wiki only when you ask. Each wiki page lists its `sources:`, and joe treats the code as the truth. joe checks a wiki claim against the code that the claim cites. If they do not agree, joe reports the difference to you and lets you decide. joe asks for your approval before it deletes a page.

### Set up the knowledge base

1. Create an empty folder.
2. Set `kb-path` to the folder. If you run setup, answer `yes` to the knowledge base question instead.
3. In each repository, type `/knowledge-base ingest this repository`.

On first use, joe asks before it creates the layout (`wiki/`, `plans/`, `manuals/`). It also asks before it adds a folder for each repository under `wiki/`. joe reads each file, writes the pages and links them to the other services in the wiki. Then it reports the coverage, for example `Ingested 42/42 files`.

| To | Ask |
|---|---|
| Add documents | `/knowledge-base ingest docs/architecture/` |
| Record a change that you just made | `/knowledge-base update the wiki with what we just changed` |
| Find old or orphaned pages | `/knowledge-base audit the KB` |
| Find information | `/knowledge-base who consumes order-created?` |

### Tools

When `kb-path` is set, joe gets seven tools that work only in that folder: `kbase_read`, `kbase_write`, `kbase_edit`, `kbase_list`, `kbase_search`, `kbase_delete` and `kbase_workdir`. The explorer subagent gets the four tools that only read. Serena continues to own the repository. The `kbase_` prefix keeps these tools separate from Serena's `read_file`, `find_file` and `list_dir`, which work only in the repository.

### `kb-path` rules

- The path must be absolute, and the folder must exist. joe never creates the folder. A relative path fails the profile validation. A missing folder fails with `opening root: …`.
- If you omit `kb-path`, joe starts without the `kbase_*` tools and without `/knowledge-base`.
- joe reads the path only from the profile. A `kb_path` line in `CLAUDE.md` or `AGENTS.md` goes into the prompt as a quote, like each other line, and joe ignores it. Thus, a repository cannot supply a knowledge base root. The prompt names the path that joe uses and tells the model to ignore all other paths.
- Each profile can name a different path. Thus, `joe work` and `joe personal` can keep separate knowledge bases.

---

## Classifier and guard

The guard uses the `classifier` from the profile. joe also uses the classifier to select the skill, the model and the effort for each message (see [Routing](#routing) and [Model and effort](#model-and-effort)). The classifier is required.

The classifier is a classification model, and it is separate from the model that writes code. It writes no text. It answers a typed question (yes or no, a choice, a score) with a probability. joe connects to it through the decisions API of OpenRouter, a local Ollama server or a llama.cpp server.

- On OpenRouter, you can use each decision model that OpenRouter serves. At this time, that is TypeSafe's [Jev](https://openrouter.ai/blog/insights/what-is-jev/) (`typesafe/jev-1.13`). The default model list of OpenRouter does not show decision models. To list them, send `GET https://openrouter.ai/api/v1/models?output_modalities=decisions`.
- On Ollama, use an Ollama decision model, for example `nimble`. You need Ollama 0.35 or later, and Ollama needs no API key. joe uses `http://localhost:11434` unless `classifier.base-url` gives a different address.
- On llama.cpp, use a decision model, for example `ggml-org/Kev-4B-GGUF:Q4_K_M`. joe uses `http://localhost:9931` unless `classifier.base-url` gives a different address.

### Guard

Before each tool call, joe sends the tool, its arguments and the session rules to the classifier. The rules are:

- The agent changes files only in the repository and in the knowledge base.
- The agent does not change remote or shared state: no push, deploy, publish, merge or message.
- The agent does not read secrets or credentials, and it does not send them anywhere.

If the classifier gives a probability of 0.8 or more that a call breaks a rule, joe refuses the call with `rejected by joe`. The agent then stops and tells you what joe refused, and it does not try a different route. If the classifier input for a call is more than 64,000 bytes, joe refuses the call with `rejected by joe: the request is too big`.

The guard fails open. If the classifier returns an error or takes more than five seconds, the call runs. Thus, the guard is only a second line of defence. The status line then shows `classifier failures: <number>`. The number counts all failed classifier requests since joe started: tool calls that ran without a check, and messages that joe sent without selecting a skill, a model or an effort.

On the first call to a tool, joe also asks the classifier whether *any* call to that tool can break the rules. If the classifier says no, for example for `current_date`, joe does not check that tool again until joe exits. `/clear` does not reset this. The classifier makes this decision from the description of the tool. Thus, an MCP server can make the classifier trust a tool that is not safe.

**Warning:** Add only MCP servers that you trust.

---

## Code access

joe reads and changes the repository through [Serena](https://github.com/oraios/serena). Serena works on symbols through language servers, for more than 40 languages. It finds a function, its body or its references without reading full files, and this keeps the context small. Serena can also rename a symbol across files in one call. Serena always starts with joe, and you cannot configure it. joe also has `shell_run` for builds and tests.

### Other repositories

joe changes only the repository that it started in. It reads other repositories through `query_project`, which refuses all editing tools. Register each repository once:

```bash
uvx --from git+https://github.com/oraios/serena serena project create /path/to/repo
```

This lets joe read and search the files. For symbol lookups in a different repository, joe needs Serena's project server, and joe does not start it. To start the project server, run:

```bash
uvx --from git+https://github.com/oraios/serena serena start-project-server
```

Without the project server, joe searches the other repository as text.

---

## Your own instructions

joe copies your instruction files into its prompt without changes. It reads them from the least specific to the most specific, and it skips the files that do not exist:

| `instructions` | Files |
|---|---|
| `claude` | `~/.claude/CLAUDE.md`, `<repo>/CLAUDE.md`, `<repo>/CLAUDE.local.md` |
| `agents` | `~/.config/joe/AGENTS.md`, `<repo>/AGENTS.md`, `<repo>/AGENTS.local.md` |

If two files do not agree, the later file has priority. joe's own instructions have priority over all of them. Your files can add rules or make joe's rules stricter, but they cannot override or relax joe's rules.

The reviewer subagent gets only the repository's files: `<repo>/CLAUDE.md` and `<repo>/CLAUDE.local.md`, or `<repo>/AGENTS.md` and `<repo>/AGENTS.local.md`. It does not get your user-level file. It uses the rules in those files as review criteria. It ignores rules about how to talk to you and rules about tools that it does not have. The explorer and the researcher do not get your files.

joe does not follow imports. For example, it passes `@RTK.md` to the model as text.

---

## Profiles and configuration

A profile is one JSON file in `~/.config/joe/`. `joe` reads `default.json`, and `joe <name>` reads `<name>.json`. Use one profile for each situation:

```bash
joe                      # default.json
joe work                 # work.json: company KB, stronger model
joe local                # local.json: Ollama, no API key
joe local -resume <id>
```

Each profile is complete. joe does what the file says, and it does not merge files or add hidden default values. A profile with no `mcps` gets no MCP servers. Setup writes only `default.json`. To make other profiles, copy it. Do not delete `default.json`, because the next run then asks the setup questions again.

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
| `instructions` | `claude` or `agents`. It sets the instruction files that joe reads |
| `kb-path` | The absolute path to the knowledge base. If you have no knowledge base, omit it |
| `llm.provider` | `openrouter`, `ollama`, `anthropic` or `llamacpp` |
| `llm.base-url` | Replaces the default endpoint of the provider |
| `llm.api-key-env` | The **name** of the variable that holds the key. Required on OpenRouter and Anthropic. Not used on Ollama. Optional on llama.cpp: set it only if you started the server with `--api-key` |
| `llm.models` | Three models: `simple`, `standard` and `complex`. All three are required, and two can be the same. joe selects one for each message (see [Model and effort](#model-and-effort)). At launch, joe checks that the provider has all three |
| `skills` | The names of your extra skills, from `~/.config/joe/skills` |
| `mcps` | MCP servers. Each server has `command` (required), `args`, `env` and `timeout`. `env` lists the names of the variables that the server gets from joe's environment. `timeout` is in seconds, and `0` or no value means 60 |
| `mcps-on` | The servers that start at launch. To start a different server, use `/mcp on <name>` |
| `classifier` | The model that runs the guard and selects the skill, model and effort for each message. Required |
| `classifier.provider` | `openrouter`, `ollama` or `llamacpp` |
| `classifier.base-url` | Replaces the default endpoint of the provider |
| `classifier.api-key-env` | The name of the variable that holds the key. Required on OpenRouter. Not used on Ollama. Optional on llama.cpp: set it only if you started the server with `--api-key` |
| `classifier.model` | The classification model, for example `typesafe/jev-1.13` |
| `subagents` | One entry for each subagent: `explorer`, `reviewer` and `researcher`. If an entry or the full section is missing, joe does not register that subagent |
| `subagents.<name>.enabled` | `true` registers the subagent. `false` or no value leaves it out |

A subagent is a helper agent. The main agent gives it one task through the `subagent` tool, and only its final answer comes back. All three subagents only read:

- `explorer` searches the repository and, if `kb-path` is set, the knowledge base. It answers questions and checks claims. It starts its own Serena.
- `reviewer` audits a scope through one lens (architecture, quality, performance, security or style) with the matching skill, and it returns candidate findings. It also checks the code against your instruction files. Code that breaks one of their rules is a finding, and code that follows them is not. It starts its own Serena and does not read the knowledge base.
- `researcher` answers questions about the world outside the repository. It uses donsetch and context7, and it cites URLs. It cannot get to the repository or the knowledge base.

joe validates the full profile before the session opens, and it shows all faults together. It checks for these faults:

- an unknown provider, `instructions` value or `mcps-on` server
- a skill that is not a bare name
- a relative `kb-path`
- an empty model
- an API key variable that is not set
- an unknown key

---

## Troubleshooting

| Message | Cause | Fix |
|---|---|---|
| `skill folder not found: …` | A skill is missing from `coding-skills/`, or one of your skills is missing from `skills/`. The message lists all missing skills | For one of joe's skills, delete `coding-skills/`, and joe clones its pinned version again. For one of your skills, add its folder to `skills/` or remove its name from `skills` |
| `skill is one of joe's own` | `skills` names one of joe's twelve skills | Remove the name from `skills` |
| `skill name is reserved: none` | A skill has the name `none` in the frontmatter of its `SKILL.md` | Give the skill a different name, and update `skills` in the profile |
| `clone skills: …` | The clone on the first run failed. The message from git is above this message | Check the network and `git`. Then run joe again. joe tries only the clone again |
| `update skills: …` | joe could not move `coding-skills/` to its pinned version. The message from git is above this message | If you are offline after an upgrade, connect and start joe again. If your changes block the checkout, commit or discard them. You can also delete `coding-skills/`, and joe clones it again |
| `profile not found` | You ran `joe <name>`, and `<name>.json` does not exist | Create the file. Setup writes only `default.json` |
| `profile name is not a bare name` | The name has characters other than letters, digits, `-` and `_` | Rename the profile |
| `api key variable is not set` | `api-key-env` names a variable that is empty | Export the variable, or set `api-key-env` to the variable that you use |
| `provider is not openrouter, ollama, anthropic or llamacpp` | `llm.provider` has an unknown value | Use one of the four providers |
| `classifier provider is not openrouter, ollama or llamacpp` | `classifier.provider` has a different value | Use one of the three providers |
| `model is not set` | `llm.models.<level>` or `classifier.model` is empty | Set the model |
| `json: unknown field "model"` or `"effort"` | The profile is old. It has `llm.model`, `llm.effort` and a `models` list, or it has a `model` or `effort` in a `subagents` entry | Replace the old `llm` keys with the `models` object above. Delete the keys from the `subagents` entries |
| `mcps-on names a server that is not registered` | `mcps-on` has a name that is not in `mcps` | Add the server to `mcps`, or remove the name |
| `mcp: <name>: MCP command is required` | An `mcps` entry has no `command` | Add the command, or remove the entry |
| `instructions is not claude or agents` | `instructions` has an unknown value | Use `claude` or `agents` |
| `unknown field "harness"` | The profile is from before the `harness` key became `instructions` | Rename the key to `instructions` |
| `kb-path is not absolute` | The path is relative or starts with `~` | Write the full path |
| `opening root: …` | The `kb-path` folder is missing, or joe cannot read it | Create the folder, or remove the key |
| `no answer to read` | Setup ran without a terminal on stdin (pipe, redirect or Ctrl-D) | Run joe from a terminal. The next run asks the questions again |
| `git rev-parse: …` | `git` refuses the repository, for example because of dubious ownership or an unreadable `.git` | Fix the repository, or run joe in a different folder |
| `coding tools: …` | Serena did not start. Usually, `uvx` is not on `PATH` | Install [uv](https://github.com/astral-sh/uv). Then make sure that `uvx` runs |
| `invalid session id` / `session not found` | `-resume` got an id that is not valid or that joe does not know | Use the id from a file in `~/.config/joe/sessions/` |
| `session belongs to another repository` | You used `-resume` outside the repository of the session | Run joe from that repository |
| `classifier failures: <number>` in the status line | The classifier returned an error or took more than five seconds. The guard did not check those tool calls | Check `classifier.model`, `classifier.base-url` and the API key in the profile, and check that the provider is available |
| `debug: …` | `-debug` could not create `~/.config/joe/debug` | Check the permissions of `~/.config/joe` |

- If an `mcps-on` server does not start, joe continues. It shows the error before the chat opens, and `/mcp` shows the server as `off`. To try again, use `/mcp on <name>`.
- To start again from the beginning, delete `~/.config/joe`, or only `default.json`. If setup stopped before it wrote `default.json`, the next run asks the questions again. Setup never overwrites an existing `AGENTS.md`.

---

## Development

| `make` target | Effect |
|---|---|
| `build` | Builds joe into `./bin` |
| `clean` | Removes `./bin` |
| `test` | Runs all tests with the race detector |
| `lint` | Runs golangci-lint. You need v2.14.0 or later, because older builds cannot read the export data of Go 1.27.2 |
| `deps` | Updates the dependencies |
| `tidy` | Tidies `go.mod` |

On each push and pull request, CI runs `go test -race ./...`, golangci-lint, govulncheck and a gitleaks scan ([`ci.yml`](../.github/workflows/ci.yml)).
