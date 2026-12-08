# Releases and environments

`sb release` creates, promotes, lists and compares releases, and `sb env` lists and creates
environments. Developers and CI use them to publish approved translations to the CDN apps read.

## Purpose

Apps never call the API: they read an environment's manifest and release files on the CDN. A
release is a fixed snapshot, so what staging was tested with is byte for byte what production
gets on promotion, and rolling back is pointing at an older release.

## Behavior and rules

- **`sb release create`** snapshots the project's approved translations as the next version
  (`v1`, `v2`…) in the project's file format, with an optional `--note`. `--env` points that
  environment at it in the same call. With `--wait` it polls every 2 seconds until the release
  is published, and fails if publishing fails; `--timeout` (default 5m) bounds the wait.
- **`sb release promote <environment>`** points an environment at the release another serves
  (`--from staging`) or at one by version, ID or environment name (`--release v12`). Nothing is
  rebuilt. An older release is a rollback.
- **`sb release list`** shows releases newest first (`--limit`, 1 to 200, default 20) with the
  environments each is live in. **`sb release diff <release>`** shows keys added, changed and
  removed per language against the release before or `--against` another; `--stat` counts only.
- **`sb env list`** shows each environment and its release; **`sb env create <name>`** adds one
  with no release yet.
- A release reference is a version (`12`, `v12`), a release ID (`rel_…`), or an environment name
  for the release it serves.
- The API key needs Releases: write to create, Environments: write to promote, create an
  environment or create straight into one; a key limited to some environments may only release
  into and promote those (`environment_not_allowed`).

Output, quoted by the README and the website:

```
created v14 (412 keys, de, en, fr)
staging → v14
published v14
production → v14
v14 against v13
de: 1 added, 1 changed, 0 removed
created pr-42
```

## How it works

- **Parts.** `internal/cli/release.go` (create, promote, finding a release), `history.go` (list,
  diff), `env.go`; the client in `internal/api/release.go`.
- **Create.** `POST /releases` with `note` and `environment` answers a `pending` release; the
  API's worker writes the files to the CDN and the release becomes `published` or `failed`. With
  `--wait` the CLI polls `GET /releases/{id}`.
- **Promote.** `PUT /environments/{name}` with the release ID. `--from` reads
  `GET /environments` to find the release the other environment serves.
- **Find by version.** `GET /releases?before=<version+1>&limit=1`: the list is newest first, so
  the one release before the next version is that version, if it exists.
- **List and diff.** `GET /releases?limit=`, `GET /environments` for "live in", and
  `GET /releases/{id}/diff?against=`.

## Edge cases

- `nothing_to_release`: the project has no approved translations yet.
- A `--wait` that times out leaves the release publishing; `sb release list` shows how it ended.
- Promoting from an environment with no release yet, or a version that doesn't exist, fails
  before calling promote.
- A release's file format is the project's when it was made; changing the format applies to the
  next release.

## Related

- API: releases and environments in `string-bird-api/docs/api.md`; publish, manifest and private
  projects in `string-bird-api/docs/features/releases.md`.
- SDKs that read releases: `string-bird-js`.
- Glossary: Release, Environment, Manifest, Publish, Promote, Roll back.
- Gating a promotion on `sb status --min`: [translate-and-approve.md](translate-and-approve.md).
