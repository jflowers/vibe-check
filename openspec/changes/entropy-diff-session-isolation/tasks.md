# Tasks

## 1. Provenance commit SHA and schema 1.4 (metrics + analyze)

- [x] 1.1 Bump `metrics.SchemaVersionCurrent` from `"1.3"` to `"1.4"` in
  `metrics/graph.go`, update the `ProvenanceInput` GoDoc (`CommitSHA` populated
  whenever git metadata resolves regardless of `--store`; `Branch` stays
  `--store`-gated; both remain metadata that never affect metrics), and declare
  the optional `commitSHA`, `branch`, `sourceTool`, `sourceToolVersion`, and
  `sourceToolCommit` string properties under `provenance.input` in
  `metrics/modulegraph.schema.json` with the `schemaVersion` enum extended to
  `"1.4"`. Verify with `go build ./...` and a JSON parse of the schema file.
- [x] 1.2 Extend `metrics/validate.go`: accept `schemaVersion` `"1.0"` through
  `"1.4"` in `validateTopLevel`, and type-check the five optional
  `provenance.input` string fields when present in `validateProvenance` (a
  non-string `commitSHA` fails validation). Add table-driven cases to
  `metrics/validate_test.go` covering: a `1.4` document accepted, `1.0`–`1.3`
  documents still accepted, a numeric `commitSHA` rejected, and absent
  optional fields accepted. Verify with `go test -race -count=1 ./metrics/`.
- [x] 1.3 Move commitSHA resolution out of the `--store` gate in
  `cmd/vibe-check/analyze.go` (`resolveGitMetadata` runs whenever provenance
  is emitted; only `branch` assignment stays inside `if opts.Store`), and
  update the `--store` flag help and command long help (now documents
  `--store` as adding `branch`, `commitSHA` as always-on in a git repo, and
  schema version `1.4`). In `cmd/vibe-check/analyze_test.go`: update the
  schema-version pin at the `SchemaVersion != "1.3"` assertion to `"1.4"`, and
  add `TestRunAnalyze_CommitSHAWithoutStore` mirroring
  `TestRunAnalyze_StoreEnrichesProvenance` but without `Store: true` —
  asserting `Provenance.Input.CommitSHA` is 40 hex chars and
  `Provenance.Input.Branch` is empty — plus degenerate-git-state cases:
  analyzing a `t.TempDir()` that is not a git repository and a freshly
  `git init`-ed directory (unborn HEAD) both omit `commitSHA` (never emit
  an empty string) while the analysis otherwise succeeds, and a `--store`
  variant of the non-repository case asserts the serialized
  `provenance.input` object contains no `commitSHA` and no `branch` keys
  (omitted, never empty strings), superseding the snapshot-storage
  capability's stale empty-string scenario. Verify with
  `go test -race -count=1 -run 'TestRunAnalyze' ./cmd/vibe-check/`.
- [x] 1.4 Sweep stale schema-version references in doc comments and repo
  docs: `internal/goadapter/adapter.go` and `internal/goadapter/doc.go`
  ("conforms to schema version" strings), `cmd/vibe-check/main.go`, and
  `AGENTS.md` (three `1.3` pins: the Project Structure
  `modulegraph.schema.json` line, the `validate.go` accepted-version
  description, and the Architecture Layer 1 schema reference); also verify
  `metrics/doc.go` carries no version pin (it currently has none — assert
  it stays that way). Verify with `grep -rn '"1.3"' --include='*.go'
  metrics/ cmd/ internal/` returning matches only in test fixtures/inputs
  (which intentionally stay at `1.3` to prove backward compatibility),
  `grep -n '1\.3' AGENTS.md` returning no schema-version pins, and
  `go vet ./...` passing.

## 2. diff input identity verification

- [x] 2.1 Add a pure, exported identity check to `metrics/` (new
  `metrics/identity.go`, suggested `VerifyInputIdentity(base, pr *ModuleGraph,
  expectBaseSHA, expectPRSHA string) error` plus
  `ValidateExpectationSHA(value, flagName string) error`): the validator
  rejects any non-empty expectation that is not a 40-character lowercase
  hexadecimal string; the identity check errors when both graphs carry
  non-empty `provenance.input.modulePath` and the values differ, or when an
  expectation is set and the corresponding graph's `commitSHA` is missing or
  unequal; nil when the data needed for a check is absent and no expectation
  covers it. Error strings must name both module paths, or expected vs found
  SHA, or the flag and its format violation. Add `metrics/identity_test.go`
  table-driven tests for every scenario in the `diff-command` delta's Input
  Identity Verification, Expectation Flag Validation, Fail-Closed
  Ordering, and Skipped-Check Warning requirements,
  including abbreviated-SHA and non-hex expectation values. Verify with
  `go test -race -count=1 ./metrics/`.
- [x] 2.2 Wire the check into `RunDiff` in `cmd/vibe-check/diff.go`: call
  `ValidateExpectationSHA` at flag validation (exit 2, wrapped error,
  nothing written to Stdout) before either input file is read, and
  `VerifyInputIdentity` after unmarshal and before `ComputeDelta`; add
  `--expect-base-sha` / `--expect-pr-sha` string flags to `diffCmd()`
  (empty default = check disabled), documenting them in the command long
  help. Extend `cmd/vibe-check/diff_test.go` with table-driven cases
  asserting: mismatched modules exit 2 with no stdout payload; expectation
  mismatch and missing-commitSHA each exit 2; a non-40-hex expectation (for
  example an abbreviated SHA) exits 2 before the input files are read;
  a malformed expectation fires first even when the inputs would also
  fail the identity checks (Fail-Closed Ordering);
  matching expectations produce a normal verdict and exit 0;
  provenance-less fixture pairs (the existing `improved`/`declined` goldens)
  keep byte-identical report payloads while a warning naming the skipped
  module-identity check is emitted on standard error (the warning never
  enters the report or its goldens). Verify with
  `go test -race -count=1 -run 'TestRunDiff' ./cmd/vibe-check/`.
