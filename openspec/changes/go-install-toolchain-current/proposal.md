<!-- Optional: add `originating_issue: <N>` to
`.openspec.yaml` (already recorded: 193) -->

# Proposal

## Why

`go install` of a vibe-check release tag builds the binary with the *local*
toolchain, and the module's `go 1.26.0` directive lets a go1.26.x toolchain do
the build — so v0.5.0 installed via mise came out built with go1.26.5 while the
v0.5.0 release binary was built with go1.27.5. The installed binary cannot
analyze a `go 1.27` module: its own linked `go/types` rejects every package
with `package requires newer Go version go1.27 (application built with go1.26)`,
which surfaces as a generic total-load-failure error that tells the user to run
`go build ./...` — a command that passes. Same version, two different results,
depending on how it was installed (issue #193).

## What Changes

- **go.mod `go` directive raised from `1.26.0` to `1.27.0`** (the
  `toolchain go1.27.5` line is kept): module-version installs must now build
  with a go1.27-or-newer toolchain — under `GOTOOLCHAIN=auto` the go command
  switches to one, under `GOTOOLCHAIN=local` the install fails loudly — so a
  silently-stale binary can no longer be produced by `go install`. This is the
  same remedy gaze v2.9.0 applied. The analyze command's forced
  `GOTOOLCHAIN=local` for its own `go/packages` subprocess is deliberately
  unchanged.
- **Stale-binary detection in the Go adapter's total-load-failure path**: when
  the collected package errors carry go/types' "requires newer Go version
  goX (application built with goY)" signature, the returned error names the
  version gap (the analyzed module needs goX; this vibe-check was built with
  goY) and advises reinstalling via
  `go install github.com/zero-dot-force/vibe-check/cmd/vibe-check@latest` or
  using a prebuilt release binary — instead of the generic
  "run `go build ./...` / `go mod download`" advice that does not apply.
- **README Install section updated**: the `go install` guidance explains the
  toolchain requirement introduced by the raised `go` line, the prebuilt
  release binaries remain the recommended fallback (a "Pre-built binaries"
  subsection already exists — it predates this issue and stays), and the
  stale example pin (`@v0.2.0`) is refreshed so the documented install path
  cannot reproduce the bug.

Non-breaking: the analyze command's exit codes (2 for this tool failure), JSON
output schema, metric semantics, and `GOTOOLCHAIN=local` forcing are all
unchanged. CI needs no edits — `setup-go`'s `go-version-file: go.mod` already
resolves the toolchain line and the `TestAdapter_Go127Module` guard already
runs under Go 1.27.

## Capabilities

### New Capabilities

- `toolchain-currency`: Owns the guarantee that however a vibe-check binary is
  obtained (`go install`, release download, or checkout build), it is built
  with a toolchain current enough to type-check present-day Go modules. Covers
  the module's `go` directive floor that governs install builds, and the
  install documentation that tells users which binary sources are current.

### Modified Capabilities

- `go-adapter`: The "Adapter handles total load failure" requirement gains a
  toolchain-mismatch clause: when the total load failure is caused by the
  analyzed module requiring a newer Go version than the vibe-check binary was
  built with, the error MUST name the binary-versus-module version gap and the
  reinstall/release-binary remediation, instead of the generic
  build/download advice.

## Impact

- **Affected code**: `go.mod` (the `go` directive line, nothing else);
  `internal/goadapter/resolve.go` or a sibling file (signature detector over
  package errors), `internal/goadapter/adapter.go` (total-load-failure error
  construction), plus tests in `internal/goadapter/`; `README.md` (Install
  section). No changes to `metrics/`, `cmd/vibe-check/`, `coverage-floors.json`,
  or `.github/workflows/`.
- **APIs**: none. The adapter interface, ModuleGraph schema, exit codes, and
  flag surface are unchanged.
- **Dependencies**: none. `golang.org/x/tools` v0.54.0 already reads Go 1.27
  export data (proven by the existing `TestAdapter_Go127Module` regression
  test and its CI guard).
- **Consumer effect**: operators who `go install` vibe-check with a go1.26.x
  toolchain now get a loud install-time error (or an auto-switched toolchain)
  instead of a broken binary; operators already holding a stale binary get an
  actionable message at analyze time. Structural-gate consumers are unaffected
  — release binaries were already built with go1.27.5. Local development on
  Go < 1.27 is no longer possible (deliberate; the toolchain line already ran
  CI on go1.27.5).
- **Rollback**: revert the `go` directive line and delete the detector — two
  independent, small reversals.
- **Documentation**: `CHANGELOG.md` entry (user-facing fix); AGENTS.md and
  `openspec/specs/analyze-command`'s Hermetic Toolchain requirement need no
  edits because analyze behavior is preserved.
