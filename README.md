# Vibe-Check

Vibe-Check is a design-quality and architectural-metrics tool for Go, Python, and
TypeScript. It computes the Martin package-coupling metrics suite — afferent coupling
(Ca), efferent coupling (Ce),
instability, abstractness, and distance from the main sequence — plus LCOM4 cohesion and
circular-dependency detection, and emits the results as JSON.

## Install

```bash
go install github.com/zero-dot-force/vibe-check/cmd/vibe-check@latest
```

`@latest` resolves to the newest published release; pin an exact tag instead when you
need a reproducible install. When a binary is built this way (without release
`ldflags`), `--version` falls back to the toolchain's build info so it still reports a
meaningful module version (commit and build date may show as `none`/`unknown` for
module-cache installs).

Building vibe-check requires a Go toolchain at least as new as its own `go`
directive — Go 1.27 or newer. Under `GOTOOLCHAIN=auto` (Go's default), the go
command switches to a suitable toolchain automatically; under `GOTOOLCHAIN=local`,
the install fails with `go.mod requires go >= 1.27.0` instead of producing a binary.
A binary built with an older toolchain fails on newer modules with an error that
names the version gap and advises reinstalling the latest version or using a
prebuilt release binary.

### Pre-built binaries

Download the latest binary for your platform from
[GitHub Releases](https://github.com/zero-dot-force/vibe-check/releases).

Binaries are available for linux, darwin, and windows on amd64 and arm64.
Each release includes a `checksums.txt` file for artifact verification.

**macOS users**: downloaded binaries are not notarized. If Gatekeeper blocks
the binary, right-click → Open in Finder, or run:

```bash
xattr -d com.apple.quarantine ./vibe-check
```

To build from a checkout instead:

```bash
go build ./cmd/vibe-check
```

## Usage

```bash
vibe-check analyze [path]
```

`analyze` takes a single optional path to a project directory and defaults to the
current directory (`.`). The project's language is detected from its markers (`go.mod`
→ Go, `pyproject.toml`/`setup.py`/`setup.cfg` → Python, `tsconfig.json` → TypeScript;
markerless trees fall back to a `.py` vs `.ts`/`.tsx` file census, with ties defaulting
to Go) and routed to the matching adapter. It writes the analysis as JSON to stdout,
or to a file with `--output`/`-o`.

Go analysis forces `GOTOOLCHAIN=local` for its internal `go/packages` subprocess, so
it never downloads a Go toolchain named by the target module's `go.mod` (a trusted
module that requires a newer-than-local toolchain must be built manually).
A vibe-check binary built with a toolchain older than the target module's `go`
directive fails with an error that names the version gap and advises reinstalling
the latest version or using a prebuilt release binary.
Python and TypeScript analysis requires ripwire — see the next section.

```bash
# Analyze the current module
vibe-check analyze

# Analyze a module elsewhere, failing CI if any package is too unstable
vibe-check analyze ./myproject --max-instability 0.8 --no-circular-deps
```

## Analyzing Python and TypeScript projects

