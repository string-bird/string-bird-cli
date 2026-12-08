# Configuration and authentication

How `sb` knows which organization, project and files to work on (`stringbird.yaml`, flags,
environment variables), how it authenticates (an API key), and how it talks to the API (the
client in `internal/api`, and `sb api` for any route).

## Purpose

One committed file keeps every developer and CI job on the same project and paths, while the
secret stays out of the repository. One client gives every command the same authentication,
retries and error messages.

## Behavior and rules

- **`stringbird.yaml`** holds `org_id`, `project_id` (`prj_…`), `files` (path with `{locale}`),
  and optionally `format` (`json` or `i18next`) and `structure` (`flat` or `nested`). Unknown
  fields are errors. An `api_key` field is refused: the key never goes in the file. The README's
  [Configuration](../../README.md#configuration) section lists each field.
- **Overrides.** `--org` / `STRINGBIRD_ORG_ID`, `--project` / `STRINGBIRD_PROJECT_ID`, `--files`;
  flag, then environment variable, then the file. With overrides covering what a command needs,
  no file is needed. `--config` (`-c`) reads another file.
- **What each command needs.** Every command needs `org_id`; project commands `project_id`;
  `push` and `pull` also `files`. A missing value is named with the flag that sets it.
- **API key.** From `STRINGBIRD_API_KEY` or `--api-key`. Each key belongs to one project and has
  access per area (strings, translations, releases, environments, settings); it never reaches
  members, settings or billing (`api_key_not_allowed`).
- **API URL.** `https://api.stringbird.io`, or `STRINGBIRD_API_URL` (local or staging APIs).
- **`sb api <path>`** calls any route the key can reach: a path is relative to the project
  unless it starts with `/v1/`, where `{org}` and `{project}` are filled in. `-f`/`-F` fields
  become query parameters for GET and DELETE and a JSON body otherwise; `--input` sends a file;
  `-i` prints the status and headers; an error status exits with 1.
- **Errors** read `sb: <what failed>: <code>: <message> (HTTP <status>)`; scripts and people
  branch on the code. `sb` exits non-zero on any failure and never prompts outside a terminal.

## How it works

- **Parts.** `internal/config` (parse, validate, encode `stringbird.yaml`), `internal/cli/root.go`
  (global flags, merging overrides, building the client), `internal/api/client.go` and
  `error.go`, `internal/cli/apicmd.go`.
- **Loading.** `loadProject` merges the file with the overrides, validates them for what the
  command needs, checks the project ID's shape (`prj_` + 26 characters) before any request, and
  returns a client bound to the organization and project.
- **Client.** Every request sends `Authorization: Bearer <key>` and `User-Agent: sb/<version>`.
  A `429` is retried up to 3 times, waiting what `Retry-After` says (at most a minute). Any
  other non-2xx answer becomes an `*api.Error` with the API's `code`, `message` and, for
  `invalid_import`, its problems; an answer not in the API's error shape (a proxy) becomes
  `http_<status>` with the start of the body. The HTTP timeout is 5 minutes, for large imports.
- **Why no config for the key or URL.** A committed file must never hold a secret, and the
  production URL is the default so nobody has to set it; `--api-url` was dropped for the
  environment variable alone.

## Edge cases

- A `files` value starting with `{` must be quoted in YAML; `sb` says so when parsing fails.
- A project ID that is a name, slug or old UUID is refused with a pointer to `sb projects list`;
  an unknown ID lists the projects the key can see.
- In Git Bash on Windows, arguments starting with `/` are rewritten to Windows paths; `sb api`
  detects that and says to drop the leading slash or set `MSYS_NO_PATHCONV=1`.

## Related

- API key access per area: `string-bird-api/docs/api.md` and
  `string-bird-api/docs/features/api-keys.md`.
- README: [Configuration](../../README.md#configuration),
  [Authentication](../../README.md#authentication),
  [Troubleshooting](../../README.md#troubleshooting).
- Glossary: API key, Organization, Project, ID.
