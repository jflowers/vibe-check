---
topic: vibe-check-provenance
tier: draft
compiled_at: 2026-12-15T12:35:19Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - vibe-check-provenance-20260930T123019-jay-flowers
  - vibe-check-provenance-20260930T123019-jay-flowers-3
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