Python and TypeScript analysis is powered by an optional external tool:
[ripwire](https://github.com/redhat-et/ripwire).

```bash
# Prerequisite for Python/TypeScript only: install ripwire 0.7.0 and put it on PATH
vibe-check analyze ./my-python-project
```

- **Install**: download ripwire `0.7.0` (built from commit `5a3df04`) from
  <https://github.com/redhat-et/ripwire> and ensure the binary is on `PATH`. A source
  build of ripwire `main` reports a development version and is refused.
- **Version pin, fail-closed**: `analyze` validates the resolved binary's reported
  version and commit before doing any work. Any other version exits `2` — every
  parsing and mapping decision was validated against that exact output shape.
- **Absent binary**: without ripwire on `PATH`, Python/TypeScript analysis exits `2`
  with install guidance and writes no report. Go analysis never invokes ripwire.
- **Output**: the same ModuleGraph JSON schema as Go analysis, with
  `provenance.sourceTool` recording the validated ripwire version and commit.

### Metric sources (Python / TypeScript)

| Metric | Source |
|--------|--------|
| Ca, Ce | ripwire `--arch` metrics table (floors for modules ripwire marks `zone="unknown"`) |
| Instability | derived (`metrics.Compute*`) from Ca, Ce |
| Abstractness | Python: vibe-check light parse (ABC / ABCMeta / Protocol classes); TypeScript: ripwire interface share |
| Distance, Zone | derived (`metrics.Compute*`) |
| LCOM4 | vibe-check light parse (methods sharing `self.X` / `this.X` fields) |
| Cycles | vibe-check's own SCC derivation over name-resolved ripwire `--deps` import targets, plus (Python) `from pkg import subpkg` member edges from vibe-check's own light parse; Python relative targets resolve against the importing file's package |
| Duplication | unsupported — zero-valued, with an `unsupported-metric` warning |
| TotalLines | ripwire `--export=cc.json` census — physical lines of indexed source files; config-only modules report an honest 0 (Go counts significant lines) |

### Caveats

| Caveat warning | Meaning |
|----------------|---------|
| `name-resolved-edges` | Python imports are resolved by dotted name to directories; name-based resolution can misattribute when package names collide. |
| `directory-as-module` | Modules are directories; coupling between files in the same directory is intra-module and invisible. |
| `error-budget` | Measured inaccuracy of the coupling data against the pinned ripwire release: Python directory Ca/Ce 100% exact on pip and django, file edges at least 0.11% lost / 0.01% spurious; TypeScript 0.16% of import targets unresolved (rollup). Method and figures: `openspec/changes/archive/2026-11-25-bump-ripwire-pin/measurement/`. |
| `cycle-approximation` | Cycles are a directory-grain SCC derivation, corroborated against ripwire's own file-level listing (up to 1000 SCCs × 12 members). For Python, the edges combine name-resolved import text with the imported names of `from pkg import name` statements (from vibe-check's own light parse), and relative imports (`from . import x`, `from ..pkg import y`) resolve against the importing file's package, so cycles closed through wide-form subpackage imports or relative imports are detected. |
| `coupling-floor` | ripwire resolves almost no imports for some languages (Go, Java, Kotlin, C#, PHP, Swift, Dart, GDScript, Clojure). A module holding such a file reports Ca/Ce as lower bounds; the warning names the modules and languages. |
| `denylist-pruned` | ripwire skips directories named `build`, `dist`, `out`, `target`, `vendor`, `third_party`, `captures` (except a `build` directory whose files git tracks, which it indexes); the warning lists the source-bearing ones it pruned. |
| `ts-abstractness-bias` | TypeScript abstractness undercounts `abstract class` declarations and type aliases inflate the type denominator. |
| `unsupported-metric` | Duplication is not computed for these languages. |

Python and TypeScript graphs are `partial` whenever any warning is present.

## Flags

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--max-instability` | float | unset (no check) | Fail if any module's instability exceeds this value. Must be in `[0.0, 1.0]`. |
| `--max-distance` | float | unset (no check) | Fail if any module's distance from the main sequence exceeds this value. Must be in `[0.0, 1.0]`. |
| `--max-lcom` | int | unset (no check) | Fail if any module's LCOM4 exceeds this value. Must be `>= 1`. |
| `--max-duplication` | float | unset (no check) | Fail if any module's duplication percentage exceeds this value. Must be in `[0.0, 100.0]`. Populated by the Go adapter; Python/TypeScript report duplication as unsupported (zero-valued), so the flag never fires for them. |
| `--no-circular-deps` | bool | `false` | Treat any detected circular dependency as a violation. |
| `--no-provenance` | bool | `false` | Omit the `provenance` object from output for byte-reproducible JSON. |
| `--store` | bool | `false` | Add the git `branch` to `provenance.input` for drift tracking; `commitSHA` is populated inside a git repository with or without this flag. See [Tracking drift over time](#tracking-drift-over-time). Ignored when `--no-provenance` is set. |
| `--timeout` | duration | none | Bound total analysis time (e.g., `30s`, `2m`). No timeout by default. |
| `--output`, `-o` | string | stdout | Write the ModuleGraph JSON to a file instead of stdout. Exits `2` (with no partial stdout) if the file cannot be written. |
| `--version` | — | — | Print version, commit, and build date, then exit. Use on the root command: `vibe-check --version`. |

Threshold comparisons use strict greater-than: a metric exactly equal to the threshold
**passes**. Invalid flag values (for example, out of range) exit with code `2` before any
analysis runs.

## Exit codes

| Code | Meaning |
|------|---------|
| `0` | Success — analysis completed with no threshold violations. |
| `1` | Policy failure — analysis succeeded, but one or more thresholds were exceeded. |
| `2` | Tool failure — invalid arguments/flags, adapter error, timeout, or interrupt signal. |

Violation messages are written to stderr; the JSON report is still written to stdout even
when violations cause a non-zero exit, so CI can capture the full results while failing the
gate.

## Output

The analysis is printed to stdout as pretty-printed JSON with `schemaVersion` `"1.4"`. Each
entry in `modules[]` carries `ca`, `ce`, `instability`, `abstractness`, `distance`, `lcom`,
`exportedTypes`, `abstractTypes`, `zone`, and an optional `extensions` object. For Go, the
extensions may include `go.interfaceWidth` (method count per exported interface) and
`go.interfaceProximity` (`"producer"` or `"consumer"` per interface). Detected cycles appear
in `cycles` as lexicographically-sorted sets of package paths.

A top-level `provenance` object records how the graph was produced: `producer` (`"vibe-check"`),
`version` (the tool version), `generatedAt` (an RFC 3339 UTC timestamp), and `input`
(`path`, `modulePath`, and `commitSHA` — the analyzed commit whenever git metadata resolves).
Pass `--no-provenance` to omit it for byte-reproducible output.

```json
{
  "schemaVersion": "1.4",
  "language": "go",
  "modules": [
    {
      "path": "github.com/you/proj/pkg",
      "name": "pkg",
      "ca": 2,
      "ce": 5,
      "instability": 0.71,
      "abstractness": 0.25,
      "distance": 0.04,
      "lcom": 1,
      "exportedTypes": 4,
      "abstractTypes": 1,
      "zone": "main-sequence",
      "extensions": {
        "go.interfaceWidth": { "Reader": 1 },
        "go.interfaceProximity": { "Reader": "consumer" }
      }
    }
  ],
  "cycles": [],
  "warnings": [],
  "status": "complete",
  "provenance": {
    "producer": "vibe-check",
    "version": "0.1.0",
    "generatedAt": "2026-09-21T12:00:00Z",
    "input": {
      "path": ".",
      "modulePath": "github.com/you/proj",
      "commitSHA": "4f2c9e1d8b7a6f5e4d3c2b1a0f9e8d7c6b5a4f3e"
    }
  }
}
```

The full JSON Schema is at [`metrics/modulegraph.schema.json`](metrics/modulegraph.schema.json).

### A note on terminology

Vibe-Check analyzes Go **packages**, but the universal output schema names each unit of
analysis a `module`. Throughout vibe-check's output — every `modules[]` entry in the JSON
and each `VIOLATION: module ...` line on stderr — one `module` corresponds to one Go
package.

## Rendering a health report: `vibe-check report`

`report` renders a deterministic architectural health report from a ModuleGraph JSON
snapshot previously emitted by `analyze`. It never analyzes code — reading, validating,
and rendering are pure — so identical input files always render byte-identical reports
(no timestamps, modules in path order).

```bash
# Snapshot first — report renders an existing ModuleGraph, it never analyzes
vibe-check analyze --output graph.json .

# Summary report (default): header, metric legend, status line, recommendations
vibe-check report graph.json

# Detailed report: adds the package metrics table, coupling and cohesion
# summaries, cycle chains, duplication table, health scorecard, and warnings
vibe-check report --mode detailed graph.json

# Machine-readable report model (mutually exclusive with --mode)
vibe-check report --json graph.json
```

`--mode` selects the detail level. `summary` (the default) renders the report header,
the metric legend, a status summary line ("All Clear" or "Needs Attention"), and
prioritized recommendations. `detailed` additionally renders the package metrics table,
coupling and cohesion summaries, circular-dependency chains, the duplication table, a
health scorecard that grades five dimensions (average distance, max LCOM4, cycle count,
duplication, instability spread) on an A–F scale, and warnings.

`--json` emits the computed report model — aggregates, per-dimension grades, overall
status, and fired recommendations — as a single JSON object, for consumers that should
not parse markdown. It is mutually exclusive with `--mode`: passing both exits `2` with
no output.

Exit codes: `0` when no 🔴 or 🟡 recommendation fires, `1` when any fires (the full
report is still written to stdout), and `2` on tool failure — an unknown `--mode` value,
`--json` together with `--mode`, or an unreadable or schema-invalid input (error on
stderr, nothing on stdout).

Recommendations come from a fixed rule table — LCOM4 ≥ 4, distance ≥ 0.5, any circular
dependency, or duplication ≥ 5% produce 🔴 entries; instability ≥ 0.95 or ≤ 0.05, more
than 20 efferent couplings, or fully concrete packages with more than ten exported types
produce 🟡 entries — ordered by severity, then metric extremity, then package path, and
capped at five. Health grades are advisory: vibe-check's enforcement gates are the
`diff` verdict thresholds, not the report.

## Comparing snapshots: `vibe-check diff`

`diff` compares two `analyze` JSON snapshots — a base and a PR — and reports the change in
design-quality metrics plus a verdict:

```bash
vibe-check analyze --output base.json .        # on the base revision
vibe-check analyze --output pr.json .          # on the PR revision
vibe-check diff base.json pr.json              # add --json for machine-readable output
vibe-check diff --gate base.json pr.json       # exit 1 on REQUEST_CHANGES (CI regression gate)
vibe-check diff --markdown base.json pr.json   # byte-stable markdown report (display-only)
vibe-check diff --expect-base-sha <base-sha> --expect-pr-sha <pr-sha> base.json pr.json   # refuse inputs from other commits
```

`diff` computes per-module deltas (Ca, Ce, instability, abstractness, distance, LCOM), new
and resolved cycles, an entropy direction (`improving`, `stable`, or `degrading`), and a
verdict — `APPROVE`, `COMMENT`, or `REQUEST_CHANGES`. The protected gates are
Δinstability ≥ 0.15, Δdistance ≥ 0.20, ΔLCOM ≥ 2, a new circular dependency, or a new
package with LCOM4 ≥ 12 (any of which yields `REQUEST_CHANGES`); smaller non-zero shifts
yield `COMMENT`; an improving or flat delta yields `APPROVE`. A partial/unreliable input is
always downgraded to `COMMENT`.

A package that exists only in the PR has no base to take a delta against, so it is judged on
its absolute LCOM4 instead, and the reason names it (for example `new-package-lcom: new
module "example.com/m/sprawl" lcom 30 >= threshold 12`). Only LCOM4 is judged: a new `main`
package (instability 1.0) or a new leaf (instability 0.0, often distance 1.0) is extreme on
instability and distance by design, so an absolute limit on either would fail sound PRs. Go
files carrying the generated-code header stay out of LCOM4 here as they do for every
package. A new package that looks like a move or rename of a removed package — the same last
import-path element, else the same package name, else the same exported-type, abstract-type
and line counts — fails only if its LCOM4 also grew by at least the ΔLCOM gate, so it is not
charged for cohesion it already had. The default of 12 comes from 90 packages across five Go
repositories of this ecosystem: median LCOM4 0, 95th percentile 9, and every value at or
below 10 except two outliers (21 and 24). `--max-new-package-lcom` tightens it.

Before computing any delta, `diff` verifies its inputs' identity, failing closed. It refuses
with exit `2` — a diagnostic on standard error, no report — when both inputs carry
`provenance.input.modulePath` and the values differ (snapshots of two different modules), or
when `--expect-base-sha`/`--expect-pr-sha` names a commit that the corresponding input's
`provenance.input.commitSHA` does not carry or does not equal; an explicit expectation is
never silently skipped. Each expectation must be a full 40-character lowercase hexadecimal
SHA — the form `git rev-parse` produces — and is validated before either input file is read:
abbreviated SHAs are rejected outright and never canonicalized, and an unset flag disables
that side's check. When a check cannot fire (an input omits provenance — for example
`--no-provenance` output or an older snapshot — or no expectation covers a side), the delta
still computes and a warning naming the skipped check is written to standard error, changing
neither the report nor the exit code.

The `divisor-entropy` reviewer that `vibe-check init` deploys (see
[Deploying agents and commands](#deploying-agents-and-commands-vibe-check-init)) passes each
side's commit through the flags, pinning the comparison to the session's own
snapshots — a stale file from another run fails the expectation instead of silently
supplying the delta. On a PR review the PR side is the review context's `head_sha`,
analyzed from its own worktree whatever the reviewer's checkout is on; only a local review
with no `head_sha` measures the checkout (`HEAD` and `.`):

```bash
vibe-check diff \
  --expect-base-sha "$(git merge-base "$BASE_SHA" "$HEAD_SHA")" \
  --expect-pr-sha "$HEAD_SHA" \
  base.json pr.json
```

When run with `--json`, `diff` also emits a top-level `provenance` object with `producer` (the constant
`"vibe-check"`), `version` (the tool version), and `generatedAt` (an RFC 3339 UTC timestamp); pass
`--no-provenance` to omit it for byte-reproducible output.

Pass `--markdown` to render the comparison as a byte-stable markdown report — the
verdict, its triggering reasons, the entropy direction, the per-module deltas, and the
new and resolved cycles — instead of the default table. It is mutually exclusive with
`--json` (passing both exits `2`) and is display-only: it never affects the verdict, the
protected thresholds, or the exit code, so it is never a gate input. Under `--gate`, a
`REQUEST_CHANGES` verdict still exits `1` with the markdown report written to stdout.

By default it exits `0` whenever both inputs are valid — the verdict is data in the payload, so a
`REQUEST_CHANGES` verdict still exits `0` — and `2` when an input is missing, unreadable, or
schema-invalid, an expectation flag is malformed, the inputs fail identity verification, or a
`--max-instability-delta`, `--max-distance-delta`, `--max-lcom-delta`, or
`--max-new-package-lcom` override is looser than the protected default (overrides may only
tighten).
With `--gate`, a `REQUEST_CHANGES` verdict instead exits `1` (an `APPROVE` or `COMMENT` verdict
still exits `0`), so CI can block a PR on structural regression. The verdict and reasons are
still written to the payload; only the exit code changes. See the `structural-gate` job in
[`.github/workflows/ci.yml`](.github/workflows/ci.yml) for the pull-request regression gate
that builds vibe-check from the PR's own source, runs `analyze` on both the PR head and base,
and then `diff --gate`; its Report step appends the `diff --markdown` report to the PR step
summary, so the report appears in the Checks UI even when the gate fails.

That gate blocks a merge here: `CI OK`, the repository's required check, needs it and fails
unless it succeeded on a code PR or was skipped on a push or a chore PR (see
[Blocking a merge](#blocking-a-merge)).

## Tracking drift over time

`--store` adds the git branch to a snapshot that already carries its commit:

```bash
vibe-check analyze --store --output graph.json .
```

`provenance.input` carries `commitSHA` (the full SHA from `git rev-parse HEAD`) whenever the
analyzed path is in a git repository — with or without `--store` — and `branch` (from
`git rev-parse --abbrev-ref HEAD`, so `HEAD` on a detached checkout) only with `--store`.
Either field is omitted — never an empty string — when git cannot resolve it, for example
outside a repository or before the first commit. `--no-provenance` takes precedence: with
both flags set, no provenance is emitted.

```json
"provenance": {
  "producer": "vibe-check",
  "version": "0.1.0",
  "generatedAt": "2026-09-21T12:00:00Z",
  "input": {
    "path": ".",
    "modulePath": "github.com/you/proj",
    "commitSHA": "4f2c9e1d8b7a6f5e4d3c2b1a0f9e8d7c6b5a4f3e",
    "branch": "main"
  }
}
```

Stored snapshots feed the trending mode of `/vibe-check` (`/vibe-check trending <dir>`), an
agent-rendered report from the `vibe-check-reporter` agent that `vibe-check init` deploys.
Trending keeps its snapshot history in [Dewey](https://github.com/unbound-force/dewey) and
requires the Dewey MCP tools; without them it stops and suggests `summary` or `detailed`
instead. What it renders depends on how many snapshots exist for the module:

- **None**: the current analysis is stored as the baseline and shown as a detailed report.
- **One**: a point-in-time comparison against that baseline, classifying each package's
  instability, distance, and LCOM4 change as Improving, Degrading, or Stable.
- **Two or more**: the time-series path. The `mx-f-architecture-trend` agent captures
  `--store` snapshots, classifies per-package trends over 7, 30, and 90-day windows,
  renders ASCII sparklines, and raises drift alerts for sustained degradation and
  projected threshold crossings.

Each snapshot is stored once per commit SHA. Unlike `report` and `diff`, trending output is
rendered by an agent rather than the CLI, so it is not byte-stable.

## CI integration

### Install the caller workflow

`vibe-check init --ci` scaffolds the caller workflow for you — no YAML to copy:

```bash
vibe-check init --ci        # run from the repository root
```

This writes `.github/workflows/vibe-check-structural-gate.yaml`: a single
`structural-gate` job calling the reusable workflow this section documents,
pinned to the release the binary itself came from. Both pins are filled in —
`uses:` carries the release's commit SHA (immutable, like SHA-pinning an
action) and `with: version:` carries the release tag — so the emitted file
follows the two-pin guidance in ["Version pinning"](#version-pinning) exactly.
Pin resolution is fail-closed: the release must be `>= v0.3.0` (the first
release containing the reusable workflow), and a dev build, an unparseable
version, or an unresolvable commit exits `2` before any files are written.
Pass `--vibe-version <tag>` to pin a different release than the binary's own
(requires `--ci`).

The emitted file is yours. `init --ci` never overwrites it — reruns report it
skipped even under `--force` — so you can edit the commented tighten-only
thresholds, the `branches:` filter, and the pins freely. To upgrade the gate,
edit the file's pins by hand (or delete the file and rerun `init --ci`);
reruns alone never bump the version you pinned.

The emitted workflow does not block a merge on its own, and `init --ci` ends its
summary saying so: move the `structural-gate` job into the workflow holding
your required aggregate job, as [Blocking a merge](#blocking-a-merge)
describes.

### Calling the workflow

Any repository can run the same structural gate on its pull requests with a single SHA-pinned
job — no build-from-source, no secrets. The called workflow
([`reusable_structural_gate.yml`](.github/workflows/reusable_structural_gate.yml)) installs the
released vibe-check binary (checksum-verified against the release's `checksums.txt`), checks out
your PR head and base revisions itself, analyzes both, and fails the job on a `REQUEST_CHANGES`
verdict from `diff --gate` under the protected thresholds. The markdown diff report is appended
to the job step summary even when the gate fails, and the gate job runs on `ubuntu-latest`, so
a Go module must build on linux/amd64. Python and TypeScript projects are gated the same way:
see [Python and TypeScript callers](#python-and-typescript-callers). A failing gate fails its
check but does not by itself block a merge: see [Blocking a merge](#blocking-a-merge) for how to
make it do so.

```yaml
jobs:
  structural-gate:
    # Required when the calling workflow triggers on events other than
    # pull_request; see "Trigger context" below.
    if: github.event_name == 'pull_request'
    # Grant exactly the scope the callee declares; never broader.
    permissions:
      contents: read
    # Pin the reference to a full commit SHA of this repository.
    uses: zero-dot-force/vibe-check/.github/workflows/reusable_structural_gate.yml@<commit-sha>
```

A job that calls a reusable workflow takes no `steps`, `runs-on`, or `timeout-minutes` — the
called workflow owns the runner, its timeout, and its steps. Inputs are passed with `with:`;
omitted inputs take their declared defaults, so the minimal call above needs no `with:` block:

```yaml
jobs:
  structural-gate:
    if: github.event_name == 'pull_request'
    permissions:
      contents: read
    uses: zero-dot-force/vibe-check/.github/workflows/reusable_structural_gate.yml@<commit-sha>
    with:
      version: v0.2.0                      # pin the analyzer release
      path: services/api                    # module directory in a monorepo
      go-version-file: services/api/go.mod  # must select that same module
      max-instability-delta: "0.10"         # tighten-only; quotes keep it a string
```

### Blocking a merge

The scaffolded workflow, and any job calling the reusable workflow, fails its check on a
regression but does not stop a merge. Make the gate part of the aggregate job your branch
protection already requires (a job such as `CI OK` that `needs:` every other job):

1. Put the gate job in the **same workflow** as the aggregate job. `needs:` only reaches jobs in
   the same workflow, so a gate in a separate workflow file can't be part of the aggregate.
2. Add the gate to the aggregate's `needs:`, run the aggregate with `if: always()`, and compare
   the gate's result with an **exact value**: `success` on a code pull request, `skipped` when
   the run had no reason to gate (a push, a docs or chore PR). Any other result — `failure`,
   `cancelled`, or `skipped` on a code PR — fails the aggregate. Never test for "not failure":
   a skipped job counts as passing for a required check, so a gate skipped by a broken `if:` or
   a failed upstream job would wave the PR through.

```yaml
jobs:
  structural-gate:
    if: github.event_name == 'pull_request'
    permissions:
      contents: read
    uses: zero-dot-force/vibe-check/.github/workflows/reusable_structural_gate.yml@<commit-sha>
    with:
      version: v0.5.0

  ci-ok:
    name: CI OK            # the check branch protection requires
    needs: [test, structural-gate]
    if: always()
    runs-on: ubuntu-latest
    steps:
      - env:
          EVENT: ${{ github.event_name }}
          TEST: ${{ needs.test.result }}
          GATE: ${{ needs.structural-gate.result }}
        run: |
          [ "$TEST" = success ] || { echo "::error::test: $TEST"; exit 1; }
          if [ "$EVENT" = pull_request ]; then want=success; else want=skipped; fi
          [ "$GATE" = "$want" ] || { echo "::error::structural-gate: $GATE, want $want"; exit 1; }
```

vibe-check's own [`ci.yml`](.github/workflows/ci.yml) does exactly this, with a scope job that
also skips the gate on Dewey learnings and toolkit rollout PRs.

**Requiring the gate's check directly doesn't work** when the calling job has an `if:`. GitHub
names the check of a job that calls a reusable workflow after both jobs —
`structural-gate / Structural Gate` — when it runs. When the caller's `if:` skips it, the called
workflow never starts, and the only check reported is the calling job's own name,
`structural-gate`, with the conclusion `skipped` (as seen on this repository's PRs: a docs PR
reports `structural-gate-dogfood` skipped, a code PR reports
`structural-gate-dogfood / Structural Gate`). GitHub's documentation on required status checks
says a job skipped by a conditional reports success. So requiring
`structural-gate / Structural Gate` leaves every skipped run waiting forever for a check that
never arrives, and requiring `structural-gate` is satisfied only by the skip, which passes, while
a run that executes reports under the other name. A plain job (no reusable workflow) skipped by
its `if:` reports its own name as skipped, which also passes. Put the gate behind the aggregate
instead.

**Python and TypeScript gates never fail.** Their graphs always carry at least the
`unsupported-metric` warning (duplication is not computed), so they are always `partial`, and
`diff` downgrades a partial input to `COMMENT`, which `--gate` passes. Requiring the gate on a
Python or TypeScript project runs it and publishes the report, but it is not enforcement.

### Inputs

| Input | Type | Default | Effect |
|-------|------|---------|--------|
| `version` | string | `latest` | vibe-check release tag to install. `latest` resolves the newest published release; an explicit tag (for example `v0.2.0`) gives reproducible gates. A nonexistent tag fails the job before any analysis runs. |
| `path` | string | `.` | Module or project directory to analyze, relative to the repository root — `.` for a root module, or a subdirectory such as `services/api` in a monorepo. The same subpath under the base checkout is analyzed for the base snapshot. |
| `timeout` | string | `5m` | Per-analysis timeout (Go duration string) forwarded to `vibe-check analyze` for both the head and base snapshots. |
| `go-version-file` | string | `go.mod` | Path to the caller's `go.mod` (or `go.work`), relative to the head-checkout root, whose Go version `actions/setup-go` installs. Must select the same module `path` points at — see the coupling note below. Used only for a Go module. |
| `language` | string | `auto` | The language analyzed. `auto` works it out from `path` the way `analyze` does; `go`, `python` or `typescript` names it. Any other value fails the job before analysis. |
| `ripwire-version` | string | `0.7.0` | ripwire release built (from its tag, then cached) for a Python or TypeScript project: a semantic version like `0.7.0` (a `v` prefix is accepted and normalized; any other form fails the job before analysis). It must be the version the installed vibe-check release accepts (`0.7.0` for every release through `v0.5.0`), or `analyze` exits `2`. |
| `max-instability-delta` | string | unset | Optional tighten-only instability-delta threshold forwarded to `diff --gate` as `--max-instability-delta`. Unset keeps the protected default (`0.15`); a looser value is rejected by the CLI with exit `2`. |
| `max-distance-delta` | string | unset | Optional tighten-only distance-delta threshold forwarded to `diff --gate` as `--max-distance-delta`. Unset keeps the protected default (`0.20`); a looser value is rejected by the CLI with exit `2`. |
| `max-lcom-delta` | string | unset | Optional tighten-only LCOM-delta threshold forwarded to `diff --gate` as `--max-lcom-delta`. Unset keeps the protected default (`2`); a looser value is rejected by the CLI with exit `2`. |
| `max-new-package-lcom` | string | unset | Optional tighten-only absolute LCOM4 threshold for packages new in the PR, forwarded to `diff --gate` as `--max-new-package-lcom`. Unset keeps the protected default (`12`); a looser value is rejected by the CLI with exit `2`. Needs a `version` that has the flag. |

All ten inputs are strings: quote numeric-looking values (for example
`max-instability-delta: "0.10"`) or GitHub rejects them at dispatch time. The three
`max-*-delta` inputs and `max-new-package-lcom` are tighten-only — a value looser than the
protected default fails the job with exit `2` instead of weakening the gate.

### Caller permissions

The called workflow declares only `contents: read` — the scope its two checkout steps need; the
release download is anonymous HTTPS and needs no token. A called workflow cannot elevate beyond
what the caller grants, so a caller using a top-level default-deny (`permissions: {}`) must
grant that scope at the job level or the called job fails at startup before any step runs:

```yaml
permissions: {}

jobs:
  structural-gate:
    if: github.event_name == 'pull_request'
    permissions:
      contents: read  # mirrors the callee's declaration; never grant broader
    uses: zero-dot-force/vibe-check/.github/workflows/reusable_structural_gate.yml@<commit-sha>
```

Never grant more than the callee declares at the SHA you have pinned.

### Trigger context

The gate resolves its base revision from the caller's `pull_request` event context
(`github.event.pull_request.base.sha`). If the calling workflow triggers on events other than
`pull_request` — `push`, `schedule`, `workflow_dispatch` — guard the job with
`if: github.event_name == 'pull_request'` as in the snippets above. Without the guard, the PR
context is empty on those events: the base checkout falls back to the event SHA, base equals
head, the delta is zero, and the gate passes vacuously — a green check that proves nothing. A
workflow that triggers only on `pull_request` does not need the guard.

### Python and TypeScript callers

The gate works out the language under `path` the way `analyze` does: `go.mod` first, then
`pyproject.toml`, `setup.py` or `setup.cfg` (Python), then `tsconfig.json` (TypeScript), then a
count of `.py` against `.ts`/`.tsx` files, with a tie going to Go. Pass `language` to name it
instead. A Go module gets `actions/setup-go`. A Python or TypeScript project gets no Go
toolchain; the gate provides the pinned [ripwire](https://github.com/redhat-et/ripwire)
release instead, because `analyze` needs ripwire on `PATH` for those languages. ripwire's Linux
release binaries are stamped as development builds (redhat-et/ripwire#1110), which `analyze`
refuses, so the gate builds the release tag from a git clone and caches the binary per ripwire
version and runner: a repository's first Python or TypeScript run spends a few minutes on the
build, and later runs restore it. The build needs `git`, `cmake`, `nproc`, `gcc-14` and `g++-14`
on the runner image (ripwire is C++23); the build step asserts each and fails naming any missing
tool — `ubuntu-latest` carries them today, but it is a rolling alias whose toolchain set is not a
contract. The caller is the same one-job workflow
`vibe-check init --ci` writes, with no extra inputs:

```yaml
jobs:
  structural-gate:
    if: github.event_name == 'pull_request'
    permissions:
      contents: read
    uses: zero-dot-force/vibe-check/.github/workflows/reusable_structural_gate.yml@<commit-sha>
    with:
      version: v0.5.0
```

Python and TypeScript analysis parses the code; it doesn't build or run it. Its result is always
partial, so the gate reports but never fails: requiring it is not enforcement (see
[Blocking a merge](#blocking-a-merge)).

### `path` / `go-version-file` coupling

`go-version-file` resolves from the head-checkout root, not relative to `path`. It must select
the same module the `path` input points at — that module's `go.mod` (or `go.work`): when `path`
is `services/api`, pass `go-version-file: services/api/go.mod`. `analyze` forces
`GOTOOLCHAIN=local`, so the installed toolchain must satisfy the analyzed module or the
analysis fails as a visible tool failure.

### Version pinning

Two independent pins govern a gate run:

- The `uses:` reference pins the workflow logic. Pin a full commit SHA — immutable and
  reviewable, like SHA-pinning an action. (vibe-check's own CI calls the workflow with the
  same-repo local form `./.github/workflows/reusable_structural_gate.yml`, which resolves
  against the caller's ref; external callers use the cross-repo form above.)
- The `version` input pins the analyzer binary. The default `latest` silently moves with each
  release; an explicit tag such as `v0.2.0` gives reproducible gates. The downloaded archive
  is verified against the release's `checksums.txt` before any analysis runs, and a missing or
  nonexistent tag fails the job — no silent fallback.

### Trust model

The gate itself runs only the released, checksum-verified vibe-check binary — it never checks
out or builds vibe-check's source. `vibe-check analyze` compiles your module, which is the same
trust posture as running Go tests on a fork PR in your own CI; there is deliberately no fork
guard, and callers who want one can add their own job-level `if:`. No secrets are required or
read, so fork PRs work with zero configuration. Both checkout steps set
`persist-credentials: false`: the job token is used only for the clone and is never persisted
into `.git/config`, where compiled build code could otherwise read it.

vibe-check dogfoods this contract on every pull request — the `structural-gate-dogfood` job in
[`ci.yml`](.github/workflows/ci.yml) calls the reusable workflow end-to-end. Those dogfood jobs
are advisory; the blocking gate there is the `structural-gate` job, which builds vibe-check from
the PR's own source.

## Deploying agents and commands: `vibe-check init`

`init` deploys the embedded agent and command assets into a project's `.opencode/` directory and
registers the `divisor-entropy` reviewer into the project's Unbound Force policy files:

```bash
vibe-check init [path]     # path defaults to "."; --force to overwrite, --json for machine output
vibe-check init --ci       # additionally scaffold the structural-gate caller workflow ("CI integration")
```

It writes assets to two directories:

- `.opencode/agents/` — the `divisor-entropy` agent (structural-entropy reviewer that runs
  `analyze` + `diff` across a base↔PR pair), the `vibe-check-reporter` agent (interactive
  metrics interpreter with summary, detailed, and trending modes), and the
  `mx-f-architecture-trend` agent (time-series analyst behind multi-snapshot trending; see
  [Tracking drift over time](#tracking-drift-over-time)).
- `.opencode/commands/` — the `/vibe-check` slash command, which delegates to the
  `vibe-check-reporter` agent for conversational architectural analysis.

With `--ci`, `init` additionally writes a third location:

- `.github/workflows/vibe-check-structural-gate.yaml` — the structural-gate
  caller workflow, pinned to a vibe-check release with both the tag
  (`with: version:`) and the release commit SHA (`uses:`). See
  ["Install the caller workflow"](#install-the-caller-workflow) under
  "CI integration" for the pinning and ownership semantics. The file is
  skipped on rerun even under `--force`, and `--vibe-version <tag>` pins a
  different release than the binary's own (it requires `--ci`).

When the project carries Unbound Force policy files, `init` also registers the reviewer
surgically, preserving every other line:

- `.uf/reviewer-capabilities.yaml` — a `divisor-entropy` entry under `reviewers:` with the
  `review` capability.
- `.uf/review-matrix.yaml` — a `divisor-entropy` item in each of the `advisor` mode lists
  (`code`, `spec`, `triage`, `feedback`).

Registration is idempotent: present entries are reported as `reviewers/divisor-entropy` and
`advisors/divisor-entropy` in the `Skipped` list and left byte-identical. Three kinds of
caveats are reported in a `Notices` list — also the `notices` array under `--json` — and
never created or guessed: absent policy files, unexpected shapes (a missing
`reviewers:`/`advisor:` section or mode list, a section or list carrying an inline value
such as `code: []`, or an item-less list), and advisory gaps where the agent is already
present but without the `review` capability or with empty scopes (review dispatch may then
fail closed). Presence detection reads block-scalar entries only; a flow-collection entry
(for example `- {agent: divisor-entropy}`) is outside the splice's recognition contract
and triggers no registration. `--force` affects asset overwrite only, never registration.

Existing files are skipped unless `--force` is given. Exit code `0` on success (including
when every asset is skipped and notice-only policy gaps), `2` on an invalid target path, a policy
file that cannot be safely rewritten (symlinked or non-regular), I/O failure, `--vibe-version`
without `--ci`, or — with `--ci` — a release tag or commit SHA that cannot be resolved or
validated.

When run with `--json`, `init` also emits a top-level `provenance` object with `producer` (the constant
`"vibe-check"`), `version` (the tool version), and `generatedAt` (an RFC 3339 UTC timestamp); pass
`--no-provenance` to omit it for byte-reproducible output.

## Known limitations

- `analyze` accepts a single path argument (defaulting to `.`); it does not take multiple
  package patterns.
- There is no default timeout — set `--timeout` to bound long analyses (for example, on large
  monorepos).
- Large-repository performance is a P2 item: `go/packages` loads full ASTs and type
  information into memory, so very large monorepos may be slow.
- The caller workflow scaffolded by `init --ci` hardcodes `branches: [main]`: edit the
  `on: pull_request` filter when your default branch differs, or the gate never triggers.
- `init --ci` detects the language manifest (a `go.mod`) at the repository root only, so a Go
  module living at a monorepo subpath gets the non-Go notice. The workflow is still emitted;
  point the caller's `path` and `go-version-file` inputs at the subpath to fix the analysis.

## License

Apache 2.0.
