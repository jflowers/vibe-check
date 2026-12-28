---
topic: metric-fidelity
tier: draft
compiled_at: 2026-12-28T00:28:14Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - metric-fidelity-20261031T204440-jay-flowers
  - metric-fidelity-20261031T234612-jay-flowers
  - metric-fidelity-20261031T234622-jay-flowers
  - adapter-design-20261031T204446-jay-flowers
  - address-feedback-20261031T223740-jay-flowers
  - address-feedback-20261031T223757-jay-flowers
  - ripwire-adapter-20261031T200943-jay-flowers
  - security-posture-verification-20261031T020452-jay-flowers
  - vibe-check-adapters-20261031T204451-jay-flowers
  - zero-waste-20261031T020501-jay-flowers
  - zero-waste-20261101T172950-jay-flowers
---

# metric-fidelity

## Audit zero-valued metrics

Before treating a hardcoded zero as inert, check every downstream consumer and the adapter’s convention for disclosing unsupported metrics [metric-fidelity-20261031T204440-jay-flowers]. A zero substituted for a measured value is an undocumented approximation under Constitution VI: populate the field from already-parsed data and document how it is sourced in the `doc.go` matrix, or disclose the approximation in all three places—a warning that names the field, a sourcing-matrix entry, and a README caveat row [metric-fidelity-20261031T204440-jay-flowers].

In vibe-check PR #75, `ripwireadapter` initially hardcoded `ModuleResult.TotalLines` to zero because duplication was unsupported, even though `cc.json` already contained per-file `Loc` and the Go adapter populated the same field from real data [metric-fidelity-20261031T204440-jay-flowers]. The report used the field both to sort modules by size (`render.go:582`) and to compute the graph’s total line count (`render.go:801`), so every ripwire-backed graph showed zero total lines and lost meaningful size ordering [metric-fidelity-20261031T204440-jay-flowers]. The warning named only duplication, and `assembly_test.go` reinforced the wrong explanation by pinning the line count to zero with the rationale “duplication unsupported” [metric-fidelity-20261031T204440-jay-flowers].

For a hybrid-sourcing adapter, compare every emitted `ModuleResult` and `ModuleGraph` field—not just computed metrics—against the design spec, the `doc.go` sourcing matrix, the README capability table, and the adapter’s warning codes [adapter-design-20261031T204446-jay-flowers, vibe-check-adapters-20261031T204451-jay-flowers]. Give each field a source, an explicit documented omission, or the unsupported-metric treatment: a zero value paired with a machine-coded warning and a sourcing-matrix entry [adapter-design-20261031T204446-jay-flowers, vibe-check-adapters-20261031T204451-jay-flowers]. In PR #75, the matrix covered Ca, Ce, Instability, Abstractness, LCOM4, Distance/Zone, Cycles, and Duplication, but omitted `ModuleResult.TotalLines`; zero was legal under the shared GoDoc, so neither validation nor CI caught the missing disclosure [adapter-design-20261031T204446-jay-flowers]. Tests that pin a zero must explain why that particular field is zero, and reviewers should check recorded goldens too: both ripwire goldens used `reflect.DeepEqual` on `Modules`, preserving the placeholder even though it was not a measurement [adapter-design-20261031T204446-jay-flowers, vibe-check-adapters-20261031T204451-jay-flowers].

## Keep the shared contract in sync

Changing what zero means is a contract change: update the shared type’s GoDoc and any schema description in the same commit, and have golden notes refer to that contract [metric-fidelity-20261031T234612-jay-flowers]. The PR #75 fix populated `TotalLines` by summing line counts from `cc.json`, and the golden ledger explicitly treated zero for a config-only module as a measured count rather than a “not determined” sentinel [metric-fidelity-20261031T234612-jay-flowers]. The `ModuleResult.TotalLines` GoDoc in `metrics/graph.go` still said “Zero indicates the line count could not be determined,” leaving consumers with a shared contract that contradicted the adapter’s documented behavior [metric-fidelity-20261031T234612-jay-flowers].

## Disclose sourcing changes wherever users rely on the metric

For each newly populated `ModuleResult` field, enumerate its consumers—including the report renderer, diff engine, and threshold flags—and update the applicable disclosure surfaces: the adapter’s `doc.go` matrix, README sourcing and caveat tables, warning codes, and the CHANGELOG entry [metric-fidelity-20261031T234622-jay-flowers]. Document what the tool actually counts: ripwire counts physical lines and excludes config files, whereas the Go adapter counts significant lines, a distinction that matters when the report aggregates line counts or ranks modules by size [metric-fidelity-20261031T234622-jay-flowers]. The PR #75 fix updated `doc.go`, the recorded goldens, and the testdata ledger, but left the README’s “Metric sources (Python / TypeScript)” table, the warning stream, and CHANGELOG Unreleased silent about the change [metric-fidelity-20261031T234622-jay-flowers]. An internal testdata ledger is not a substitute for user-facing disclosure [metric-fidelity-20261031T234622-jay-flowers].

When deriving a source metric from a tool’s file census, filter non-source `File` nodes before aggregating: ripwire’s census also indexes `package.json` and `tsconfig.json` [vibe-check-adapters-20261031T204451-jay-flowers].

## Verify substitutions in guard inputs

