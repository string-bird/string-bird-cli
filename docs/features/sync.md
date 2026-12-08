# Sync: init, push, pull

`sb init`, `sb push` and `sb pull` keep a codebase's translation files and a StringBird project
in step: developers push the base language's file, and pull every language's translations back.

## Purpose

An app's strings start in its code, as one JSON file per language. Translators work in the
dashboard, AI translates, and the app needs the result back as files. Sync moves files both
ways through the API's import and export, so neither side is edited by hand twice.

## Behavior and rules

- **`sb init`** writes `stringbird.yaml` (see
  [configuration-and-authentication.md](configuration-and-authentication.md)). With an API key
  it lists the projects the key can see to pick from (one is picked on its own) or checks the
  one given with `--project`; without one it takes the ID as given. It suggests the files path
  from the base language's files it finds, and guesses the file format from that file. It never
  prompts outside a terminal, and won't replace an existing file without `--force`.
- **`sb push`** imports files. By default only the base language's file: new keys are added and
  changed base text is saved, which makes the other languages' translations outdated.
  `--translations` also pushes every other project language whose file exists (missing files
  are skipped with a note); `--locale` names the languages instead and a missing file is then an
  error. `--skip-existing` only fills in missing translations. `--delete-missing` deletes keys
  the base language's file lacks, and works only when the base language is pushed. `--dry-run`
  saves nothing and lists every key added, changed and deleted.
- **`sb pull`** exports every project language (or the ones named) and overwrites its file,
  creating folders as needed. Translations awaiting approval are left out unless
  `--include-unapproved`; `--fallback` fills gaps from the fallback chain (`de-AT` → `de` →
  base language). Keys the file format can't express are left out with a warning.
- What a run may do depends on the API key's access: Strings write to add or delete keys,
  Translations write to change texts, Translations read to pull. The README's
  [Authentication](../../README.md#authentication) table has the full list.

Output, quoted by the README and the website:

```
dry run en (src/locales/en.json): 1 key added, 1 updated, 1 key deleted, 40 unchanged
pushed en (src/locales/en.json): 1 key added, 40 unchanged
skip fr: src/locales/fr.json not found
pulled de → src/locales/de.json
warning: de: 2 keys the format can't express were left out: cart.items, cart.total
```

## How it works

- **Parts.** `internal/cli/init.go`, `push.go`, `pull.go`; the client's `Import` and `Export`
  (`internal/api/files.go`); the files path from `internal/config`.
- **Push.** `sb push` loads the config, fetches the project (base language and languages),
  orders the languages base first so new keys exist before their translations arrive, and
  sends each file as the raw body of `POST /import` with `locale`, `format`, `dry_run`,
  `skip_existing` and `delete_missing`. The server parses and validates the file; the CLI never
  parses translation files itself, so formats behave the same in the CLI and the dashboard.
  Each real import is one revision in the project's activity (its `revision_id` comes back,
  `null` when nothing changed).
- **Pull.** `sb pull` calls `GET /export` per language with the config's `format` and
  `structure`, writes the body as is, and reads `X-Skipped-Keys` for the warning.
- **Init.** `detectFiles` walks up to a few folders deep for files named after the base
  language (`en.json`, `en/translation.json`) and turns each into a pattern with `{locale}`,
  ranking patterns that match more languages first. `guessFormat` picks `i18next` when the file
  has `{{name}}` interpolation or `_one`/`_other` plural keys, `json` (ICU) otherwise.
- **Paths.** `{locale}` in `files` becomes the locale code. A path in `stringbird.yaml` is
  relative to that file; a `--files` path to the working directory.

## Edge cases

- A file with any bad entry (broken ICU, a key that is also another key's prefix, a non-string
  value) is rejected whole with `invalid_import`; `sb push` prints each problem and stops before
  the next language, so earlier languages stay pushed.
- A push that would go over the plan's string limit fails with `plan_limit_reached` and saves
  nothing, dry runs included.
- `--delete-missing` with `--locale` naming only other languages is refused before any request.
- Base language codes match ignoring case (`en-US` and `en-us`).
- Pushing translation files overwrites what translators changed in the dashboard; the README
  says to push the base language's file and pull the rest.

## Related

- API: `POST /import`, `GET /export` in `string-bird-api/docs/api.md`; how import and export
  work in `string-bird-api/docs/features/import-and-export.md`.
- Glossary: Push, Pull, Import, Export, Base language, File format, Revision.
- Config and keys: [configuration-and-authentication.md](configuration-and-authentication.md).
