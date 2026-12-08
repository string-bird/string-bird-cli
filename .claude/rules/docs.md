# Docs

Docs say how StringBird is meant to work and how it is built; the code says what it does. A
change isn't finished while a doc still describes the old behavior.

## What goes where

- **README.md**: for people using or setting up this repo: what it is, quick start, install
  and use, commands, configuration, links to the docs, development, license. No agent rules.
- **AGENTS.md**: for agents: stack, layout, rules, git, and the docs table ("read X when
  working on Y"). It links to the README for commands instead of copying them.
- **docs/features/<feature>.md**: one per feature or module: how it is meant to behave and how
  it is built. Sections below.
- **docs/<topic>.md**: topics that cut across features (in the API: api, auth, architecture,
  domain, tenancy…). Each keeps its own shape.
- **Product words**: `string-bird-api/GLOSSARY.md`, shared by every repo.
- **Big decisions**: `string-bird-api/docs/adr/`.
- **Plans, specs and tickets** stay out of git (`.scratch/`, excluded in `.git/info/exclude`).

## When to update

In the same commit as the change:

| You change                                      | Update                                              |
| ----------------------------------------------- | --------------------------------------------------- |
| How a feature behaves: a rule, limit, state     | its feature doc                                     |
| How a feature is built: flow, tables, jobs      | its feature doc                                     |
| A new feature or module                         | a new feature doc, and a row in the AGENTS.md table |
| A command, flag, config key or env var          | the README                                          |
| Layout, stack, commands to run, a rule          | AGENTS.md                                           |
| What a topic doc covers (an endpoint, an error) | that topic doc                                      |

Outside this repo, say so in your wrap-up rather than leaving it:

- A new product word, or a word used differently → `string-bird-api/GLOSSARY.md`.
- A hard-to-reverse trade-off with real alternatives → offer an ADR in
  `string-bird-api/docs/adr/`; write it only on the owner's yes.
- The API contract → the dashboard and CLI follow it. CLI commands or output, SDK packages,
  plans → the website quotes them.

Before finishing, search the docs for what you changed (names, paths, flags, words) and fix
what is stale. Say in your wrap-up which docs changed, or why none needed to.

## How to write

- Use the glossary's words, never the ones under _Avoid_. Identifiers may differ only where the
  glossary says so (`locale`, `key`).
- Plain and short. Present tense: what is, not how it used to be.
- One fact, one place: link to the doc that owns a fact instead of copying it.
- Name the parts (package, folder, table, job, endpoint, screen) and describe the flow between
  them. No function-by-function tour, no pasted code except examples of use.
- Something not built yet says so ("Not built yet: …"), never reads as done.

## Feature doc sections

```md
# <Feature>

<One or two sentences: what it is and who uses it.>

## Purpose

Why it exists, the problem it solves.

## Behavior and rules

What people and tools can do, the rules and limits, by role and plan where they differ.

## How it works

The flow end to end; the parts (packages or folders, tables, jobs, endpoints, screens); its
states; the decisions behind it and why.

## Edge cases

What happens at the limits, on failure, when things race or are deleted.

## Related

Endpoints, topic docs, ADRs, glossary terms, the same feature in other repos.
```

## In this repo

- The docs table in [AGENTS.md](../../AGENTS.md) maps every topic and feature to its doc.
- Feature docs: `docs/features/`. Commands, flags, config keys and env vars: the
  [README](../../README.md), which is also what people read on GitHub.
- The CLI follows the API's contract (`string-bird-api/docs/api.md`) and doesn't repeat it:
  link to it for routes, fields and error codes.
- Output lines are quoted by the website and the README: a changed help text, output line,
  flag or config key → the README in the same commit, and say so in your wrap-up for the
  website.