When assembly substitutes a different input for the one a guard documents, check both overcounting and undercounting, and verify whether another warning merely happens to cover the resulting gap [ripwire-adapter-20261031T200943-jay-flowers]. In PR #75, the zero-coupling guard was documented to use the filesystem source count from `countSourceFiles`, but initially received `len(ccFiles)`, the `cc.json` export census [ripwire-adapter-20261031T200943-jay-flowers]. The TypeScript fixture had five `File` nodes for three source files because it included `package.json` and `tsconfig.json`, while the Python export omitted the denylist-pruned `operations/build/` subtree that the documented filesystem walk would include [ripwire-adapter-20261031T200943-jay-flowers]. Overcounting makes the guard fire more often, but undercounting could keep it from firing if all sources were under denylisted directories; in that case, partial status depended on the separate denylist-pruned warning [ripwire-adapter-20261031T200943-jay-flowers]. Reconcile the GoDoc, user-facing warning text, and failure-mode tests before accepting a substitute input; incidental coverage can disappear if the other warning is reordered, removed, or narrowed [ripwire-adapter-20261031T200943-jay-flowers].

## Distinguish CI measurement from enforcement

Before accepting feedback that CI does not measure a new package, read the actual workflows for analysis scope, path filters, and threshold flags, then check how the delta engine handles modules absent from the base graph [address-feedback-20261031T223740-jay-flowers, address-feedback-20261031T223757-jay-flowers]. In PR #75, `structural-gate.yml` ran whole-repo `vibe-check analyze` on both head and base, the diff listed new modules under Added, `ci.yml` applied the coverage ratchet through the package’s `coverage-floors.json` registration, and divisor-entropy drift tracking stored whole-repo snapshots [address-feedback-20261031T223740-jay-flowers, address-feedback-20261031T223757-jay-flowers]. Feedback that quotes analyzer-produced Ca/Ce/I/LCOM values is itself evidence that the package was measured [address-feedback-20261031T223740-jay-flowers, address-feedback-20261031T223757-jay-flowers].

The gap was enforcement, not measurement: `metrics/delta.go` treats Added modules as report-only, with no Delta entry or gate effect, and `reusable_structural_gate.yml` assigns enforcement solely to `diff --gate` rather than wiring absolute `--max-*` ceilings into CI [address-feedback-20261031T223740-jay-flowers]. Agent review of absolute metrics compensates at introduction time; AD-002 and AD-003 are agent-review rules, not CI ceilings [address-feedback-20261031T223757-jay-flowers]. Treat a proposal for absolute ceilings as an author decision and a separate, spec-first change, not an inline feedback fix [address-feedback-20261031T223757-jay-flowers]. A uniform `--max-instability` ceiling would fail established adapter profiles, whose efferent-heavy role puts them near I≈0.94 with Ca=1 from the CLI, so enforcement needs to account for the package profile [address-feedback-20261031T223740-jay-flowers].

## Verify security claims at adapter call sites

A compliance table’s “Security by Default: PASS” claim is not evidence that a new adapter applies the control; verify the call site in the adapter itself when the control is applied per adapter rather than centrally [security-posture-verification-20261031T020452-jay-flowers]. The ripwire proposal claimed path validation, but `internal/ripwireadapter/` had no `ValidateProjectPath` call and used only a `Stat` plus `IsDir` check in `checkProjectDir`, which did not provide the claimed traversal rejection and symlink resolution [security-posture-verification-20261031T020452-jay-flowers]. When reviewing a new `metrics.Adapter` for Go adapter security parity, check for `ValidateProjectPath`, `SanitizeEnvironment`, and bounded output capture [security-posture-verification-20261031T020452-jay-flowers].

## Sweep for stale scaffolding and unused derived state

At final assembly, search for callers of every helper, remove “not yet wired” comments once wiring lands, and verify each GoDoc claim about suppliers and callers against the implementation [zero-waste-20261031T020501-jay-flowers]. The initial guard wiring left `countSourceFiles` orphaned, a comment saying nothing called the guard, and both GoDocs naming the wrong supplier; this was a behavior change, not just dead code, because a post-prune census replaced a deliberately unfiltered walk [zero-waste-20261031T020501-jay-flowers]. The same sweep should catch dead branches, unused wrappers and constants, and test-only helpers left in production files; the ripwire adapter had a dead `--exclude` loop, an uncalled `checkRipwirePin` wrapper, cycle-cap constants whose values were hardcoded in the warning, and test-only `cc.json` helpers in production files [zero-waste-20261031T020501-jay-flowers].

Search for production readers of every derived field as well as callers of every helper: a field can still be written in production and asserted in tests after the design has moved its real consumers elsewhere [zero-waste-20261101T172950-jay-flowers]. The PR #75 cleanup addressed the `countSourceFiles` wiring, cycle-cap constants, and `checkRipwirePin`, but missed the `mappedModule.InternalOut/InternalIn/ExternalOut` counters, which production incremented and only tests read [zero-waste-20261101T172950-jay-flowers]. Their GoDoc still claimed they fed cycle derivation and external accounting, even though `deriveCycles` used `mapping.Edges` and Ca/Ce came directly from the arch table [zero-waste-20261101T172950-jay-flowers].
