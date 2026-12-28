---
topic: vibe-check-provenance
tier: draft
compiled_at: 2026-12-28T00:34:11Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - vibe-check-provenance-20260930T123019-jay-flowers
  - vibe-check-provenance-20260930T123019-jay-flowers-3
  - ci-cd-20261202T020809-jay-flowers
  - emit-provenance-metadata-20260921T182620-jay-flowers
  - opsxadd-diff-init-provenance-20260929T220032-jay-flowers
  - vibe-check-verdicts-20261030T200447-jay-flowers
---

# vibe-check-provenance

## Rebase before reviewing cross-change dependencies

When a proposal or design references a sibling OpenSpec change that is unmerged or recently merged, refresh local `main` and rebase the feature branch before invoking the Divisor review council; a stale base can make a real dependency look like a “phantom.” [vibe-check-provenance-20260930T123019-jay-flowers]

In the `document-provenance-output` review, all 10 Divisor reviewers returned REQUEST CHANGES because they could not see `add-diff-init-provenance` from the stale branch, even though it existed as branch commit `4c41b72` and had been squash-merged to `origin/main` as `e6e2389`. [vibe-check-provenance-20260930T123019-jay-flowers]

The fix was `git fetch origin && git checkout main && git merge --ff-only origin/main && git checkout <branch> && git rebase main`. [vibe-check-provenance-20260930T123019-jay-flowers]

## Interpret entropy comments in light of live verification

When the `vibe-check` binary is not on `PATH` in the sandbox, the Divisor council’s `divisor-entropy` agent returns COMMENT rather than APPROVE or REQUEST CHANGES because it cannot obtain a live `vibe-check diff` verdict and will not calculate the structural-entropy gates by hand. [vibe-check-provenance-20260930T123019-jay-flowers-3]

The orchestrator’s implementation cross-check (task 4.1) builds the binary and inspects the field shapes in actual `diff --json`, `init --json`, and `analyze -o` output. [vibe-check-provenance-20260930T123019-jay-flowers-3]

A COMMENT with zero findings due to the missing binary is not itself a finding; treat it as equivalent to APPROVE only when the orchestrator’s live verification has already covered the deterministic metric output. [vibe-check-provenance-20260930T123019-jay-flowers-3]

## Account for partial graphs in adapter verdicts

`metrics.ComputeDelta` marks a graph `Unreliable` when its `Status` is not `complete` or it carries a load-error warning, and `DecideVerdict` gives `Unreliable` precedence by forcing `COMMENT` rather than `APPROVE` or `REQUEST_CHANGES`. [vibe-check-verdicts-20261030T200447-jay-flowers]

An adapter that always emits partial graphs therefore disables the entropy and new-cycle gates that would otherwise return `REQUEST_CHANGES` for that language; adapter specs should state that consequence explicitly rather than just saying that `diff` works unchanged. [vibe-check-verdicts-20261030T200447-jay-flowers] The ripwire adapter review exposed this by tracing the spec’s unconditional error-budget warnings and partial-status requirement through `graphUnreliable` in `delta.go` and the verdict precedence in `verdict.go`. [vibe-check-verdicts-20261030T200447-jay-flowers]

## Centralize provenance and test reproducible output

Before extending provenance from `analyze` to `diff` and `init`, extract a shared `producerName` constant and `newProvenanceEnvelope()` constructor and refactor the existing command to use them. [opsxadd-diff-init-provenance-20260929T220032-jay-flowers] This gives all three JSON-emitting commands one place to assemble the producer, version, and timestamp instead of duplicating the `"vibe-check"` literal and the `semanticVersion()` and `time.Now()` calls. [opsxadd-diff-init-provenance-20260929T220032-jay-flowers]

For byte-reproducible output, use an additive `omitempty` pointer field and have `--no-provenance` leave the pointer nil before marshaling, without calling `time.Now()` on that path. [opsxadd-diff-init-provenance-20260929T220032-jay-flowers] Test that two runs with `--no-provenance` produce byte-identical output, and compare `verdict`, `reasons`, `entropyDirection`, and `modules` with and without provenance to verify that provenance is metadata only. [opsxadd-diff-init-provenance-20260929T220032-jay-flowers]

## Keep schema and Go validation in lockstep

In the emit-provenance-metadata change, the embedded JSON Schema required `producer`, `version`, `generatedAt`, and `input` whenever provenance was present, but `validateProvenance` in `metrics/validate.go` required only `input` and checked the other fields only if present. [emit-provenance-metadata-20260921T182620-jay-flowers] As a result, a graph whose provenance contained only `input` passed `metrics.Validate` but failed JSON Schema validation, violating the design’s R2 risk note. [emit-provenance-metadata-20260921T182620-jay-flowers] The first review missed the mismatch because the tests covered absent and complete provenance, but not a partially populated object. [emit-provenance-metadata-20260921T182620-jay-flowers]

Fix this kind of drift in both the validator and its tests: add a negative test for partial provenance with missing required fields, and assert that the validator’s required fields match the schema’s `required` array. [emit-provenance-metadata-20260921T182620-jay-flowers]

## Cross-check reusable workflow pins locally

When reviewing a Dependabot pin bump for a `jflowers/ship` reusable workflow, compare the target SHA and version comment with pins already merged in the repository. [ci-cd-20261202T020809-jay-flowers] In vibe-check, `ci.yml` and `.github/workflows/vibe-check-structural-gate.yaml` already pinned `pr-scope.yml` at `3b0ce8bf47183be402df9eaec16644c213eee5f7 # v0.12.0`, corroborating Dependabot’s SHA-to-tag mapping and providing the strongest local substitute for the CI-003 version-comment check when the source repository’s API was unreachable from the sandbox. [ci-cd-20261202T020809-jay-flowers] Also search the repository for the old SHA to catch stale references and check whether any manifest needs a lockstep update. [ci-cd-20261202T020809-jay-flowers]
