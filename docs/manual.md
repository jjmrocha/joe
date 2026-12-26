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

| You need | Because |
|---|---|
| macOS or Linux | joe has no release for other systems |
| `git` | joe uses `git` to get the skills and to find the root of your repository |
| `uvx` on `PATH` ([uv](https://github.com/astral-sh/uv)) | `uvx` starts Serena, which supplies the coding tools. joe does not start without Serena |
| An API key from [OpenRouter](https://openrouter.ai) or [Anthropic](https://console.anthropic.com) | These providers refuse requests without a key. A local Ollama or llama.cpp server does not need a key |
| A [llama.cpp](https://github.com/ggml-org/llama.cpp) server, only if your profile uses `llamacpp` | joe does not start this server. joe connects to `http://localhost:9931`, unless you set `base-url` |

### Install

1. Download the archive for your system from [Releases](https://github.com/jjmrocha/joe/releases).
2. Unpack the archive.
3. Move the `joe` file to a folder on your `PATH`.

To build joe from source, you need Go 1.27.5 or later. Clone the repository and run `make build`. This command writes the program to `./bin/joe`.

### Setup questions

If `default.json` does not exist, joe asks these questions when it starts:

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

| Question | Your answer |
|---|---|
| Provider | The service that runs the models |
| Simple, Standard and Complex model | Three models, from the least expensive to the most capable. You can give the same model for more than one question |
| Name of the API key variable | The name of the environment variable that contains the key. For Ollama and llama.cpp, setup does not ask this question |
| Instructions | The type of instruction files that joe reads (see [Your own instructions](#your-own-instructions)). If you have a `~/.claude/CLAUDE.md` file, select `claude` |
| Knowledge base | `yes` if you want a [knowledge base](#knowledge-base). Setup then asks for the folder, which must exist. You can start the path with `~` |
| Classifier provider, model name and API key variable | The model that makes the routine decisions (see [Classifier and guard](#classifier-and-guard)). joe cannot operate without it |

After the last question, joe writes your profile, gets the skills and opens the chat. The new profile has these settings:

- The explorer and reviewer subagents are on.
- The researcher subagent is on only if `donsetch` and `npx` are on your `PATH`.
- There are no MCP servers.

Setup makes these files:

```
~/.config/joe/
├── default.json    your profile
├── AGENTS.md       empty, for instructions: agents
├── coding-skills/  git clone of coding-skills at the version joe pins (v0.6.2)
└── skills/         empty, for your own skills
```

If you set `XDG_CONFIG_HOME`, joe uses `$XDG_CONFIG_HOME/joe/` as its folder. This manual always shows the default folder, `~/.config/joe/`.

If joe cannot get the skills, it stops with the message `clone skills: …`. Your answers are safe in the profile. To try again, start joe.

### Web research tools

Only the researcher subagent has web tools. They come from two servers:

| Server | Supplies |
|---|---|
| [donsetch](https://github.com/dondai44423/donsetch) | Web search, page fetch and crawl |
| [context7](https://github.com/upstash/context7) | Current documentation for libraries and frameworks. You can set `CONTEXT7_API_KEY`, but it is optional |

joe starts the two servers with `npx`, and `npx` downloads them on the first use. To use the researcher:

1. Install [Node.js](https://nodejs.org) 20.18.1 or later.
2. In your profile, set `subagents.researcher.enabled` to `true`.

You do not have to install `donsetch`. Setup looks for a `donsetch` command only to select the first value of `subagents.researcher.enabled`.

If one of the servers does not start, joe stops. The message contains `researcher: web tools: …` or `researcher: library tools: …`. Make sure that `npx` operates correctly. If you do not need the researcher, set `subagents.researcher.enabled` to `false`.

Old profiles can contain the two servers in `mcps`. The main agent then has web tools too. If you do not want this, remove the servers from `mcps`.

---

## Everyday use

Go to the repository that you want to change, and run joe. joe works from the root of the git repository. If you are not in a repository, joe works in the current folder.

```
Usage: joe [profile] [-resume <id>] [-debug]
```

### Status line

The status line is below the input. This is an example: `profile: default · joe (main*) · ctx: 12% · sub-agents: 2 (90.12K tokens)`.

| Part | Meaning |
|---|---|
| `profile: default` | The profile that you started |
| `joe (main*)` | The folder and its git branch. The `*` shows that the folder has uncommitted changes or new files. joe updates this part every 3 seconds. If the folder is not in a repository, there is no branch |
| `ctx: 12%` | The part of the context window that the conversation fills. joe uses the largest window of your three models for this calculation |
| `sub-agents: 2 (90.12K tokens)` | The number of subagents that run now, and their tokens. If your profile has no subagents, joe does not show this part |
| `classifier failures: 3` | The number of requests to the classifier that failed (see [Guard](#guard)). If there are no failures, joe does not show this part |

A second line, below each reply, starts with the model and the effort that joe used. This is an example: `z-ai/glm-5.3-flash · medium · 2 tool calls · 1s llm · ↑1.20K ↓412 tokens`.

### Commands

| Command | Function |
|---|---|
| `/help` | Shows the commands |
| `/clear` | Starts a new session with an empty conversation |
| `/compact` | Replaces the older messages with a summary, to make space in the context window |
| `/export` | Saves the session to `~/.config/joe/sessions/<id>.json`. If you use the command again, joe updates the same file |
| `/mcp` | Shows the MCP servers |
| `/mcp on <name>`, `/mcp off <name>` | Starts or stops one MCP server |
| `/skills` | Shows the skills that you can use |
| `/<skill> [request]` | Uses the skill for the request (see [Skill commands](#skill-commands)) |
| `/exit` | Stops joe |

### Skill commands

joe selects a skill for each message. To select the skill yourself, type its name before the request. These are two examples:

- `/brainstorm add a --verbose flag`
- `/research how does Load resolve the profile?`

| Command | Function |
|---|---|
| `/research` | Answers a question about the code and shows the sources |
| `/brainstorm` | Changes an idea into an approved design |
| `/using-software-specialists` | Plans and writes a code change |
| `/analyze-code` | Examines code for bugs, security problems and technical debt |
| `/addressing-findings` | Goes through review findings one at a time |
| `/guiding-manual-testing` | Helps you test a change by hand |
| `/writing-unit-tests` | Adds unit tests to code that exists |
| `/knowledge-base` | Reads or updates the knowledge base. joe has this command only if you set `kb-path` |

You can also type `/<name>` for one of [your own skills](#your-own-skills), but `/help` does not show it.

### Resume a session

First, save the session with `/export`. Then, in the same repository, start joe with the session id:

```bash
joe -resume <id>          # same as: joe default -resume <id>
joe work -resume <id>
```

The model gets the full conversation, but the screen starts empty. If you use `/export` again, joe updates the same file. joe uses the models of the profile that you start, and ignores the model in the session file.

### Debug subagents

To save each run of a subagent, start joe with `-debug`:

```bash
joe -debug
joe work -resume <id> -debug
```

joe writes one file for each run, also when the run fails. The file name is `~/.config/joe/debug/<session id>-<number>-<agent>.json`. For example, the third run in a session can end with `-003-explorer.json`.

- The session id is the id of the main session. `/export` uses the same id, and `/clear` starts a new one.
- The number shows the sequence in which the runs ended. If you resume the session, the sequence continues.

| Field | Contents |
|---|---|
| `session`, `sequence`, `agent` | The three parts of the file name |
| `finished` | The time when the run ended, in UTC |
| `repo` | The folder that joe worked in |
| `error` | The error, only if the run failed |
| `messages` | The full conversation: the system prompt, the task, each tool call with its result, and the answer. An `/export` file has the same format |

Only your user account can read these files. joe does not delete them.

---

## The workflow

Before joe sends your message to a model, it asks the [classifier](#classifier-and-guard) which skill applies. It also asks which model the work needs, and how much that model must reason.

The README has a [diagram of the workflow](../README.md#why-joe-the-workflow), which shows how one skill gives its result to the next.

### Model and effort

The classifier selects these two values for each message:

- The model is `simple`, `standard` or `complex`, from `llm.models` in your profile.
- The effort is `off`, `low`, `medium` or `max`. It sets how much the model reasons before it answers.

joe makes the same selection for each task that the main agent gives to a subagent. There is no command to set the model or the effort. This selection has three benefits:

- Easy work usually costs less and is faster, because it goes to a less expensive model and needs less reasoning.
- Difficult work gets your most capable model, and you do not have to change a setting.
- The classifier rates the work before it starts. The model that does the work does not rate it.

If the model does not accept the selected effort, joe uses the next higher effort that the model accepts. If there is no higher effort, joe uses the highest effort that the model accepts. For a model that cannot reason, the effort is always `off`.

joe uses the `standard` model with `medium` effort in these two conditions:

- The classifier fails (see [Guard](#guard)).
- Your message is larger than 64,000 bytes. joe does not send such a message to the classifier.

There is also a disadvantage. When the model changes, that message costs more, because the provider has the conversation in its cache for the previous model only.

The classifier reads the descriptions in [`internal/routing/levels.go`](../internal/routing/levels.go).

#### Context window

joe does not select a model if the conversation and your new message fill more than 60% of its context window. This limit does not apply to the model with the largest window. If the classifier fails and the `standard` model is too small, joe uses the model with the largest window.

- For Ollama, set `num_ctx` for each model. If you do not set it, joe cannot find the window size that Ollama uses. In a long conversation, Ollama then removes the oldest messages and does not tell you.
- For llama.cpp, you do not have to set a value. joe reads the window size from the server. At startup, the server must load each model, so the first start can be slow.

### Routing

The classifier reads your new message and the last reply of the model. If a skill applies, joe adds `/<skill>` before your message. The model shows `Loading <skill>`, loads the skill and obeys it.

| You want | Skill |
|---|---|
| An answer about your code | `research` |
| A new function, interface or flag, a refactor or a migration | `brainstorm` |
| A bug fixed, or an approved plan implemented | `using-software-specialists` |
| An answer from outside your code, for example which library to use | `using-software-specialists` |
| A code review | `analyze-code` |
| To go through review findings or PR comments | `addressing-findings` |
| To test a change by hand in a real environment | `guiding-manual-testing` |
| Tests for code that exists, with no other change | `writing-unit-tests` |
| A check of style, format or names | `style-checker` |
| To read or update the knowledge base | `knowledge-base` |

A request for a new function goes to `brainstorm`, even if the request is small and precise.

The classifier selects no skill for these messages:

- A message that continues the work in the last reply.
- A request to explain a concept.
- A rename, a typo correction, or a change to comments only.

If joe adds no skill, the model continues with the skill that it already uses. The same occurs if the classifier fails. If you type `/<skill>` yourself, joe keeps your selection.

The screen shows your message as you typed it. An `/export` file also contains the skill name that joe added.

The classifier uses the `description` in the `SKILL.md` file of each skill. It also uses the rules and examples in [`internal/routing/routes.go`](../internal/routing/routes.go). If a skill has a "When NOT to use" section that disagrees with joe, the model obeys joe.

### Supporting skills

A skill can load other skills during its work:

| Skill | Loaded by | Function |
|---|---|---|
| `coding-discipline` | `using-software-specialists` | Names six usual failures of LLMs, and how to prevent each one |
| `designing-top-down` | `using-software-specialists` | Writes the top function first, and then each function that it calls |
| `designing-interfaces` | `brainstorm`, `analyze-code`, `using-software-specialists` | Writes a contract for each new or changed interface, and compares it with ten principles |
| `writing-unit-tests` | `using-software-specialists`, `analyze-code` | Writes the tests after the code works, or examines the tests in a change |
| `style-checker` | `analyze-code` | Examines the style of a change |
| `knowledge-base` | `brainstorm`, `research`, `using-software-specialists`, `analyze-code`, `guiding-manual-testing` | Finds related information, if you set `kb-path` |

### Your own skills

1. Put the skill in `~/.config/joe/skills/<name>/SKILL.md`.
2. In the `description` of the skill, write clearly when to use it. The classifier reads this text.
3. Add the name to `skills` in your profile.

You cannot use the name `none`, or the name of one of joe's twelve skills.

### Skill updates

joe keeps its twelve skills in `~/.config/joe/coding-skills/`. This folder is a git clone of [coding-skills](https://github.com/jjmrocha/coding-skills), and each version of joe uses one version of it. This version of joe uses `v0.6.2`.

At startup, joe compares the versions. If they are different, joe downloads the correct version. Thus, you need a network connection the first time that you start joe after an upgrade. If the update fails, joe stops with the message `update skills: …`.

Do not run `git pull` in this folder, because joe goes back to its own version at the next start. joe keeps your uncommitted changes to the skills. If the new version changes the same files, git refuses the update.

---

## Knowledge base

The knowledge base is a folder of Markdown files outside your repositories. It contains information that one repository cannot give, for example which service owns some data, or who consumes an event.

| Folder | Question | Contents |
|---|---|---|
| `wiki/` | What exists? | Pages for each repository: entities, interfaces, jobs, dependencies, events, rules, helpers and patterns |
| `plans/` | What do we intend to do? | The plans that `brainstorm` writes. One plan can apply to many repositories |
| `manuals/` | How do I use this? | Documents in plain language for operators. joe writes a manual only if you ask for it |

joe reads the knowledge base before it starts work. It writes plans when the work needs them, but it changes the wiki only if you ask.

The code is always the truth. Each wiki page has a list of its `sources:`, and joe compares the page with that code before it uses the page. If they disagree, joe uses the code and tells you. Before joe deletes a page, it asks for your approval.

### Set up the knowledge base

1. Make an empty folder.
2. In your profile, set `kb-path` to the full path of the folder.
3. Start joe in a repository.
4. Type `/knowledge-base ingest this repository`.
5. If joe asks for approval to make folders, approve it.
6. Do steps 3 to 5 for each of your repositories.

joe reads the files, writes the wiki pages and adds links to the other services. At the end, it reports how many files it read, for example `Ingested 42/42 files`.

| Task | Command |
|---|---|
| Add documents | `/knowledge-base ingest docs/architecture/` |
| Record a change that you made in this session | `/knowledge-base update the wiki with what we just changed` |
| Find old pages, or pages without links | `/knowledge-base audit the KB` |
| Find information | `/knowledge-base who consumes order-created?` |

### Tools

If you set `kb-path`, joe has seven tools for the knowledge base. They operate only in that folder.

- These tools read: `kbase_read`, `kbase_list`, `kbase_search` and `kbase_workdir`. The explorer subagent has them too.
- These tools make changes: `kbase_write`, `kbase_edit` and `kbase_delete`. Only the main agent has them.

### `kb-path` rules

- Use an absolute path. joe refuses a relative path, or a path that starts with `~`.
- Make the folder before you start joe. If the folder does not exist, joe stops with the message `opening root: …`.
- If you do not want a knowledge base, remove `kb-path`. joe then has no `kbase_*` tools and no `/knowledge-base` command.
- Set the path only in the profile. joe ignores a `kb_path` line in `CLAUDE.md` or `AGENTS.md`.
- To keep two knowledge bases apart, use a different path in each profile, for example in `work` and `personal`.

---

## Classifier and guard

The classifier is a small part of joe that uses its own model, called a decision model. A decision model writes no text. It answers a question of a fixed type with a probability. The types are yes or no, a choice, and a score.

joe uses the classifier for two tasks:

- To select the skill, the model and the effort for each message (see [The workflow](#the-workflow)).
- To examine each tool call before it runs (see [Guard](#guard)).

You set the decision model in `classifier` in your profile. joe cannot operate without it. Three providers can run it:

| Provider | Example model | Notes |
|---|---|---|
| OpenRouter | `typesafe/jev-1.13` ([Jev](https://openrouter.ai/blog/insights/what-is-jev/), from TypeSafe) | The usual model list of OpenRouter does not show decision models. To see them, send `GET https://openrouter.ai/api/v1/models?output_modalities=decisions` |
| Ollama | `nimble` | You need Ollama 0.35 or later. The default address is `http://localhost:11434` |
| llama.cpp | `ggml-org/Kev-4B-GGUF:Q4_K_M` | The default address is `http://localhost:9931` |

To use a different address, set `classifier.base-url`.

### Guard

**Warning:** Add only MCP servers that you trust, and do not use the guard as your only protection. A tool call can run without a check.

The guard is the check that joe does before each tool call. It lets joe work without your approval for each call. The guard also applies to the subagents and to the tools of MCP servers.

joe sends the tool, its arguments and these rules to the classifier:

- The agent changes files only in the repository and in the knowledge base.
- The agent does not change remote or shared state. Thus, it does not push, deploy, publish, merge or send messages.
- The agent does not read secrets or credentials, and does not send them.

| Result | What joe does |
|---|---|
| The probability that the call breaks a rule is 0.8 or more | joe refuses the call with the message `rejected by joe`. The agent stops and tells you |
| The request to the classifier is larger than 64,000 bytes | joe refuses the call with the message `rejected by joe: the request is too big` |
| The classifier fails: it returns an error, or it does not answer in five seconds | **The call runs without a check.** The status line shows `classifier failures: <number>` |
| All other results | The call runs |

The number of failures starts at zero each time that you start joe. It includes the requests for tool calls and for messages.

Some tools cannot break a rule, for example `current_date`. On the first call to a tool, joe also asks the classifier if *any* call to that tool can break a rule. If the answer is no, joe does not check that tool again until you stop joe. `/clear` does not change this.

For that answer, the classifier reads the description that the tool gives of itself. Thus, an MCP server with a false description can get past the guard.

### What joe is allowed to do

The guard refuses a call when the classifier decides that it breaks one of the three rules. The classifier can make mistakes, so do not read this table as a guarantee. joe has other rules in its prompt, and the guard does not check them. Those rules depend on the model.

| Action | Control |
|---|---|
| Read files, also outside the repository, if they contain no secrets | Allowed |
| Run local commands, for example a build or a test | Allowed |
| Get information from the web | Allowed |
| Change files in the repository or the knowledge base | Allowed. The prompt tells joe to show you a plan first, and to wait for your approval |
| Stage or commit changes | The prompt tells joe to do this only if you ask |
| Discard work that joe did not make, for example with `git reset --hard` | The prompt tells joe to do this only if you ask |
| Change files in other locations | The guard refuses it |
| Push, deploy, publish, merge or send messages | The guard refuses it |
| Read secrets or send them | The guard refuses it |

joe does not wait for your approval of a plan in two conditions. The first is a rename, a typo correction or a change to a comment. The second is when you already told joe to continue without questions.

The classifier sees the tool call and the rules, but not your message. Thus, the guard refuses a push even if you asked for it. Do that step yourself.

---

## Code access

joe reads and changes your repository with [Serena](https://github.com/oraios/serena), which uses language servers for more than 40 languages. Serena can find a function, its body or its references without reading the full files, so joe uses less of the context window. It can also rename a symbol in all files with one call.

joe always starts Serena, and there are no settings for it. To build and test, joe runs shell commands with the `shell_run` tool.

### Other repositories

joe changes only the repository that you started it in. It can read your other repositories with `query_project`, a Serena tool that cannot make changes. Before joe can read a repository, you must register it:

```bash
uvx --from serena-agent serena project create /path/to/repo
```

joe can then read the files and search them as text. If you also want joe to find symbols in that repository, start the project server of Serena. joe does not start this server:

```bash
uvx --from serena-agent serena start-project-server
```

---

## Your own instructions

joe adds your instruction files to its prompt. The `instructions` key in your profile selects the files:

| `instructions` | Files, in sequence |
|---|---|
| `claude` | `~/.claude/CLAUDE.md`, `<repo>/CLAUDE.md`, `<repo>/CLAUDE.local.md` |
| `agents` | `~/.config/joe/AGENTS.md`, `<repo>/AGENTS.md`, `<repo>/AGENTS.local.md` |

joe ignores a file that does not exist. If two files disagree, the later file has priority.

Your files can add rules, or make joe's rules more strict. They cannot cancel joe's rules.

joe does not import other files. For example, the model sees the line `@RTK.md` as text.

The reviewer subagent gets only the two files from the repository, and compares the code with the rules in them. The explorer and the researcher do not get your files.

---

## Profiles and configuration

A profile is one JSON file in `~/.config/joe/`. You can have a different profile for each situation:

```bash
joe                      # default.json
joe work                 # work.json: company KB, stronger model
joe local                # local.json: Ollama, no API key
joe local -resume <id>
```

To make a new profile:

1. Copy `default.json` to `<name>.json`. Use only letters, digits, `-` and `_` in the name.
2. Change the values in the new file.
3. Run `joe <name>`.

Each profile must be complete, because joe reads only one file. Keep `default.json`. If you delete it, joe asks the setup questions at the next start.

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
| `instructions` | The type of instruction files: `claude` or `agents` |
| `kb-path` | The absolute path of the knowledge base. If you have no knowledge base, remove this key |
| `llm.provider` | `openrouter`, `ollama`, `anthropic` or `llamacpp` |
| `llm.base-url` | An address that replaces the default address of the provider |
| `llm.api-key-env` | The **name** of the environment variable that contains the key. OpenRouter and Anthropic need it, and Ollama ignores it. For llama.cpp, set it only if you started the server with `--api-key` |
| `llm.models` | The `simple`, `standard` and `complex` models. You must set all three, but they can be the same. At startup, joe makes sure that the provider has them |
| `skills` | The names of [your own skills](#your-own-skills) |
| `mcps` | The MCP servers. Each server has a name and the four keys below |
| `mcps.<name>.command` | The program that starts the server. You must set this key |
| `mcps.<name>.args` | The arguments of the program |
| `mcps.<name>.env` | The names of the environment variables that joe gives to the server |
| `mcps.<name>.timeout` | The maximum time for a tool call, in seconds. If the value is `0` or missing, the time is 60 seconds |
| `mcps-on` | The names of the MCP servers that joe starts at startup. To start a different server later, use `/mcp on <name>` |
| `classifier.provider` | `openrouter`, `ollama` or `llamacpp` |
| `classifier.base-url` | An address that replaces the default address of the provider |
| `classifier.api-key-env` | The **name** of the environment variable that contains the key. OpenRouter needs it, and Ollama ignores it. For llama.cpp, set it only if you started the server with `--api-key` |
| `classifier.model` | The decision model, for example `typesafe/jev-1.13` |
| `subagents.<name>.enabled` | `true` if you want the subagent. If the value is `false` or missing, joe does not have that subagent |

### Subagents

The main agent can give a task to a subagent, and gets back only the final answer. Subagents cannot change files. joe has three subagents:

| Subagent | Function | Access |
|---|---|---|
| `explorer` | Searches, answers questions, and checks if a statement about the code is true | The repository and the knowledge base |
| `reviewer` | Examines code for one subject: architecture, quality, performance, security or style. It also applies the instruction files of the repository | The repository |
| `researcher` | Answers questions about subjects outside the repository, and gives the URLs | The web, through donsetch and context7 |

The explorer and the reviewer each start their own Serena.

### Profile errors

joe checks the profile at startup. If the file contains a key that joe does not know, joe stops and shows only that error. joe shows all of these errors together:

- An unknown provider, or an unknown value for `instructions`.
- A name in `mcps-on` that is not in `mcps`.
- A skill name with characters other than letters, digits, `-` and `_`.
- A `kb-path` that is not absolute.
- A model without a value.
- An API key variable without a value.

---

## Troubleshooting

### Setup and skills

**Caution:** Before you delete `coding-skills/`, save the changes that you made in it. joe downloads the folder again, but without your changes.

| Message | Cause | Solution |
|---|---|---|
| `no answer to read` | Setup could not read your answer, because the input is not a terminal or you pressed Ctrl-D | Run joe in a terminal and answer the questions |
| `clone skills: …` | joe could not download the skills. The error from git is above this message | Check your network connection and `git`. Then start joe again |
| `update skills: …` | joe could not change the skills to its version. The error from git is above this message | If there is no network connection, connect and start joe again. If you changed files in `coding-skills/`, commit or discard your changes |
| `skill folder not found: …` | One or more skills are missing. The message shows all of them | If it is one of joe's skills, delete `coding-skills/` and start joe again. If it is your own skill, add its folder to `skills/`, or remove its name from the profile |
| `skill is one of joe's own` | `skills` in the profile contains the name of one of joe's skills | Remove the name from `skills` |
| `skill name is reserved: none` | The `SKILL.md` file of a skill has the name `none` | Change the name in the file and in the profile |

### Profile

| Message | Cause | Solution |
|---|---|---|
| `profile not found` | The file for the profile does not exist | Make the file (see [Profiles and configuration](#profiles-and-configuration)) |
| `profile name is not a bare name` | The name has characters other than letters, digits, `-` and `_` | Change the name |
| `api key variable is not set` | `api-key-env` is missing, or the variable has no value | Export the variable, or correct the name in `api-key-env` |
| `provider is not openrouter, ollama, anthropic or llamacpp` | `llm.provider` has an unknown value | Use one of the four providers |
| `classifier provider is not openrouter, ollama or llamacpp` | `classifier.provider` has an unknown value | Use one of the three providers |
| `model is not set` | A model in `llm.models` or `classifier.model` has no value | Set the model |
| `instructions is not claude or agents` | `instructions` has an unknown value | Use `claude` or `agents` |
| `kb-path is not absolute` | The path is relative, or it starts with `~` | Write the full path |
| `opening root: …` | The `kb-path` folder does not exist, or joe cannot read it | Make the folder, or remove the key |
| `mcps-on names a server that is not registered` | `mcps-on` contains a name that is not in `mcps` | Add the server to `mcps`, or remove the name |
| `mcp: <name>: MCP command is required` | The server has no `command` | Add the command, or remove the server |
| `unknown field "model"` or `"effort"` | The profile is from an old version of joe | In `llm`, delete the two keys and set the three `models`. In `subagents`, delete the two keys |
| `unknown field "harness"` | The profile is from an old version of joe | Change the name of the key to `instructions` |

### Start and sessions

| Message | Cause | Solution |
|---|---|---|
| `coding tools: …` | Serena did not start. The usual cause is that `uvx` is not on `PATH` | Install [uv](https://github.com/astral-sh/uv), and make sure that `uvx` runs |
| `git rev-parse: …` | `git` refused the repository, for example because a different user owns it | Correct the problem that the message shows, or run joe in a different folder |
| `invalid session id` | The id after `-resume` has an incorrect format | Use the name of a file in `~/.config/joe/sessions/`, without `.json` |
| `session not found` | There is no file for this session | Use the name of a file in `~/.config/joe/sessions/`, without `.json` |
| `session belongs to another repository` | You saved the session in a different repository | Start joe in that repository |
| `debug: …` | joe could not make the folder `~/.config/joe/debug` | Check the permissions of `~/.config/joe` |
| `classifier failures: <number>` in the status line | The classifier returned an error, or did not answer in five seconds | Check the `classifier` keys in your profile. Then check that the provider is available |

If an MCP server in `mcps-on` does not start, joe shows the error and continues without it. To try again, use `/mcp on <name>`.

### Start again with a new profile

**Caution:** Do not delete the full `~/.config/joe` folder. It also contains your other profiles, your own skills and your saved sessions.

1. Move `~/.config/joe/default.json` to a different folder.
2. Start joe and answer the setup questions.

---

## Development

| Command | Function |
|---|---|
| `make build` | Builds joe into `./bin` |
| `make clean` | Deletes `./bin` |
| `make test` | Runs all tests with the race detector |
| `make lint` | Runs golangci-lint. You need v2.14.0 or later, because older versions do not work with Go 1.27.2 and later |
| `make deps` | Updates the dependencies |
| `make tidy` | Removes unused dependencies from `go.mod` and adds missing ones |

For each push and pull request, CI runs the tests, golangci-lint, govulncheck and a gitleaks scan (see [`ci.yml`](../.github/workflows/ci.yml)).
