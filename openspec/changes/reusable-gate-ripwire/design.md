# Design

## D1: Detect in the workflow, mirroring detectLanguage

The setup steps must run before `analyze`, so the workflow can't ask the
binary which language it will pick. The Language step reimplements
`cmd/vibe-check/detect.go`'s order in bash over the head checkout's `path`:
`go.mod`; `pyproject.toml`, `setup.py`, `setup.cfg`; `tsconfig.json`; then a
recursive, case-insensitive count of `.py` against `.ts`/`.tsx` files, a tie
(including zero of both) going to Go. Unreadable subtrees are skipped, as
`detectLanguage` skips them. `analyze` still detects the language itself; the
step only chooses what to install. Should the two ever disagree, the analysis
fails visibly (no toolchain, or no ripwire): the gate never passes on a wrong
guess. A `language` input overrides detection for the rare tree where the
guess is wrong.

## D2: ripwire from its release, checksum-verified

The pin is fail-closed in `analyze` (`internal/ripwireadapter/version.go`), so
the gate installs exactly one release, named by `ripwire-version`, from
`github.com/redhat-et/ripwire/releases/download/v<version>/`. The asset is
`ripwire-<version>-linux-x64.tar.gz` (the job runs on `ubuntu-latest`), and its
`.sha256` sibling is filtered to the asset's own line before `sha256sum
--check`, so an empty or foreign checksum file fails the step rather than
checking nothing (the same rule as the vibe-check install). The binary is
unpacked under `RUNNER_TEMP`, smoke-tested with `--version`, and its directory
appended to `GITHUB_PATH`.

The default `0.7.0` is the version vibe-check releases up to v0.5.0 accept.
A future release that moves its ripwire pin moves this default in the same
change; a caller pinning an older `version` can pass `ripwire-version`.

## D3: Trust model

Python and TypeScript analysis parses the caller's code with ripwire; it
doesn't build or run it. The Go path is unchanged (`analyze` compiles the
module). The workflow still declares only `contents: read` and needs no
secrets.

## D4: Dogfood on the Python fixture

`internal/ripwireadapter/testdata/python` has a `pyproject.toml` and exists on
both the PR head and base, so a second dogfood job (`path:` that fixture, no
other inputs) exercises detection, the ripwire install, both analyses and the
gate on every code PR. Advisory, like the Go dogfood.
