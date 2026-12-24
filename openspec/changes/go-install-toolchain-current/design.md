# Design: go-install-toolchain-current

## Context

See `proposal.md` §Why for the user-visible failure. The mechanics that shape
this design, verified against the go1.27.5 toolchain source and the current
tree:

- **Why a go1.26-built binary cannot analyze a `go 1.27` module.**
  `go/packages` type-checks the target module with the **vibe-check binary's
  own linked `go/types`**. Before checking, `go/types` compares the target
  module's `go` directive (`check.conf.GoVersion`, resolved by the loader)
  against `go_current` — the version the *application* was built with — and
  fails every package with the TooNew error
  `package requires newer Go version goX (application built with goY)`
  (`go/types/check.go:321` in go1.27.5). Those errors land in
  `pkg.Errors` via go/packages, so they are visible to the adapter — they
  already reach the user today as `firstLoadError` output.

- **Why `go install` built a stale binary.** go.mod currently reads
  `go 1.26.0` with `toolchain go1.27.5`. A module-version install on a host
  whose toolchain is go1.26.x satisfies the permissive `go` line, so the build
  proceeds with go1.26.x; environments that pin `GOTOOLCHAIN=local` (the
  observed mise case from issue #193) ignore the `toolchain` directive
  silently. The release binary is built by CI with go1.27.5 — hence "same
  version, two different results".

- **The neighboring failure this design must not confuse.** There are two
  distinct staleness errors, with different remedies. When the *host
  toolchain* is older than the target module, the go command itself fails at
  load time with
  `go: go.mod requires go >= 1.27 (running go 1.26.5; GOTOOLCHAIN=local)`
  (observed live; the documented hermetic-toolchain trade-off — its remedy is
  installing a compatible local toolchain). When the *vibe-check binary* is
  older than the target module, the binary's own go/types fails with the
  TooNew signature above — its remedy is reinstalling or using a release
  binary. Only the second is in scope. The first must keep its existing
  behavior untouched.

- **Where the fatal error is built.** `Adapter.Analyze` wraps the
  `errTotalLoadFailure` sentinel (`internal/goadapter/adapter.go:114`) with
  remediation — `run 'go build ./...'` / `go mod download` — plus
  `firstLoadError(pkgs, modulePath)`. `adapter_test.go:435` asserts
  `errors.Is(err, errTotalLoadFailure)`; this contract must keep holding.
  `cmd/vibe-check/analyze.go` then wraps with `analyze: %w` (producing the
  observed doubled `analyze: analyze:` prefix).

- **What is already right.** `golang.org/x/tools` v0.54.0 reads Go 1.27 export
  data; `TestAdapter_Go127Module` plus its CI grep-guard
  (`.github/workflows/ci.yml` "Test loading a Go 1.27 module") already prove
  the suite analyzes a `go 1.27` fixture under Go 1.27. CI installs toolchains
  via `go-version-file: go.mod`; the `toolchain` line runs the suite on
  go1.27.5. `internal/goadapter/env_test.go` pins the forced
  `GOTOOLCHAIN=local` subprocess environment.

- **README state.** An Install section with a `go install` example pinned to
  `@v0.2.0` and a "Pre-built binaries" subsection (added 2026-10-04, before
  issue #193 was filed). The acceptance criterion "README mentions release
  binaries" is already met; the gap is the toolchain story and the stale
  example pin.

## Goals / Non-Goals

**Goals:**

- A module-version `go install` can no longer produce a binary whose
  `go/types` is too old for Go 1.27 modules.
- The stale-binary failure produces one actionable error naming both versions
  and both remediation paths, replacing advice that does not apply.
- README install guidance matches the new reality and cannot reproduce the bug.
- Zero behavior change elsewhere: hermetic `GOTOOLCHAIN=local` forcing, exit
  codes, JSON schema, metric semantics.

**Non-Goals:**

- No change to `GOTOOLCHAIN=local` forcing in `packageEnv()` (explicitly
  requested; `env_test.go` keeps guarding it).
- No toolchain negotiation in `analyze` — no go.mod parsing, no download
  behavior, no `GOTOOLCHAIN=auto` override. The binary either can or cannot
  type-check the module; we improve the message, not the mechanism.
- No fix for the doubled `analyze: analyze:` CLI error prefix (pre-existing
  cosmetic wart; the issue quotes it without complaint).
- No special handling of a *partial* build whose warnings include the TooNew
  signature: the TooNew check is per-package but keyed on the module-wide `go`
  directive, so a target module that trips it fails everywhere at once; the
  partial case is not an observed configuration, and its warnings already
  carry the verbatim message.
- No changes to ripwire adapters (their subprocess is ripwire, not
  go/packages), `metrics/`, CI workflows, or `coverage-floors.json`.

## Decisions

### D1 — Raise the `go` directive to `1.27.0`; keep `toolchain go1.27.5`

The `go` line is the only go.mod directive that GOTOOLCHAIN-pinned environments
cannot silently ignore: under `GOTOOLCHAIN=auto` the go command switches to a
toolchain that satisfies it; under `GOTOOLCHAIN=local` the install fails with
`go.mod requires go >= 1.27.0`. Either way, no silently-stale binary — which the
`toolchain` directive alone did not deliver (observed: mise built v0.5.0 with
go1.26.5 despite `toolchain go1.27.5`). This is the remedy gaze v2.9.0 took.

`1.27.0` rather than `1.27.5`: the `go` line is a *minimum*, and go1.27.x
toolchains share a major.minor language/export-data compatibility boundary —
any of them produces a binary whose `go_current` is go1.27, able to analyze
`go 1.27` modules. Pinning the patch (1.27.5) would needlessly reject
go1.27.0–1.27.4 builders. The `toolchain` line stays as the dev/CI default
(CI's `go-version-file` flow and the ci.yml comment about it remain true).

Alternatives rejected: raising only the `toolchain` line (silently ignorable —
that is the bug); dropping the `toolchain` line (CI and contributor flow
already rely on it; keeping it preserves the go1.27.5 dev default).

Maintenance obligation (recorded in the spec): every Go minor release that
vibe-check should analyze requires raising this floor again; between bumps, the
D2 error message carries users over the gap.

### D2 — Detect the TooNew signature in the adapter; dedicated error wrapping both sentinels

**Detection** — a pure helper in `internal/goadapter` (alongside
`firstLoadError`, which it mirrors in style) scans *all* loaded packages'
`Errors` for the go/types TooNew signature with a regexp like
`requires newer Go version (go[0-9.]+) \(application built with (go[0-9.]+)\)`.
It must scan everything, not just the first error, because the TooNew message
need not be the first recorded error. First match wins; returns
`(moduleGo, binaryGo string, found bool)`. The same signature covers the
per-file variant (`file requires newer Go version …`). Unit-tested with
synthetic `packages.Package` values, per the `TestFirstLoadError` pattern
(TC-006 table-driven, no subprocess).

**Error construction** — on the total-load-failure path, when detection hits,
return an error that wraps **both** `errTotalLoadFailure` and a new
`errToolchainTooOld` sentinel (multi-`%w`, Go 1.20+): the mismatch *is* a total
load failure, so the existing `errors.Is(err, errTotalLoadFailure)` contract
(`adapter_test.go:435`) keeps holding while a distinct sentinel gives consumers
and tests a precise predicate. The message names the module's required version
(captured from the signature), the binary's build version (from
`runtime.Version()`, which is more precise than the signature's major.minor
text), and both remediation paths:

```
analyze: total load failure: the analyzed module requires go1.27 or newer,
but this vibe-check binary was built with go1.26.5, so its type checker
cannot load the module's packages — reinstall the latest version
(go install github.com/zero-dot-force/vibe-check/cmd/vibe-check@latest) or
use a prebuilt release binary:
https://github.com/zero-dot-force/vibe-check/releases
```

The message builder takes `(moduleGo, binaryGo string)` as parameters so tests
do not depend on the test binary's own `runtime.Version()` (dependency
injection at the function boundary; the adapter supplies `runtime.Version()`).
Without a match, the existing generic remediation is emitted unchanged — the
signature only swaps *remediation text*, never failure classification, so a
false positive or a future message-text change can degrade UX but never
produce a wrong analysis. GoDoc on the new sentinel and helpers per CS-004.

Alternatives rejected:

- *CLI-level interception* (`cmd/vibe-check` maps a typed adapter error to user
  guidance): the adapter already owns remediation text (the generic advice
  lives there today); moving one message to the CLI would split that ownership
  and add a new CLI↔adapter error contract for no gain.
- *Fail-fast pre-check* (parse the target's go.mod `go` directive with
  `golang.org/x/mod/modfile` and compare against `runtime.Version()` before
  loading): duplicates go/types' own authoritative check and drags in go.mod
  parsing edge cases (workspaces, nested modules, malformed files) the loader
  already handles; the go command's `go list` also reports toolchain-version
  errors of its own that a pre-check would have to classify. Detection over
  already-collected errors is one regexp and cannot misclassify a loadable
  module as unloadable.

### D3 — README: tell the toolchain story; stop pinning the past

Keep the existing "Pre-built binaries" subsection untouched. In the
`go install` paragraph, add the toolchain fact and failure mode: the module's
`go` line means `go install` needs a Go 1.27+ toolchain (auto-switch under
`GOTOOLCHAIN=auto`, loud failure under `GOTOOLCHAIN=local`), and a binary built
with an older toolchain fails on newer modules with the dedicated
reinstall-or-release-binary error. Replace the `@v0.2.0` example pin with
`@latest` plus a one-line note that pinning an exact tag gives reproducible
installs — a hard-coded old pin in the example is precisely what steered users
into the stale-binary trap. Add one sentence to the Usage section's existing
GOTOOLCHAIN note pointing at the new error. Add a `CHANGELOG.md` entry (the
AGENTS.md documentation gate; this is a user-facing fix).

### D4 — No CI or workflow changes

`setup-go`'s `go-version-file: go.mod` continues to resolve the same
toolchain; the `TestAdapter_Go127Module` grep-guard already proves Go 1.27
analysis runs in CI; coverage floors need no edits (no new packages, and the
new tests can only raise `internal/goadapter` coverage, which the tighten-only
ratchet accepts).

## Risks / Trade-offs

- [go/types changes the TooNew message text in a future Go release] → the
  phrasing is byte-identical in the go1.26.5 and go1.27.5 sources (verified:
  `go/types/check.go` in both toolchains); degradation is the existing generic
  error — never a wrong or missing analysis. Unit tests pin the current form so
  drift is caught on the next toolchain bump.
- [False-positive signature match] → only remediation wording changes; the
  error still wraps `errTotalLoadFailure`, exit code stays 2.
- [Raising the `go` line breaks contributors on Go < 1.27] → deliberate and
  loud (a go.mod version error at build time); CI already runs go1.27.5 via
  the toolchain line, so CI parity is unaffected.
- [`go install ...@latest` in the remediation could install a pre-floor
  release if read before the fix ships] → unavoidable for any fixed string;
  `@latest` resolves to the newest release, which after merge is
  toolchain-current; the README documents the same command.

## Migration Plan

Single change, no data or schema migration. Land as one PR on
`opsx/go-install-toolchain-current` closing #193. Rollback is two independent
reversals: revert the `go` directive line, and delete the detector + dedicated
error path (the generic remediation remains as the fallback).
