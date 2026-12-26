<div align="center">

<img src="logo.svg" alt="joe" width="360">

**The Opinionated Coding Agent**

A coding agent for the terminal that agrees on the design with you before it writes the code.

Named after [Joe Armstrong](https://en.wikipedia.org/wiki/Joe_Armstrong_(programmer)), the creator of Erlang.

[![CI](https://github.com/jjmrocha/joe/actions/workflows/ci.yml/badge.svg)](https://github.com/jjmrocha/joe/actions/workflows/ci.yml)
[![Go](https://img.shields.io/badge/go-1.27.5%2B-00ADD8)](https://go.dev/dl/)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

[Why joe](#why-joe-the-workflow) · [Is joe for you?](#is-joe-for-you) · [Quickstart](#quickstart) · [How it works](#how-it-works) · [Manual](docs/manual.md)

<img src="docs/demo.gif" alt="joe gets a one-line feature request, loads the brainstorm skill, reads the code and the knowledge base, lists what it decided from the code, and asks one design question" width="720">

</div>

Ask joe for a feature, and the first thing you get back is a design question. The recording starts
with a one-line request for a small command. joe reads the code and finds the place where the command
belongs. It also finds that the build does not supply the value that the command must show, and that
another repository of the same author already solves this. Then it asks the one thing that it cannot
find in the code: is a command in the chat enough, or do you also want a start-up flag?

You answer, joe shows you the plan, and it writes the code when you approve. It does not commit
anything unless you ask.

joe is one engineer's way of building software, so the workflow is fixed and does not adapt to
yours. If you like to work this way, joe follows each step even when you are in a hurry.

---

## Why joe: the workflow

A change goes through the same steps each time, and you decide at the points where a mistake is
expensive: the design, and what to do with each review finding.

```mermaid
flowchart LR
    Idea(["Your idea"]) --> BS["Design<br/>brainstorm"]
    BS -->|you approve| USS["Code and tests<br/>using-software-specialists"]
    USS --> AC["Review<br/>analyze-code"]
    AC -->|no findings| Ship(["Ship"])
    AC -->|findings| AF["Your decisions<br/>addressing-findings"]
    AF -->|you approve| USS
```

Each step is a skill, which is a written procedure that joe loads and follows. You write a normal
message, and joe selects the skill and tells you which one it uses. A rename or a typo fix needs no
skill, so joe does it immediately.

| When you | joe uses | And you get |
|---|---|---|
| Ask how something works | `research` | An answer from the code, with the file and line |
| Have an idea | `brainstorm` | One question at a time, until there is a design that you agree on and a saved plan |
| Approve a plan or report a bug | `using-software-specialists` | Code and tests, written from the view of the specialists that the work needs, such as a database designer or a security engineer |
| Want a review | `analyze-code` | A report on architecture, quality, performance, security and style. joe checks each finding a second time, and changes no code |
| Have findings or PR comments | `addressing-findings` | A recommended fix for each one, and nothing changes until you decide |
| Want to test by hand | `guiding-manual-testing` | One step at a time on a real environment. You run it, and joe reads the result |

---

## Is joe for you?

joe is a good fit if you:

- want to agree on the design before there is code to review
- prefer to decide on review findings one by one instead of accepting a large diff
- work across many services and lose time finding out how they connect
- like a fixed process more than a long list of settings

Use a different tool if you want an agent that adapts to the way you work, a general-purpose
assistant, or quick changes without a conversation first. joe does not replace Claude Code, and
it is a bad choice for vibe coding.

---

## Quickstart

You need:

- macOS or Linux, with `git` and [uv](https://github.com/astral-sh/uv)
- an API key for OpenRouter or Anthropic, or your own Ollama or llama.cpp server

Download the archive for your system from [Releases](https://github.com/jjmrocha/joe/releases),
then install it and start joe in one of your repositories:

```bash
tar xzf joe_*.tar.gz
sudo mv joe_*/joe /usr/local/bin/
cd ~/your-repository
joe
```

The first run asks which provider and models to use, and the
[manual](docs/manual.md#install-and-first-run) explains each question. When the chat opens, try one
of these:

```
how does the login flow work?
add a --verbose flag
review my branch before I open the PR
```

---

## How it works

### It knows your other repositories

An agent that sees one repository cannot tell you which service owns some data, or who consumes an
event. Give joe a folder, and type `/knowledge-base ingest this repository` in each of your
repositories. joe reads the code and writes a wiki of its entities, interfaces, events and
dependencies, in plain Markdown that you can read too.

joe looks in this wiki before it starts work, and keeps its plans in the same folder. If a page
disagrees with the code, joe uses the code and tells you that the page is wrong.

### It checks tool calls before they run

joe does not stop to ask you about each tool call. A second model, the classifier, compares the calls
with three rules:

- Files change only in your repository and your knowledge base.
- Nothing remote changes, so there is no push, deploy or merge.
- Secrets are not read or sent anywhere.

joe refuses a call that the classifier is confident breaks a rule. Other calls run, which includes
local commands and reading files outside the repository. If the classifier fails or takes more than
five seconds, the call runs without the check, so do not use it as your only protection. The manual
lists [what joe is allowed to do](docs/manual.md#what-joe-is-allowed-to-do).

### It uses your expensive model only for difficult work

You name three models, from simple to complex. For each message, and for each task that it gives to a
subagent, joe selects the model and how much that model must reason. A question about one file can go
to a cheap model and come back quickly, and a difficult bug gets your best model without a command
from you. The line below each reply shows what joe used.

The classifier makes this selection, so the model that writes your code does not judge how difficult
its own work is. It runs on a decision model, which answers typed questions with a probability and
writes no text. You can use [Jev](https://openrouter.ai/blog/insights/what-is-jev/) through
OpenRouter, or run a decision model on your own server.

### It reads functions instead of files

joe works through [Serena](https://github.com/oraios/serena), which uses language servers for more
than 40 languages. joe can get one function, or every reference to it, without filling the context
window with full files.

### It has a profile for each situation

A profile is one JSON file with the models, the knowledge base and the MCP servers. You can run
`joe work` with the company knowledge base and a frontier model, and `joe local` with Ollama or
llama.cpp and no cloud model. joe also reads the `CLAUDE.md` or `AGENTS.md` files that you already
have.

---

## Learn more

The [manual](docs/manual.md) covers daily use, all the settings and troubleshooting.

joe itself is small, because most of the work is in three other projects:
[ai-toolkit](https://github.com/jjmrocha/ai-toolkit) has the agent loop, the LLM clients and the
tools, [ai-chat](https://github.com/jjmrocha/ai-chat) has the terminal UI, and
[coding-skills](https://github.com/jjmrocha/coding-skills) has the skills. Read the skills if you
want to see exactly how joe works.

---

[MIT](LICENSE) © 2026 Joaquim Rocha
