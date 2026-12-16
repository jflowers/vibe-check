# Proposal: Exclude generated code from LCOM gate

## Why

Proto-regenerating PRs structurally fail the entropy gate (ΔLCOM ≥ 2) because LCOM4 counts every generated accessor as a singleton cohesion component. In a downstream consumer (`reusable_structural_gate.yml` pinned at `v0.4.1`) 51 of 58 LCOM payload came from committed `internal/api/gen/**` bindings, making the gate unusable on proto-based Go repos with no feasible configuration.

## What Changes

- **Go adapter skips generated files when computing LCOM4**: any file whose leading comment carries the canonical Go header `// Code generated ... DO NOT EDIT.` (golangci-lint / `go vet` convention, case-sensitive with the exact token sequence) is excluded from `collectExportedMethods` / `collectFieldAccesses`, so regenerated accessors do not inflate package LCOM. Behavior is zero-config and deterministic.
- **LCOM semantics clarified**: LCOM of a package whose only methods lived in generated files becomes 0 (no human-authored exported methods), which is the intended signal — generated cohesion is not reviewed.
- **Diff gate unchanged**: `DecideVerdict` thresholds and `ΔLCOM ≥ 2` gate are not weakened; the fix corrects the measurement, not the gate. Added/removed/unreliable semantics are unaffected.
- **Observability**: analysis warnings/errors for generated-file handling are not introduced; skipped files are silent by design (matching linter precedent). If needed, a follow-up can surface an info-level count.

BREAKING: none — existing non-generated code produces identical LCOM; repos with committed generated code see lower (corrected) LCOM and fewer false `REQUEST_CHANGES`.

## Capabilities

### New Capabilities
- `generated-file-filter`: Deterministic rule for identifying generated Go source files and excluding them from LCOM cohesion computation. Owns the header-matching contract and its interaction with LCOM output.

### Modified Capabilities
- `go-adapter`: LCOM requirement gains a generated-file exclusion clause; `collectExportedMethods` MUST skip files matched by the generated-file rule, and scenarios are added for proto-regenerated fixtures.

## Impact

- **Affected code**: `internal/goadapter/lcom.go` (header check + filtered collection), `internal/goadapter/lcom_test.go` + test fixtures, GoDoc in `internal/goadapter/doc.go` if needed. No change to `metrics/`, `metrics/delta.go`, `metrics/verdict.go`, `cmd/vibe-check/*`, or `reusable_structural_gate.yml`.
- **APIs**: none.
- **Dependencies**: none.
- **Consumer effect**: proto-based repos (e.g., a downstream consumer) stop failing the gate on mechanical regeneration; non-proto repos are unaffected. Rollback is deleting the header check (one predicate).
- **Deferred (explicit non-goals)**: CLI/reusable-workflow exclude patterns and per-module allowance policy files. See `design.md` §Alternatives for the trade-off analysis that selected header awareness over those options.
