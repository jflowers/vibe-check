# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Changed

- The structural gate blocks a merge in this repository (#238). The job that
  builds vibe-check from the PR's own source moved from
  `vibe-check-structural-gate.yaml` (deleted) into `ci.yml`, and `CI OK`, the
  required check, needs it: it must succeed on a code PR and be skipped on a
  push or a chore PR, and any other result (a failure, a cancellation, or a
  skip on a code PR) turns `CI OK` red. The moved job drops the fork guard —
  every PR here comes from a fork, so the gate never ran — and its checkouts
  set `persist-credentials: false`. The README's new "Blocking a merge"
  section documents the aggregate pattern for callers, why requiring the
  gate's check directly fails when a caller's `if:` skips it, and that a
  Python or TypeScript gate is always partial and never fails.
  `vibe-check init --ci` now ends its summary with the step that makes the
  scaffolded gate block a merge, and the scaffolded workflow's header says
  it does not block on its own. Documentation impact: #239

### Added

- `diff` judges packages that are new in the PR instead of only listing them
  (#237). A new package has no base to take a delta against, so it is judged
  on its absolute LCOM4: LCOM4 ≥ 12 yields `REQUEST_CHANGES` (exit 1 under
  `--gate`) with a `new-package-lcom` reason naming the package in the table,
  markdown and JSON reports. A new package that looks like a move or rename of
  a removed one (same last path element, package name, or exported-type,
  abstract-type and line counts) fails only if its LCOM4 also grew by at least
  the ΔLCOM gate. Instability and distance are not judged for new packages,
  since a new `main` package or leaf is extreme on both by design. The
  default comes from 90 packages across five Go repositories (median 0, 95th
  percentile 9). The new tighten-only `--max-new-package-lcom` flag lowers it,
  and the reusable structural gate forwards a new `max-new-package-lcom`
  input. `metrics.GraphDelta` gains `NewPackages` and
  `metrics.VerdictThresholds` gains `MaxNewPackageLCOM`.
- The reusable structural gate analyzes Python and TypeScript projects (#209).
  It works out the caller's language as `analyze` does (or takes a new
  `language` input), provides the pinned ripwire release for Python and
  TypeScript (new `ripwire-version` input, default `0.7.0`), and sets up Go
  only for a Go module. ripwire is built from its release tag and cached,
  because its Linux release binaries are stamped as development builds
  (redhat-et/ripwire#1110), which `analyze` refuses. `vibe-check init --ci` no
  longer warns a repository whose root has a `pyproject.toml`, `setup.py`,
  `setup.cfg` or `tsconfig.json`, and vibe-check's CI dogfoods the gate on its
  Python fixture.

### Fixed

- The `divisor-entropy` reviewer that `vibe-check init` deploys now measures
  the pull request's head commit instead of whatever its checkout is on
  (#236). When the review context gives a `head_sha` and `base_sha`, the agent
  analyzes the PR side from its own worktree at `head_sha` inside the per-run
  workspace (fetching the commit if it is missing), takes the base side from
  the merge-base of `base_sha` and `head_sha`, and passes `head_sha` to
  `--expect-pr-sha`. `HEAD` and `.` remain only for a local review with no
  `head_sha`, where uncommitted changes count. A PR head that cannot be
  measured is reported as not measured and never approved. Before, a review
  run from a checkout on another branch compared the base with that branch and
  could approve a regressing PR. Re-run `vibe-check init --force` to pick up
  the new agent file. Documentation impact: #241

- `go install` of a vibe-check release tag can no longer build a binary too
  old to analyze Go 1.27 modules (#193). The module's `go` directive is
  raised from `1.26.0` to `1.27.0` (the `toolchain go1.27.5` line stays), so
  a module-version install either builds with a go1.27-or-newer toolchain
  (`GOTOOLCHAIN=auto`) or fails loudly with `go.mod requires go >= 1.27.0`
  (`GOTOOLCHAIN=local`) — the observed v0.5.0 install came out built with
  go1.26.5 while its release binary was built with go1.27.5, and that
  installed binary rejected every package of a `go 1.27` module. A binary
  that is already stale now fails analysis with a dedicated error: when the
  collected package errors carry go/types' `requires newer Go version goX
  (application built with goY)` signature, the error names the analyzed
  module's required version and this binary's build version and advises
  reinstalling via
  `go install github.com/zero-dot-force/vibe-check/cmd/vibe-check@latest`
  or using a prebuilt release binary — replacing the generic
  `go build ./...` / `go mod download` advice, which does not apply because
  the module builds fine and only the binary is too old. The error keeps
  wrapping the total-load-failure sentinel (alongside a new
  `errToolchainTooOld`); ordinary load failures keep the generic remediation
  byte-identical; exit codes and the analyze command's forced
  `GOTOOLCHAIN=local` subprocess behavior are unchanged. The README's
  Install section now documents that toolchain requirement and the
  stale-binary failure mode, its `go install` example pins `@latest` instead
  of the stale `@v0.2.0`, and the Usage section's `GOTOOLCHAIN` note points
  at the new error. Spec:
  `openspec/changes/go-install-toolchain-current/specs/toolchain-currency/spec.md`
  and `openspec/changes/go-install-toolchain-current/specs/go-adapter/spec.md`.
- LCOM4 in `internal/goadapter` now excludes files whose leading comment
  contains the canonical generated header `Code generated ... DO NOT EDIT`
  (the `golangci-lint`/`go vet` convention). Regenerating protobuf/Connect
  bindings no longer inflates package LCOM — `internal/api/gen/**`-like
  packages collapse to LCOM 0 and their `diff --gate` ΔLCOM to 0, while
  human-authored cohesion regressions still surface. Other metrics
  (Ca/Ce, ExportedTypes/AbstractTypes, abstractness, distance) and
  `Status`/`Warnings` are unaffected; the filter is zero-config and
  deterministic. Spec:
  `openspec/changes/exclude-generated-code/specs/generated-file-filter/spec.md`
  and `openspec/changes/exclude-generated-code/specs/go-adapter/spec.md`.

### Added

- Optional multi-language analysis: `vibe-check analyze` now detects the
  project language (`go.mod` / `pyproject.toml` / `setup.py` / `setup.cfg` /
  `tsconfig.json` markers, with a `.py` vs `.ts`/`.tsx` census fallback that
  defaults to Go) and routes Python and TypeScript projects to a new
  ripwire-backed adapter (`internal/ripwireadapter`). Coupling data comes
  from a pinned external `ripwire` 0.7.0 binary —
  resolved on `PATH` and validated fail-closed at analyze time —
  hybridized with vibe-check's own light language parse for Python
  abstractness (ABC / ABCMeta / Protocol class detection) and LCOM4
  (connected components over methods sharing `self.X` / `this.X` fields)
  in both languages. Modules map at directory grain; cycles are derived
  by the adapter's own Tarjan SCC over directory edges and corroborated
  against ripwire's capped listing; duplication is reported as
  unsupported (zero-valued plus a warning). `totalLines` is populated
  from the cc.json census as physical lines of indexed source files
  (config-only modules report an honest 0), where Go counts significant
  lines. Python and TypeScript graphs
  carry measured error-budget and per-stage accuracy warnings and
  are `partial` whenever any warning exists. Provenance gains optional
  `sourceTool` / `sourceToolVersion` / `sourceToolCommit` fields recording
  the validated instrument. Go analysis is unchanged — byte-identical
  output through the new adapter registry, pinned by a regression golden.
  Without ripwire on `PATH`, Python and TypeScript analysis exits `2`
  with install guidance; Go analysis needs no ripwire.
  Spec: `openspec/changes/archive/2026-11-24-ripwire-adapter/specs/ripwire-adapter/spec.md`
- Python/TypeScript graphs carry a `coupling-floor` warning when ripwire
  marks a module `zone="unknown"` (it holds a file in a language ripwire
  resolves almost no imports for): that module's Ca/Ce are lower bounds,
  and the warning names the modules and languages. The `denylist-pruned`
  warning now also lists packages ripwire itself reports as pruned, and
  states ripwire's total when its listing is partial; it no longer lists a
  git-tracked `build/` directory, which ripwire 0.7.0 indexes as source.
  Spec: `openspec/changes/archive/2026-11-25-bump-ripwire-pin/specs/ripwire-release-pin/spec.md`
- `vibe-check init` now registers the `divisor-entropy` reviewer into the
  project's Unbound Force policy files after deploying assets. It inserts a
  canonical `divisor-entropy` entry under `reviewers:` in
  `.uf/reviewer-capabilities.yaml` and a `divisor-entropy` item into each
  `advisor` mode list (`code`, `spec`, `triage`, `feedback`) in
  `.uf/review-matrix.yaml`, via a line-based splice that preserves every
  pre-existing byte (comments, ordering, indentation, trailing terminator).
  Registration is idempotent (present entries are reported as
  `reviewers/divisor-entropy` and `advisors/divisor-entropy` under `Skipped`
  and left byte-identical), never creates absent policy files or missing
  sections (those are reported as notices in the human summary and as a new
  `notices` array in the `--json` payload, alongside notices for unexpected
  shapes such as inline-valued or item-less lists and advisory gaps where a
  present entry lacks the `review` capability or declares empty scopes), and
  is unaffected by `--force`. A policy file that cannot be safely rewritten —
  a symlinked `.uf` component, a symlinked or non-regular policy file —
  fails the command with exit code `2` without rewriting the refused file
  (already-deployed assets remain on disk), and an I/O failure mid-write
  reports that the file may be partially written and restorable from version
  control.
  Spec: `openspec/changes/archive/2026-11-24-init-registers-divisor-entropy/specs/init-uf-registration/spec.md`
- Per-package coverage ratchet: `cmd/coverage-ratchet` (backed by the new
  `internal/coverratchet` engine) parses a go test coverage profile, computes
  statement-weighted per-package coverage truncated to one decimal, and
  enforces the tighten-only floors committed in `coverage-floors.json` at the
  repository root. Check mode exits 1 on any package below its floor, any
  package with coverable statements missing from the baseline, or any stale
  floor; `--update` raises floors to measured coverage and registers new
  packages only at 80% or above (the entry bar), never lowering a floor —
  loosening always requires a direct, human-reviewed baseline edit. The
  default table and `--json` reports are deterministic, the JSON carrying a
  provenance envelope (producer `coverage-ratchet`, version, RFC 3339 UTC
  `generatedAt`). CI enforces the gate as a `Coverage ratchet` step
  immediately after the test step, so no package's coverage can regress
  without failing the build. Floors record each package's truncated
  measured coverage, with two documented exceptions: `metrics` sits at
  82.0 rather than its typical 82.7–82.9 measurement, because the
  package's external-adapter subprocess tests vary run-to-run coverage
  (roughly 82.1–82.9 under `-race`) and a floor at typical coverage would
  fail the gate intermittently — a direct, documented edit of
  `coverage-floors.json` (the one sanctioned path for lowering a floor),
  with the stabilization work and the follow-up re-raise tracked in #71;
  and the `cmd/coverage-ratchet` (87.2) and `internal/coverratchet` (97.0)
  floors were re-recorded upward by direct reviewed edits after
  review-round test additions raised their measured coverage — equivalent
  to `--update` for those packages alone, since a blanket update would
  also have raised `metrics` past its 82.0 accommodation.
  Spec: `openspec/changes/archive/2026-11-24-ci-coverage-ratchet-floors/specs/ci-coverage-ratchet/spec.md`
- `vibe-check init --ci` additionally scaffolds the structural-gate caller
  workflow into the target's `.github/workflows/vibe-check-structural-gate.yaml`,
  rendered from a template embedded alongside the existing agent and command
  assets. The emitted single-job caller is pinned to a vibe-check release with
  both pins: `uses:` carries the release's commit SHA (immutable) and
  `with: version:` carries the release tag, matching the two-pin consumer
  guidance in the README's "Version pinning" section. Pins resolve fail-closed:
  by default from the binary's own release identity (ldflags version, falling
  back to build-info; a release binary reuses its embedded commit SHA fully
  offline), overridable with `--vibe-version` (which requires `--ci`); a dev
  build, an unparseable or below-`v0.3.0` tag, or an unresolvable commit exits
  `2` before any files are written. The emitted file is user property —
  skipped on rerun even under `--force` — and the run summary ends with a CI
  next-steps section (commit the file; advisory until branch protection;
  tighten-only threshold overrides; `branches:` for non-`main` defaults; manual
  pin bumps). A target root without a known language manifest (`go.mod` today)
  still gets the workflow plus an advisory notice; the manifest table is a seam
  for the future Python/TypeScript adapters. Plain `init` without `--ci` is
  unchanged: no `.github/` tree, byte-identical output.
  Spec: `openspec/changes/archive/2026-11-24-init-scaffolds-structural-gate-caller/specs/init-ci-scaffolding/spec.md`

### Changed

- The ripwire adapter's validated pin moved from ripwire 0.6.9 to 0.7.0
  (built from `5a3df04`), the first release carrying all four upstream Python
  import-resolution fixes (redhat-et/ripwire#478: aliased `import a.b as c`,
  wide-form `from pkg import mod`, stdlib-name collisions, and denylist
  disclosure). Python coupling is markedly more accurate — directory Ca/Ce
  exact went from 79%/77% to 100% on pip and from 94%/59% to 100% on django,
  measured against an `ast` ground truth with the same harness
  (`openspec/changes/archive/2026-11-25-bump-ripwire-pin/measurement/results.md`); the
  `error-budget` warning states the new figures. The pin
  stays exact and fail-closed; ripwire 0.6.9, 0.6.10, and development
  builds are refused. Snapshots taken with 0.6.9 are not comparable with
  new ones — coupling shifts reflect better import resolution, not code
  changes — so re-take a `diff` base snapshot after upgrading
  (`provenance.input.sourceToolVersion` records which ripwire produced a
  snapshot). ripwire 0.7.0 also indexes a `build/` directory whose files
  git tracks (it used to prune every `build/`), so such a directory now
  contributes modules. The `--arch` parser now requires only the attributes the
  adapter consumes, so trees mixing Python/TypeScript with files ripwire
  cannot resolve (for example Go) analyze instead of failing. The
  `cycle-approximation` warning now states ripwire's current listing cap.
  Spec: `openspec/changes/archive/2026-11-25-bump-ripwire-pin/specs/ripwire-release-pin/spec.md`
- Renamed the repository's self-gate workflow from
  `.github/workflows/structural-gate.yml` to
  `.github/workflows/vibe-check-structural-gate.yaml` (pure `git mv` — the
  `name:` field, job names, and contents are byte-identical, so branch
  protection and Actions history are unaffected). The new name matches the
  filename `vibe-check init --ci` scaffolds in consumer repositories, making
  this repository's own gate the reference deployment of the emitted caller.
  Spec: `openspec/changes/archive/2026-11-24-init-scaffolds-structural-gate-caller/specs/init-ci-scaffolding/spec.md`

### Fixed

- The ripwire runner no longer hangs when a process ripwire starts keeps
  its output pipes open. It read both pipes to EOF before waiting, so the
  oversize and cancellation paths, which kill only ripwire itself, could
  block forever, and `TestRunner_OversizedOutput` hung intermittently.
  Capture now goes through bounded writers with `cmd.WaitDelay` (2s), so
  every run returns in bounded time; a ripwire that exits 0 but leaves its
  pipes held open now fails closed. Every construction path gets the
  bounded wait — the version pin-check builds its runner through the
  defaulted constructor, and a zero wait delay falls back to the default.
  Spec: `openspec/changes/runner-pipe-hang/specs/ripwire-adapter/spec.md`
- The `totalLines` description in `metrics/modulegraph.schema.json` now
  matches its GoDoc: zero is a measured count (a config-only module reports
  0), not a sentinel for an unknown count. Description only; the schema's
  constraints are unchanged (#85).
- Python cycle detection no longer misses cycles closed through a wide-form
  subpackage import (`from pkg import subpkg`). ripwire's `--deps` records
  such an import as `pkg` alone, so the adapter's directory edge set (the
  input to its Tarjan SCC) lacked the `subpkg` edge even though Ca/Ce counted
  it. A new light parse recovers the imported names, and an edge is added
  only when ripwire recorded the same statement and `pkg/subpkg` is a module.
  Ca/Ce/I/A/D are unchanged, but `Cycles` can gain a cycle that already
  existed in the code, so a `diff` whose base predates this change can
  report it as new.
  Spec: `openspec/changes/archive/2026-11-24-wide-form-cycle-edges/specs/wide-form-cycle-edges/spec.md`
- Python cycle detection no longer misses cycles closed through relative
  imports (`from ..pkg.api import f`, `from .. import sub`). ripwire's
  `--deps` records them as written (`..pkg.api`, `..`), and the adapter
  classified any leading-dot target as an external dependency, so they added
  no directory edge. Relative targets now resolve against the importing
  file's package (never climbing above the crawl root or guessing an
  ancestor the import does not name; such targets are dropped under the
  `ambiguity-rate` warning), and `from .. import sub` adds the member edge to
  `sub`. Ca/Ce/I/A/D are unchanged, but `Cycles` can gain a cycle that
  already existed in the code, so a `diff` whose base predates this change
  can report it as new.
  Spec: `openspec/changes/archive/2026-11-24-relative-import-edges/specs/relative-import-edges/spec.md`
- The `divisor-entropy` agent can no longer report a verdict for the wrong
  PR (#194). Its delta workflow creates a fresh, uniquely-named workspace
  per run (`mktemp -d /tmp/vibe-entropy.XXXXXXXXXX`, the captured path
  validated against `^/tmp/vibe-entropy\.[A-Za-z0-9]{10}$` before use),
  places the base worktree and both analyze `--output` files inside it,
  and always removes worktree then workspace — success, degraded, or
  failure — so concurrent reviews never share output files; the bash
  allowlist grows from nine to eleven entries (the two workspace
  commands). The agent stops before `vibe-check diff` when either
  `vibe-check analyze` exits with a code other than 0 or 1 — exit 1
  (threshold violations, graph still written) proceeds — so a delta is
  never computed over missing or stale files. The agent passes its
  resolved base and PR SHAs to `vibe-check diff`'s new `--expect-base-sha` /
  `--expect-pr-sha` flags, which pin each input's
  `provenance.input.commitSHA` — a missing or unequal SHA exits `2` with
  no payload, so the tool itself refuses graphs that were not produced
  from those commits. `vibe-check diff` also refuses two graphs that
  provably describe different modules (both inputs carry
  `provenance.input.modulePath` and the values differ). Each expectation
  must be a full 40-character lowercase hex SHA, validated before either
  input file is read (abbreviated values are rejected, never
  canonicalized). When a check cannot fire (an input omits provenance, or
  a side carries no expectation), diff names the skipped check in a
  standard-error warning that never enters the report.
  `vibe-check analyze` now populates `commitSHA` whenever the analyzed
  path is a git repository, regardless of `--store` (which remains what
  adds `branch`); outside a repository or on an unborn HEAD the field is
  omitted, never an empty string. The ModuleGraph schema is bumped to
  `1.4` (additive; the validator accepts `1.0` through `1.4`), and
  `provenance.input` now declares its optional `commitSHA`, `branch`,
  `sourceTool`, `sourceToolVersion`, and `sourceToolCommit` string
  properties.
  Spec: `openspec/changes/entropy-diff-session-isolation/`

### Fixed

- The agent and command files that `vibe-check init` deploys now work in
  Python and TypeScript repositories, not only Go ones. They take the project
  identity from `provenance.input.modulePath` instead of `go.mod`, and the
  trend agent passes `analyze` a directory instead of `./...`, which `analyze`
  rejects. It also stores snapshots under a valid Dewey category and reports
  pruned snapshots instead of claiming to delete them. The security sections
  separate Go's build-executing analysis from ripwire's, and the reporter
  rejects a directory that begins with `-`. Documentation impact: #228
- `/vibe-check trending` now builds a usable history. It runs `analyze
  --store`, stores the full snapshot JSON under a valid Dewey category (it
  stored a summary the trend agent skipped as corrupted), and fetches whole
  snapshots with `dewey_get_page` for comparison and for deduplication, which
  now matches on the exact module path and commit. It passes its directory to
  the trend agent, which takes an optional directory after its mode instead
  of always analyzing `.`. The trend agent's temp files get unpredictable
  names, neither agent asks for a cleanup its allowlist can't run, and
  retention must not call `dewey_delete_page`. divisor-entropy rejects a base
  ref that begins with `-` before it reaches `git fetch`, and all three agents
  treat tool output and stored snapshots as data, not instructions.
  Spec: `openspec/changes/scaffold-snapshot-hardening/`

## [0.3.0] - 2026-10-28

### Added

- Reusable structural gate: any repository can run vibe-check's
  structural-regression gate on its pull requests via a SHA-pinned `uses:`
  reference to the new `.github/workflows/reusable_structural_gate.yml`
  (`workflow_call` trigger, no build-from-source). The gate job installs the
  released binary selected by the `version` input (default `latest`),
  checksum-verified against the release's `checksums.txt`; checks out the
  caller's PR head and base revisions; provisions a Go toolchain from
  `go-version-file` (default `go.mod`; `analyze` forces `GOTOOLCHAIN=local`);
  analyzes both revisions (`path`, `timeout`); and fails the job on a
  `REQUEST_CHANGES` verdict from `diff --gate` under the protected
  thresholds. The three `max-*-delta` inputs are tighten-only overrides — a
  looser value is rejected by the CLI with exit `2` instead of weakening the
  gate. The `diff --markdown` report is appended to `$GITHUB_STEP_SUMMARY`
  even when the gate fails, with render failures non-blocking. The workflow
  declares only `contents: read` and requires no secrets, so fork PRs work
  with zero configuration. `ci.yml` gains a `structural-gate-dogfood` job
  consuming the reusable workflow on pull requests as an end-to-end smoke
  test (the build-from-source self-gate is unchanged), and the README gains
  a "CI integration" section documenting the consumer contract.
  Spec: `openspec/changes/archive/2026-11-24-reusable-structural-gate/specs/reusable-structural-gate/spec.md`

## [0.2.0] - 2026-10-27

### Changed

- One byte-stable architectural health report now shared across the CLI, the CI
  step summary, and the `vibe-check-reporter` agent: report formatting, A–F
  health grades, and prioritized recommendations moved out of agent prompt text
  into pure, table-tested Go functions in the `metrics/report/` package — a
  grade engine with fixed threshold tables, aggregate computations, and a
  deterministic recommendation rule engine (ordered by severity, metric
  extremity, then package path; capped at 5). Identical input renders
  byte-identical output: no timestamps, modules in path order.
- New `vibe-check report <graph.json>` subcommand renders the markdown report
  from a previously emitted ModuleGraph snapshot: `--mode summary|detailed`
  (default summary) and `--json` (mutually exclusive with `--mode`) emitting
  the computed report model — aggregates, per-dimension grades, overall
  status, fired recommendations — as a single JSON object. Exit codes: 0
  clean, 1 any red/yellow recommendation (the full report is still written to
  stdout), 2 unreadable or schema-invalid input. `vibe-check diff --markdown`
  renders the verdict, triggering reasons, entropy direction, per-module
  deltas, and new/resolved cycles as a byte-stable markdown report instead of
  the default table — mutually exclusive with `--json` and display-only, never
  a gate input. The structural-gate workflow's new Report step appends the
  `diff --markdown` report to the PR step summary (`if: always()`,
  `continue-on-error`, inside the existing fork-guarded job; the gate step is
  untouched).
- The `vibe-check-reporter` agent asset is rewritten to `vibe-check analyze
  --output <tmp.json>` → `vibe-check report --mode <mode>` → emit the
  Go-rendered markdown verbatim, appending per-violation explanations and
  remediation suggestions only on exit 1; its bash allowlist grows from 2 to
  3 entries (`vibe-check report *`), and the package-pattern invocation bug
  is fixed (`analyze` takes a directory, not package patterns).
  `.opencode/references/vibe-check-example-report.md` is regenerated from the
  committed fictional fixture with the new renderer.
  Spec: `openspec/changes/archive/2026-11-24-deterministic-report/`
- Revamped `vibe-check-reporter` agent output format: emoji-structured reports
  with closed vocabulary (🏗️📊🔗🧩🔄📋📖🏥🟢🟡🔴⚠️), full metric names
  (Instability, Abstractness, Distance, LCOM4), legend block with metrics guide
  link, health scorecard with letter grades (A–F), prioritized recommendations,
  and duplication analysis section. Summary mode uses traffic-light indicators.
  Trending mode updated with emoji and legend support.
- New `docs/metrics-guide.md` — plain-language ELI5 reference for all
  architectural metrics with emoji severity ranges and further reading links.
- New `.opencode/references/vibe-check-example-report.md` — formatting
  reference for the agent output contract.

### Added

- `vibe-check analyze --max-duplication <pct>` flag: fails the build (exit code 1)
  when any module's duplicated-line percentage exceeds the given threshold.
  Duplication detection identifies structurally similar code blocks within a
  module after identifier and literal normalization. Results are reported in the
  new `duplications` array on each `ModuleResult`, with each entry carrying a
  `modulePath`, `blocks` (file, startLine, endLine, lineCount), and `similarity`
  score in [0, 1]. A new `totalLines` field on `ModuleResult` records the total
  source lines per module for percentage computation. The ModuleGraph schema is
  bumped to `1.3` (additive; `1.0`, `1.1`, and `1.2` remain valid).
  Spec: `openspec/changes/archive/2026-11-24-add-code-duplication-detection/`

- Release automation via GoReleaser: cross-platform pre-built binaries for
  linux/darwin/windows × amd64/arm64 are published to GitHub Releases via a
  `workflow_dispatch`-triggered pipeline using org-infra reusable workflows.
  Ldflags embed `main.version` (`{{.Tag}}`), `main.commit`, and `main.date`
  so `--version` reports the release version. Binaries are statically linked
  (`CGO_ENABLED=0`) with stripped debug symbols (`-s -w`). Release notes are
  auto-generated with commit groups (Features, Bug Fixes, Documentation,
  Others).
  Spec: `openspec/changes/archive/2026-11-25-goreleaser-release-automation/specs/goreleaser-config/`
  Spec: `openspec/changes/archive/2026-11-25-goreleaser-release-automation/specs/release-workflow/`

- `vibe-check diff --gate` adds a CI-regression gate: when `--gate` is set, a
  `REQUEST_CHANGES` verdict exits `1` (instead of `0`) so CI can block a PR on
  structural regression; `APPROVE` and `COMMENT` still exit `0`, and tool failures
  still exit `2`. The verdict and reasons remain in the payload. A new
  `.github/workflows/structural-gate.yml` workflow runs `analyze` on both the PR
  head and base (skipping forked PRs) and then `diff --gate` on the
  `pull_request` event.
  Spec: `openspec/changes/archive/2026-11-24-ci-regression-gate/`
- `vibe-check analyze` now emits a top-level `provenance` object in its JSON
  output recording how the graph was produced: `producer` (`"vibe-check"`),
  `version` (the tool's semantic version), `generatedAt` (an RFC 3339 UTC
  timestamp), and `input` (`path` and `modulePath`). A new `--no-provenance`
  flag omits it for byte-reproducible output. The ModuleGraph schema is bumped
  to `1.2` (additive; `1.0` and `1.1` remain valid), and `ComputeDelta`/
  `vibe-check diff` ignore provenance entirely.
  Spec: `openspec/changes/archive/2026-11-24-emit-provenance-metadata/`
- `vibe-check diff --json` and `vibe-check init --json` now emit a top-level
  `provenance` object (`producer` `"vibe-check"`, `version`, and `generatedAt`)
  mirroring `analyze`, sourced from a shared `cmd/vibe-check/provenance.go`
  helper (`producerName` constant + `newProvenanceEnvelope()`). Each command
  gains a `--no-provenance` flag to omit the envelope for byte-reproducible
  output. The `analyze` command was refactored to source producer/version/
  generatedAt from the same shared helper (its `input` sub-object is unchanged).
  Spec: `openspec/changes/archive/2026-11-24-add-diff-init-provenance/`
- Agent-design convention pack (`.opencode/uf/packs/agent-design.md`) defining
  10 structural quality rules (AD-001 through AD-010) covering coupling,
  cohesion, complexity, naming, file size, duplication, contract coverage, and
  test assertion depth. Enforcement mapped to vibe-check, gaze, golangci-lint,
  and review agents. Includes `agent-design-custom.md` placeholder for
  project-level overrides.
- `docs/agent-design-pack.md` — standalone human-readable reference for the
  10 agent-design rules (AD-001–AD-010) covering rule reference table,
  enforcement tool matrix, override mechanism, forward references, and LCOM4
  semantics.
  Spec: `openspec/changes/archive/2026-11-24-doc-agent-design-pack/specs/agent-design-reference/`
- `vibe-check diff <base.json> <pr.json>` compares two ModuleGraph JSON
  snapshots and reports the structural-entropy delta (per-module Ca, Ce,
  instability, abstractness, distance, and LCOM deltas), new and resolved
  circular dependencies, an entropy direction (improving/stable/
  degrading), and a verdict (APPROVE/COMMENT/REQUEST_CHANGES). Protected
  gate thresholds — ΔInstability ≥ 0.15, ΔDistance ≥ 0.20, ΔLCOM ≥ 2, or a
  new circular dependency — yield REQUEST_CHANGES; smaller non-zero shifts
  yield COMMENT; improving or stable yields APPROVE. Exit code is 0
  whenever both inputs are valid (the verdict travels in the payload, not
  the exit code); exit code 2 is reserved for missing, unreadable, or
  schema-invalid input and for a looser-than-default (non-tightening)
  threshold override. `--json` emits a machine-readable payload; the
  `--max-instability-delta`, `--max-distance-delta`, and
  `--max-lcom-delta` overrides are tighten-only.
- `vibe-check init [path]` deploys the embedded Review Council agent
  assets into `.opencode/agents/` — skipping existing files by default,
  overwriting with `--force`, and printing a machine-readable summary of
  written/skipped/forced files with `--json`. Path defaults to `.`.
- `divisor-entropy` Review Council agent (embedded source of truth,
  deployed by `vibe-check init`): measures the base↔PR design-quality
  delta via `vibe-check analyze` and `vibe-check diff` inside an isolated
  git worktree and reports a verdict. Runs only on trusted refs.
- `/vibe-check` slash command asset (deployed by `vibe-check init` to
  `.opencode/commands/vibe-check.md`): delegates to the `vibe-check-reporter`
  agent for conversational architectural analysis with three modes —
  summary (traffic-light health indicator), detailed (per-package
  breakdown), and trending (longitudinal metric comparison via Dewey
  snapshots).
  Spec: `openspec/changes/archive/2026-11-24-vibe-check-command-and-reporter/`
- `vibe-check-reporter` agent asset (deployed by `vibe-check init` to
  `.opencode/agents/vibe-check-reporter.md`): interprets Martin coupling
  metrics in natural language, runs `vibe-check analyze` to gather data,
  and stores metric snapshots in Dewey for trend tracking.
  Spec: `openspec/changes/archive/2026-11-24-vibe-check-command-and-reporter/`
- `vibe-check init` now deploys command assets to `.opencode/commands/`
  alongside agent assets in `.opencode/agents/`. The scaffold system
  uses a `deployCategory` helper to iterate both asset categories with
  the same symlink-safe, containment-checked pattern.
  Spec: `openspec/changes/archive/2026-11-24-vibe-check-command-and-reporter/`
- `vibe-check analyze --output <file>` (`-o`) writes the ModuleGraph JSON
  to a file instead of stdout (stdout remains the default; a failed write
  exits with code 2 and a stderr diagnostic without emitting partial
  stdout).

- Drift detection test (`TestEmbeddedAssetsMatchSource`) in `internal/scaffold/`
  verifies that every asset embedded via `//go:embed` matches its deployed copy
  in `.opencode/`. Two new helpers, `assetPaths()` (enumerates embedded asset
  paths) and `assetContent()` (retrieves embedded content by relative path),
  support the test. The test is gated behind `testing.Short()` and provides a
  remediation hint (`vibe-check init --force .`) on failure.
- Architectural drift tracking: `vibe-check analyze --store` enriches
  provenance with git metadata (`commitSHA`, `branch`, `modulePath`) for
  CI-driven snapshot archival. A new `mx-f-architecture-trend` agent
  stores/retrieves snapshots via Dewey MCP, computes windowed linear
  regression trends (7/30/90-day) with R² confidence gating, renders
  Unicode block-character sparklines, and generates drift alerts for
  sustained degradation and projected threshold crossings. Retention
  policies prune daily snapshots > 90 days and weekly-Sunday snapshots
  > 1 year. The `/vibe-check trending` mode is extended from single-
  baseline to multi-snapshot time-series when ≥2 snapshots exist.
  Spec: `openspec/changes/archive/2026-11-24-architectural-drift-tracking/`

### Changed

- `vibe-check analyze` now forces `GOTOOLCHAIN=local` for its
  `go/packages` subprocess, so analysis never downloads a toolchain named
  by a target module's `go.mod`. Trade-off: a trusted module whose
  `go.mod` `toolchain` directive requires a newer-than-local Go must be
  built/analyzed manually.
- Strengthened test assertions across `internal/goadapter` and `metrics/`
  packages: added nil-guard assertions for `goadapter.New()` in 5 tests,
  added return-value assertions for `goadapter.Analyze()`, and added
  explicit `(*limitedBuffer).String()` content assertions. Per-function
  contract coverage rose from 94.4% to 98.2% (no function at 0%).
  Spec: `openspec/changes/archive/2026-11-24-contract-coverage-gap/`
- Enhanced GoDoc annotations on `ExternalAdapter.Analyze`,
  `ExternalAdapter.Capabilities`, `Registry.Register`, `RunAnalyze`,
  `RunDiff`, `RunInit`, and `(*limitedBuffer).Write` to explicitly
  document return-value semantics and mutation contracts.

### Fixed

- Release workflow dispatch: the `release.yml` org-infra reusable workflow
  references used hyphenated filenames that never existed upstream, so
  `workflow_dispatch` failed with HTTP 422 ("workflow was not found"), and an
  undeclared `go-version-file` input was passed to the preflight workflow.
  Both jobs now call the underscore filenames verified at the pinned
  org-infra SHA (`reusable_release_preflight.yml`,
  `reusable_release_goreleaser.yml`) with only the declared `tag` and
  `ci_checks` inputs, and each job grants the permissions its org-infra
  counterpart requires (`contents: write` + `checks: read` for preflight,
  `contents: write` + `id-token: write` for the cosign/syft release job) —
  with only the workflow-level `permissions: {}`, dispatched runs failed at
  startup before any job began. The preflight call also passes the CI job
  check-runs (`lint`, `test`) explicitly: org-infra auto-discovery only
  recognizes its own workflow conventions, and with none present it verified
  an empty check name and aborted the release before creating the tag.
  Restores the ability to cut releases.
  Spec: `openspec/changes/archive/2026-11-25-goreleaser-release-automation/specs/release-workflow/`

## [0.1.0] - 2026-08-31

Initial release: package-level design-quality and architectural metrics
for Go.

### Added

- `vibe-check analyze [path]` computes the Martin coupling metrics suite
  for a Go module — afferent coupling (Ca), efferent coupling (Ce),
  instability, abstractness, distance from the main sequence, LCOM4
  cohesion, and circular-dependency detection — and prints the results
  as JSON on stdout (path defaults to `.`).
- Go language adapter (`internal/goadapter/`) implementing the
  `metrics.Adapter` interface, using `golang.org/x/tools/go/packages`
  for type-aware dependency resolution.
- CI gate threshold flags — `--max-instability`, `--max-distance`,
  `--max-lcom`, and `--no-circular-deps` — so pipelines can fail the
  build (exit code 1) when a module breaches an architectural budget.
  All violations are reported before exit, and JSON is still written to
  stdout.
- `--timeout` flag to bound analysis time (no timeout by default).
- `--version` reporting version, commit, and build date. Binaries
  installed via `go install ...@v0.1.0` (built without ldflags) fall
  back to `runtime/debug` build info, so the reported version stays
  meaningful.
- Go-specific metric extensions surfaced under the JSON `extensions`
  object: `go.interfaceWidth` (method count per exported interface) and
  `go.interfaceProximity` (producer/consumer classification).
- `Extensions map[string]any` field on `ModuleResult` for
  language-specific extension metrics.
- CI workflow (`.github/workflows/ci.yml`) running build, vet, test
  (with `-race` and a coverage profile), and lint, using SHA-pinned
  GitHub Actions.

### Changed

- Output JSON schema version bumped from `1.0` to `1.1` to carry the
  optional `extensions` object. Backward-compatible; existing 1.0
  consumers need no migration.
- `metrics.Validate()` accepts both schema versions `1.0` and `1.1`,
  and now enforces numeric ranges (instability, abstractness, and
  distance in [0, 1]; counts non-negative).
- The external-analyzer trust boundary (`ExternalAdapter.Analyze`) now
  rejects unknown fields via a strict JSON decoder, hardening it against
  malformed subprocess output.

[Unreleased]: https://github.com/zero-dot-force/vibe-check/compare/v0.3.0...HEAD
[0.3.0]: https://github.com/zero-dot-force/vibe-check/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/zero-dot-force/vibe-check/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/zero-dot-force/vibe-check/releases/tag/v0.1.0