- [x] 2.3 Add fixtures under `cmd/vibe-check/testdata/diff/` for the new
  cases (a same-schema pair with differing `modulePath` values, and a pair
  with matching `commitSHA`s usable for expectation tests), following the
  existing fixture naming and the directory README. Verify with
  `go test -race -count=1 ./cmd/vibe-check/` and by confirming existing
  goldens pass unchanged.
- [x] 2.4 Document the new flags and sweep every schema-version pin in
  `README.md`: the `vibe-check diff` section (usage line, the fail-closed
  semantics, and the divisor-agent usage example passing resolved SHAs), the
  Flags table `--store` row (now documents `branch` as store-only and
  `commitSHA` as always-on in a git repo), the analyze Output prose and JSON
  example (`schemaVersion` `1.3` → `1.4`), and the drift-tracking section's
  provenance semantics. Verify the documented commands run as written against
  the test fixtures and that no stale schema-version pin remains.

## 3. divisor-entropy agent asset

- [x] 3.1 Update the embedded asset
  `internal/scaffold/assets/agents/divisor-entropy.md`: add the two allowlist
  entries (`mktemp -d /tmp/vibe-entropy.XXXXXXXXXX` as an exact literal,
  `rm -rf /tmp/vibe-entropy.??????????` with exactly ten `?`); rewrite the
  delta workflow to create the workspace first
  (`mktemp -d /tmp/vibe-entropy.XXXXXXXXXX`), validate the captured path
  against `^/tmp/vibe-entropy\.[A-Za-z0-9]{10}$` before use and degrade
  without any fixed-path fallback when the capture is empty, denied, or
  non-conforming, place the worktree and both `--output` files inside it,
  pass `--expect-base-sha`/`--expect-pr-sha` to
  `vibe-check diff`, stop before `diff` when either analyze exits with a
  code other than 0 or 1 (exit 1 proceeds; the exit code is the fail-stop
  signal because the asset's allowlist has no file-read primitive), pass any
  diff partial/unreliable-measurement verdict through as degraded without
  reclassifying it, and always remove worktree then workspace; extend
  Graceful Degradation with the failed-analyze,
  workspace-creation-failure, and threshold-exit-1 clauses; extend
  the Security section with the scoped-entry rationale (the matcher's
  whole-value wildcard semantics, the accepted ten-`?` residual and its
  workspace-validation mitigation, why the entries are shaped as they are,
  and why they must not be widened). Verify by reading the rendered asset
  against every scenario in the `divisor-entropy-agent` delta spec.
- [x] 3.2 Update `internal/scaffold/contract_test.go`: the allowlist
  set-equality list grows to the eleven entries — the seven git entries
  (`git merge-base *`, `git rev-parse *`, `git worktree add *`,
  `git worktree remove *`, `git worktree prune`, `git fetch origin *`,
  `git check-ref-format *`) plus `vibe-check analyze *`,
  `vibe-check diff *`, `mktemp -d /tmp/vibe-entropy.XXXXXXXXXX`, and
  `rm -rf /tmp/vibe-entropy.??????????` — asserting the two new ones are
  present verbatim and no others, and add assertions that the asset body
  contains the `mktemp -d /tmp/vibe-entropy.XXXXXXXXXX` instruction and no
  bare/fixed-path output guidance (e.g. no `--output /tmp/base.json`).
  Verify with `go test -race -count=1 ./internal/scaffold/`.
- [x] 3.3 Regenerate the deployed copy with `go run ./cmd/vibe-check init
  --force .` and confirm the scaffold drift test passes and `git status`
  shows `.opencode/agents/divisor-entropy.md` as the only deployed-asset
  change. Verify with `go test -race -count=1 -run 'Drift' ./internal/scaffold/`.

## 4. Integration and release readiness

- [x] 4.1 Add the `CHANGELOG.md` entry for the change: per-run workspace
  isolation and fail-stop in the divisor-entropy agent, `diff`
  `--expect-base-sha`/`--expect-pr-sha` and module-mismatch refusal,
  always-populated `commitSHA`, schema `1.4`. Verify the entry renders and
  matches the shipped behavior.
- [x] 4.2 File the documentation issue required by the AGENTS.md
  documentation gate (user-facing CLI and provenance changes). Verify the
  issue exists and references this change.
- [x] 4.3 Run full CI parity derived from `.github/workflows/ci.yml`:
  `go build ./...`, `go test -race -count=1 ./...`,
  `go vet ./...`, `golangci-lint run ./...` (when configured), and
  `go run ./cmd/coverage-ratchet --profile coverage.out --floors
  coverage-floors.json` after generating the profile with
  `go test -race -count=1 -coverprofile=coverage.out ./...`. Verify every
  step exits 0 and no floor drops are attempted.

## Workflow follow-up

- Run `/uf.review-council` before PR submission and resolve all REQUEST
  CHANGES findings (council governance protocol).
- Archive the change with `openspec archive` after the review requirements
  are satisfied.
