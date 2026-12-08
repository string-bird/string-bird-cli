# Translate and approve

`sb translate` starts a translate run, `sb approve` approves what it wrote, and `sb status` and
`sb keys list` show what still needs work. Developers and CI use them to get every language
ready for a release without opening the dashboard.

## Purpose

New base text leaves strings missing or outdated in every other language. Translate fills them
with AI; a person approves the result before releases include it. From CI, `sb status --min`
blocks a release or promotion until every language is ready.

## Behavior and rules

- **`sb translate`** starts a translate run for the project. `--scope` is `missing` (default:
  no translation yet), `outdated` (what AI wrote against older base text) or `needed` (both);
  `--locale` limits the languages (default every language but the base). Results are saved
  awaiting approval and never replace a person's translation. Nothing to translate is not an
  error. Without `--wait` it prints the run's ID and returns; with `--wait` it polls every 2
  seconds, prints progress to stderr, then the result and every string that failed, and exits
  with 1 if the run didn't complete or any string failed. `--timeout` (default 30m) bounds the
  wait. `--json` prints the run as the API returns it.
- **`sb approve`** approves translations awaiting approval: by `--locale`, by `--run` (what one
  translate run wrote), or both; `--prefix` narrows either. Outdated ones are skipped and
  counted.
- **`sb status`** counts, per language, keys missing, outdated and awaiting approval
  (`UNAPPROVED`), and the share ready (translated, approved, up to date: what a release ships).
  A key both outdated and awaiting approval counts once against ready. `--min` exits with 1 when
  any language is below it.
- **`sb keys list`** lists keys with their base text, and another language's text with
  `--locale`; `--missing`, `--outdated` and `--unapproved` list the keys needing work in one
  language. `--prefix` and `--limit` narrow it.
- The API key needs Translations: write to translate and approve, Translations: read for status
  and other languages' text, Strings: read for `sb keys list`. Translate must be on for the
  organization, with words left this month on its plan.

Output, quoted by the README and the website:

```
started run run_01jeg...: 3 strings (de, fr)
completed: 3 translated, 0 failed
Review and approve: sb approve --run run_01jeg...
approved 12, skipped 1 outdated
approved 0: the run saved nothing
LOCALE  READY  MISSING  OUTDATED  UNAPPROVED
257 keys, base language en
```

## How it works

- **Parts.** `internal/cli/translate.go` (translate and approve), `status.go`, `keys.go`; the
  client's `StartTranslateRun`, `TranslateRun`, `Approve` (`internal/api/translate.go`) and
  `Keys` (`internal/api/keys.go`).
- **Translate.** `POST /translate-runs` with `scope` and `locales` answers `202 {"run":…}`; the
  run is a background job in the API's worker. The CLI polls `GET /translate-runs/{runID}`
  rather than following its event stream, which keeps it simple in CI. A run's states are
  `queued` → `running` → `completed`, `failed` or `cancelled`.
- **Approve by run.** `sb approve --run` fetches the run and sends its `revision_id` to
  `POST /translations/approve` (with `locale` and `prefix` if given), so only what that run
  wrote and nobody changed since is approved. A run that saved nothing has no revision, and
  `sb approve` says so without calling approve.
- **Status.** One `GET /keys` for the total, then per language one `GET /keys` per status
  (`missing`, `outdated`, `unapproved`), following the pages (500 keys a page). The API's
  `unapproved` filter is the glossary's "awaiting approval"; the flag, column and JSON field keep
  the API's name.

## Edge cases

- `nothing_to_translate` prints `Nothing to translate.` and exits 0.
- `translate_disabled` (Translate off, or no access), `translate_budget_exhausted` (this month's
  words used up; a run that hits the limit stops and keeps what's done) and `ai_unavailable` (no
  AI provider and no AI keys of the organization's own) come back as errors with their code.
- A `--wait` that times out leaves the run going; `sb approve --run` works on it later.
- Approving skips outdated translations: translate them again (`--scope outdated`) first.
- `sb status` with no other languages shows no rows and passes any `--min`.

## Related

- API: translate runs and `POST /translations/approve` in `string-bird-api/docs/api.md`; how
  Translate works in `string-bird-api/docs/features/translate.md`; states in
  `string-bird-api/docs/features/strings-and-revisions.md`.
- Glossary: Translate, Translate run, Awaiting approval, Approved, Outdated, Missing, Revision.
- Releases ship only approved translations: [releases-and-environments.md](releases-and-environments.md).
