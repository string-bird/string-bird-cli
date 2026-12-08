# GitHub Action, install and releasing sb

This repository is also a GitHub Action, `string-bird/string-bird-cli@v0`, that installs `sb`
on a runner. The same install scripts serve people and other CI systems, and GoReleaser builds
every release of `sb`.

## Purpose

CI is where `sb` runs most: push the base language's file on merge, gate releases on
`sb status --min`, publish to staging. Installing it should be one step, pinned or latest, on
Linux, macOS and Windows runners, and checked against the release's checksums.

## Behavior and rules

- **The Action** takes `version` (a release tag like `v0.1.0`, default `latest`), installs `sb`
  into the runner's temp folder, adds it to `PATH`, and outputs the installed `version`. It runs
  nothing else: the workflow runs `sb` with `STRINGBIRD_API_KEY` from its secrets. The README's
  [GitHub Actions](../../README.md#github-actions) section has example workflows.
- **`@v0`** follows the latest `v0.x.y` release: each release moves the `v0` tag. Pre-releases
  (a tag with `-`) don't move it.
- **Install scripts.** `install.sh` (macOS, Linux, Git Bash) and `install.ps1` (Windows) take
  `SB_VERSION` and `SB_INSTALL_DIR`, find the latest release without the GitHub API (by
  following the `releases/latest` redirect), and check the archive against `checksums.txt`
  before installing. Also: Homebrew (`string-bird/tap/sb`), Scoop (`string-bird/scoop-bucket`),
  `go install`.
- **Provenance.** Every release's archives carry signed build provenance
  (`gh attestation verify`).

## How it works

- **Parts.** `action.yml` (a composite action that runs `install.sh`), `install.sh`,
  `install.ps1`, `.goreleaser.yaml`, `.github/workflows/release.yml`, `.github/workflows/ci.yml`.
- **Releasing `sb`.** Pushing a `vX.Y.Z` tag runs the release workflow: tests, then GoReleaser
  builds Linux, macOS and Windows binaries for amd64 and arm64 with the version in
  `main.version`, publishes the GitHub release with `checksums.txt` and a changelog from the
  commit messages, updates the Homebrew cask and Scoop manifest (only when their tokens are
  set), attests the archives, and moves the major tag. Tags are created only by the owner.
- **Version.** `sb --version` prints the version from `-ldflags`, or the module version for
  `go install` builds, or `dev`.
- **CI.** `ci.yml` runs golangci-lint and govulncheck, then tests and a snapshot release build,
  on pushes, pull requests and weekly.

## Edge cases

- `version: latest` resolves at run time; pin a version for reproducible workflows.
- An unknown tag, unsupported OS or architecture, or a checksum mismatch fails the install with
  `install.sh: …` and a non-zero exit.
- Without `HOMEBREW_TAP_TOKEN` or `SCOOP_BUCKET_TOKEN` the release still publishes, without that
  channel.

## Related

- README: [Installation](../../README.md#installation),
  [Continuous integration](../../README.md#continuous-integration).
- Commit messages make the changelog: `.claude/rules/commits.md`.
- The commands CI runs: [sync.md](sync.md), [translate-and-approve.md](translate-and-approve.md),
  [releases-and-environments.md](releases-and-environments.md).
