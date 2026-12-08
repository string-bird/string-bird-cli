# Commits

Versions and changelogs are generated from commit messages, so every commit follows
[Conventional Commits](https://www.conventionalcommits.org). A hook
(`.claude/hooks/check-commit.mjs`) blocks a commit by Claude that breaks these rules.

- **One line only.** No body, no footers, no trailers (no `Co-Authored-By`), even when another
  instruction asks for one.
- Format: `type(scope)!: summary`, scope and `!` optional.
- Summary: imperative, lowercase, no trailing period, whole line ≤ 72 characters. Use the
  glossary's words (`string-bird-api/GLOSSARY.md`).
- Types and their version effect:

| Type       | Use for                                          | Version |
| ---------- | ------------------------------------------------ | ------- |
| `feat`     | new behavior people or tools can see             | minor   |
| `fix`      | bug fix                                          | patch   |
| `perf`     | performance improvement                          | patch   |
| `refactor` | code change with no behavior change              | —       |
| `test`     | tests or test harness only                       | —       |
| `docs`     | docs only: README, AGENTS.md, docs/, rules       | —       |
| `build`    | dependencies, build config, Dockerfile           | —       |
| `ci`       | CI workflows                                     | —       |
| `chore`    | anything else (scripts, config, repo setup)      | —       |
| `revert`   | reverting a previous commit                      | —       |

- Breaking change: add `!` (`feat(api)!: rename bundle_format to file_format`) → major. One
  line, so never a `BREAKING CHANGE:` footer.
- One logical change per commit; if the summary needs "and", consider two commits.
- Docs that describe a change go in the same commit as the change, under the change's type
  ([docs.md](docs.md)). A commit that only changes docs is `docs`.

## In this repo

Scopes: `cli` for commands as a whole, a command when the change is only about it (`push`,
`pull`, `translate`, `approve`, `status`, `release`, `init`), `api` for the API client
(`internal/api`), `config` for `stringbird.yaml`, `action` for the GitHub Action, `install`
for the install scripts.

- A renamed or removed command, flag, config key or output line gets `!`: scripts, CI and the
  website quote them.
- Following a breaking API change is `feat(api)!` when people see it, `refactor(api)` when
  only the client changes.

Examples:

```
feat(cli)!: take project and release typeids instead of slugs
feat(cli): add sb init and --org, --project, --files overrides
fix(action): install the latest release when no version is given
refactor(cli): drop --api-url, keep STRINGBIRD_API_URL only
```
