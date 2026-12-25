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

## D2: ripwire built from its tag, cached

The pin is fail-closed in `analyze` (`internal/ripwireadapter/version.go`):
it accepts only the `--version` line `ripwire 0.7.0 … built_from=5a3df04…`.
ripwire's Linux release assets report `0.7.0-dev … built_from=unknown`, for
0.7.0 through 0.7.3: the release workflow's Linux legs build in a container
whose checkout has no `.git`, so `cmake/version_stamp.cmake` stamps them as
builds of unknown provenance (redhat-et/ripwire#1110). The first version of
this change downloaded the checksum-verified asset, and the Python dogfood
showed `analyze` refusing it. Loosening the pin would weaken a protected
check, so it stays.

So on a cache miss the gate clones the `v<version>` tag (depth 1, outside the
workspace) and builds it with the runner's gcc 14 (`std::print` needs C++23
library support that the default gcc 13 lacks), Release, target `ripwire`.
A clone sitting exactly on the tag is stamped as the release, as a local
build of `v0.7.0` showed (`0.7.0 … built_from=5a3df049e`). The step checks
the `--version` line names the release before copying the binary into the
cached directory, so a bad build is never cached. `actions/cache` keys it by
ripwire version, runner OS and arch, so only a caller's first run (or a new
version) pays for the build, a few minutes. `analyze`'s own pin check still
verifies whatever is on `PATH`.

Once ripwire publishes correctly stamped Linux assets, the build can go back
to a checksum-verified download.

## D3: Trust model

Python and TypeScript analysis parses the caller's code with ripwire; it
doesn't build or run it. The ripwire build compiles ripwire's own source at its
release tag, fetched from github.com/redhat-et/ripwire; nothing of the
caller's checkout is built. The Go path is unchanged (`analyze` compiles the
module). The workflow still declares only `contents: read` and needs no
secrets.

## D4: Dogfood on the Python fixture

`internal/ripwireadapter/testdata/python` has a `pyproject.toml` and exists on
both the PR head and base, so a second dogfood job (`path:` that fixture, no
other inputs) exercises detection, the ripwire install, both analyses and the
gate on every code PR. Advisory, like the Go dogfood.
