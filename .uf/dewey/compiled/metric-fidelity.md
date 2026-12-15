---
topic: metric-fidelity
tier: draft
compiled_at: 2026-12-15T12:30:04Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - metric-fidelity-20261031T204440-jay-flowers
  - metric-fidelity-20261031T234612-jay-flowers
  - metric-fidelity-20261031T234622-jay-flowers
---

# metric-fidelity

## Audit zero-valued metrics

Before treating a hardcoded zero as inert, check every downstream consumer and the adapter’s convention for disclosing unsupported metrics [metric-fidelity-20261031T204440-jay-flowers]. A zero substituted for a measured value is an undocumented approximation under Constitution VI: populate the field from already-parsed data and document how it is sourced in the `doc.go` matrix, or disclose the approximation in all three places—a warning that names the field, a sourcing-matrix entry, and a README caveat row [metric-fidelity-20261031T204440-jay-flowers].

In vibe-check PR #75, `ripwireadapter` initially hardcoded `ModuleResult.TotalLines` to zero because duplication was unsupported, even though `cc.json` already contained per-file `Loc` and the Go adapter populated the same field from real data [metric-fidelity-20261031T204440-jay-flowers]. The report used the field both to sort modules by size (`render.go:582`) and to compute the graph’s total line count (`render.go:801`), so every ripwire-backed graph showed zero total lines and lost meaningful size ordering [metric-fidelity-20261031T204440-jay-flowers]. The warning named only duplication, and `assembly_test.go` reinforced the wrong explanation by pinning the line count to zero with the rationale “duplication unsupported” [metric-fidelity-20261031T204440-jay-flowers].

## Keep the shared contract in sync

Changing what zero means is a contract change: update the shared type’s GoDoc and any schema description in the same commit, and have golden notes refer to that contract [metric-fidelity-20261031T234612-jay-flowers]. The PR #75 fix populated `TotalLines` by summing line counts from `cc.json`, and the golden ledger explicitly treated zero for a config-only module as a measured count rather than a “not determined” sentinel [metric-fidelity-20261031T234612-jay-flowers]. The `ModuleResult.TotalLines` GoDoc in `metrics/graph.go` still said “Zero indicates the line count could not be determined,” leaving consumers with a shared contract that contradicted the adapter’s documented behavior [metric-fidelity-20261031T234612-jay-flowers].

## Disclose sourcing changes wherever users rely on the metric

For each newly populated `ModuleResult` field, enumerate its consumers—including the report renderer, diff engine, and threshold flags—and update the applicable disclosure surfaces: the adapter’s `doc.go` matrix, README sourcing and caveat tables, warning codes, and the CHANGELOG entry [metric-fidelity-20261031T234622-jay-flowers]. Document what the tool actually counts: ripwire counts physical lines and excludes config files, whereas the Go adapter counts significant lines, a distinction that matters when the report aggregates line counts or ranks modules by size [metric-fidelity-20261031T234622-jay-flowers]. The PR #75 fix updated `doc.go`, the recorded goldens, and the testdata ledger, but left the README’s “Metric sources (Python / TypeScript)” table, the warning stream, and CHANGELOG Unreleased silent about the change [metric-fidelity-20261031T234622-jay-flowers]. An internal testdata ledger is not a substitute for user-facing disclosure [metric-fidelity-20261031T234622-jay-flowers].
