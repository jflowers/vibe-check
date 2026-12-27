# Design: diff-gate-new-packages

## Context

Issue #237 asked `vibe-check diff --gate` to judge new packages instead of only listing them. PR #244 implements the gate; this change lands the governing `diff-command` spec delta so spec and behavior align at merge.

## D1: Absolute LCOM4, not a fabricated delta

A new package has no base-graph entry, so the delta gates (instability, distance, LCOM) have nothing to compare against. The new gate judges the new package's ABSOLUTE LCOM4 against `MaxNewPackageLCOM` (default 12, inclusive). Instability and distance remain unjudged for new packages. The default of 12 comes from measured data: cohesive packages sit below 10, while sprawl outliers land at 21 and 24.

## D2: Move/rename exemption via 1:1 pairing

`ComputeDelta` pairs each new-package entry with at most one removed package, considering in order: identical last import-path element, identical package name, then an exported-types/abstract-types/total-lines fingerprint (skipped when total lines is zero). A paired package whose LCOM4 grew less than `MaxLCOMDelta` (default 2) over its counterpart is exempt — a move or rename must not be re-litigated by the gate. Pairing only widens the exemption: it never creates a failure and never fabricates a metric delta, so it is entropy-neutral.

## D3: Tighten-only override range

`--max-new-package-lcom` accepts 0–12. Zero fails every new package (the strictest setting); values above 12 or negative values exit 2 with a stderr diagnostic, matching the protected-gate convention of the other threshold flags. The reusable structural gate forwards it as the `max-new-package-lcom` input via the `MAX_NEW_PACKAGE_LCOM` environment variable.

## D4: Entropy direction and reliability

A failing new package is a REQUEST_CHANGES trigger, so the entropy direction reports `degrading`. Unreliable input suppresses the added, removed, and new-package lists entirely, preserving the existing unreliable → COMMENT contract.

## D5: Reason format and ordering

A failing new package emits `new-package-lcom: new module "path" lcom N >= threshold 12`, plus ` (moved from "x/old", lcom delta N >= threshold 2)` when a paired entry fails. New-package reasons sort after per-module reasons, keeping the reason list deterministic.

## Risks / Trade-offs

- The pairing keys are not path-unique: a new high-LCOM package sharing a common name (`service`, `utils`) with an unrelated removed package can take the move exemption. Exploitability is low because pairing only excuses, never fails; a path-adjacency tie-break before the name key is tracked in a follow-up issue filed from the PR #244 review.

## Migration Plan

Spec-only change; no runtime migration beyond what PR #244 already ships. Operators adopt the new failing condition through the PR's code changes, and the CHANGELOG entry documents the exit-1 consequence under `--gate`.
