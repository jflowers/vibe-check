# Proposal: Judge new packages on absolute LCOM4 under the diff gate

## Why

PR #244 teaches `vibe-check diff` to judge new packages under the gate (issue #237): `ComputeDelta` records a `NewPackages` list that pairs each added package with a removed counterpart when the evidence indicates a move or rename, and `DecideVerdict` fails any new package whose absolute LCOM4 reaches `MaxNewPackageLCOM` (default 12, inclusive) unless the move exemption applies. The implementation, tests, the tighten-only `--max-new-package-lcom` CLI flag, and the reusable-gate input landed in the PR — but the governing `diff-command` spec still requires, in two places, that packages present in only one graph MUST NOT contribute to any threshold gate evaluation. The PR review flags that contradiction as a HIGH intent-drift finding (`metrics/verdict.go:43`). Spec-First Development expects a spec delta to precede or accompany its behavior change, so this change lands the `diff-command` delta in the same PR and keeps the gate and the governing contract aligned at merge. It complements documentation tracker #243.

## What changes

- **MODIFIED Requirement: Structural Delta Computation** — every added package is additionally recorded as a new-package entry carrying its import path and absolute LCOM4; each entry is paired with at most one removed package as move evidence (identical last import-path element, then package name, then an exported-types/abstract-types/total-lines fingerprint), recording the counterpart's import path and LCOM4; pairing only widens the move exemption and never fabricates a delta; removed packages still produce no spurious metric delta; the added/removed reports remain informational.
- **MODIFIED Requirement: Deterministic Verdict** — the REQUEST_CHANGES gate list gains the new-package absolute-LCOM4 gate (default 12, inclusive) with the move/rename exemption (a paired package whose LCOM4 grew less than the LCOM delta threshold, default 2, over its counterpart); `--max-new-package-lcom` joins the tighten-only override flags (values above 12 or negative exit 2); a failing new package makes the entropy direction degrading; a new-package reason names the module, its LCOM4, and the threshold, and a failing paired entry also names the counterpart and LCOM delta.

## Out of scope

- The `vibe-check init --ci` caller template's commented threshold block, which the `init-ci-scaffolding` spec pins to three overrides — tracked in a follow-up issue filed from the PR #244 review.
- The CHANGELOG `Spec:` citation and operator-facing upgrade notes for the new-package entry — tracked in follow-up issues filed from the PR #244 review.
- Hardening the pairing keys with a path-adjacency tie-break before the package-name key — tracked in a follow-up issue filed from the PR #244 review.
- A zero-value-thresholds regression test for `MaxNewPackageLCOM` — tracked in a follow-up issue filed from the PR #244 review.
