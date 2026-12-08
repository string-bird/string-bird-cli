# AGENTS.md: StringBird CLI

`sb` connects a codebase to **StringBird**, the translation management service: push the base
language's file, pull translations, translate with AI and approve, check how complete each
language is, and create or promote releases. The repo is also a GitHub Action
(`string-bird/string-bird-cli@v0`) that installs `sb`.

People start at the [README](README.md): install, configuration, every command and flag.

## Stack

Go 1.27 · cobra · standard library HTTP client · `go.yaml.in/yaml/v3` · testify · GoReleaser ·
install scripts for macOS/Linux (`install.sh`) and Windows (`install.ps1`) · Homebrew tap
`string-bird/tap/sb` and Scoop bucket `string-bird/scoop-bucket`.

## Layout

```
cmd/sb/            main; the version comes from -ldflags or the module version
internal/cli/      cobra commands, one file per command group (push, pull, translate + approve,
                   status, release + history, env, init, keys, locales, projects, api); root.go
                   loads the config, overrides and API key; fake_api_test.go fakes the API
internal/api/      StringBird API client: one project's routes with an API key, retries on 429,
                   API errors as *api.Error with their code
internal/config/   stringbird.yaml: parse (unknown fields rejected), validate, encode
action.yml         the GitHub Action: runs install.sh and adds sb to PATH
install.sh, install.ps1  install scripts (checksums checked)
.goreleaser.yaml   release builds, Homebrew cask, Scoop manifest
docs/features/     feature docs
```

## Commands

The [README](README.md#development) lists how to build and test. Before finishing a change:

```bash
gofmt -l . && go vet ./... && go test ./...
```

CI (`.github/workflows/ci.yml`) runs golangci-lint v2.15 (`.golangci.yml`, includes gosec) and
govulncheck first; tests and the release build only run once both pass. It also runs weekly.
Locally, a golangci-lint built with an older Go refuses this module; run
`GOTOOLCHAIN=go1.27.4 go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 run ./...`.

Tests run every command against an in-process fake of the StringBird API
(`internal/cli/fake_api_test.go`) and build and run the binary itself (`cmd/sb/main_test.go`).

## Rules

- Naming: `StringBird` where people read the name (help text, docs); `stringbird` in
  identifiers (domains, binary, env vars, `stringbird.yaml`). Never "String Bird". GitHub
  names stay `string-bird` (org, repos, module paths, Action `uses:`).
- Words: the glossary (`string-bird-api/GLOSSARY.md`) in help text, output, comments and docs:
  base language (not base locale or source), translate run (not job or machine translation),
  revision (not change set), awaiting approval. `locale` stays in flags and identifiers where it
  holds a code (`--locale de`).
- The CLI follows the API's contract (`string-bird-api/docs/api.md`): routes, fields, error
  codes. When the API renames something, `internal/api`, the fake API and the tests follow.
- `sb` never prompts outside a terminal, exits non-zero on any failure, and prefixes errors with
  `sb: `. Keep output lines stable: the README and the website quote them. A changed command,
  flag, config key or output line is breaking (`!`) and goes in the README.
- Releases: pushing a `vX.Y.Z` tag runs GoReleaser and moves the `v0` major tag the Action uses.
- Don't abstract until it's needed: duplicate until the third copy.
- Commits: [.claude/rules/commits.md](.claude/rules/commits.md), checked by a hook
  (`.claude/hooks/check-commit.mjs`, wired in `.claude/settings.json`).
- Docs: [.claude/rules/docs.md](.claude/rules/docs.md): what goes where, and update docs in
  the same commit as the change.

## Git

- Commits: one-line Conventional Commits ([.claude/rules/commits.md](.claude/rules/commits.md)).
- **Ask before every `git push`**, and before anything else that changes the remote: tags, force
  pushes, deleting branches, opening or merging pull requests.
  Tags publish a release, so never tag without asking. Committing locally is fine.
- Commits are signed (1Password SSH signing on the owner's machine), so a commit can wait for that
  approval.

## The other repos

All under `github.com/string-bird`, checked out side by side in `D:\Projects\string-bird`:

| Repo                    | What it is                                                     |
| ----------------------- | -------------------------------------------------------------- |
| `string-bird-api`       | Go API and worker: accounts, organizations, projects, strings, translate, releases, plans and billing |
| `string-bird-dashboard` | React app where people work (app.stringbird.io)                |
| `string-bird-cli`       | `sb` CLI and its GitHub Action                                 |
| `string-bird-js`        | JavaScript SDKs that load releases from the CDN                |
| `string-bird-website`   | Astro marketing site: home, developers, pricing, blog          |
| `string-bird-infra`     | Terraform for Cloudflare, run in HCP Terraform                 |
| `renovate-config`       | Shared Renovate preset every repo extends                      |

## Docs

| Read when working on                                                  | File                                                                 |
| --------------------------------------------------------------------- | -------------------------------------------------------------------- |
| Commands, flags, config keys, env vars, error codes people see        | [README.md](README.md)                                               |
| `sb init`, `sb push`, `sb pull`: files, formats, import and export    | [docs/features/sync.md](docs/features/sync.md)                       |
| `sb translate`, `sb approve`, `sb status`, `sb keys`                  | [docs/features/translate-and-approve.md](docs/features/translate-and-approve.md) |
| `sb release`, `sb env`: create, promote, roll back, diff              | [docs/features/releases-and-environments.md](docs/features/releases-and-environments.md) |
| `stringbird.yaml`, overrides, API keys, the API client, `sb api`      | [docs/features/configuration-and-authentication.md](docs/features/configuration-and-authentication.md) |
| The GitHub Action, install scripts, releasing `sb`                    | [docs/features/github-action.md](docs/features/github-action.md)     |
| API routes, fields, error codes, API key access                       | `string-bird-api/docs/api.md`                                        |
| Product words                                                         | `string-bird-api/GLOSSARY.md`                                        |
