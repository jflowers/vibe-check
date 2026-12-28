---
topic: review-dispatch
tier: draft
compiled_at: 2026-12-28T00:29:59Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - review-dispatch-20261028T015624-jay-flowers
  - review-dispatch-20261029T155432-jay-flowers
  - review-dispatch-20261031T020521-jay-flowers
  - review-dispatch-20261031T200951-jay-flowers
  - review-dispatch-20261031T200952-jay-flowers
  - feedback-remediation-20261031T222148-jay-flowers
  - ref-validation-20261031T223751-jay-flowers
---

# review-dispatch

## Authorization for review-tooling changes

A PR walkthrough discloses review-tooling changes; it does not authorize changes to dispatch-roster membership, reviewer-capabilities registration, review-matrix advisor lists, or tool-config entries in `.gitignore`. [review-dispatch-20261028T015624-jay-flowers]
The first code review of a council-roster change cannot both adjudicate and authorize it, because that would let the council change its own composition in flight. [review-dispatch-20261028T015624-jay-flowers]

Put tooling changes on a dedicated chore or spec branch, or, if they ride a feature branch, name each affected file in the proposal’s Impact section, cite the governing spec, and record the changes as an erratum before archiving. [review-dispatch-20261028T015624-jay-flowers]
On `opsx/reusable-structural-gate` (2026-10-28), the walkthrough disclosed three riders omitted from the Impact section of `proposal.md`: adding `divisor-entropy` to all four review-matrix advisor mode lists, registering reviewer capabilities, and adding a `review-matrix.override` entry to `.gitignore`. [review-dispatch-20261028T015624-jay-flowers]
The earlier `add-divisor-entropy-agent` spec was the missing authorization record. [review-dispatch-20261028T015624-jay-flowers]

## Recovering failed reviewer runs

A Divisor reviewer can fail without executing, leaving null usage and no findings; recover the failed runs without re-planning. [review-dispatch-20261029T155432-jay-flowers]
Use `dispatch_status` to identify failures, call `redispatch_failed_runs` (DR-FR-002) for all failed runs, and then redispatch any reviewer with a retryable `timeout` by name with a higher timeout. [review-dispatch-20261029T155432-jay-flowers]
On the `init-registers-divisor-entropy` iteration-2 council, `dispatch_review_runs` reported three of seven reviewers failed with null usage; the first redispatch recovered architect and testing, and `divisor-guard` succeeded on a second, targeted redispatch with an explicit 900s timeout. [review-dispatch-20261029T155432-jay-flowers]
The `superseded/` archive preserves the audit trail without including superseded runs in consolidation. [review-dispatch-20261029T155432-jay-flowers]

## Recovering from consolidation schema errors

When `consolidate_dispatch` is called with provenance, a child Divisor finding with an extra `recommendation` field can cause `Unrecognized key: recommendation`; the finalize schema accepts only `severity`, `category`, `description`, `root_cause`, `file`, and `line`. [review-dispatch-20261031T020521-jay-flowers]
Locate the dispatch store at `/var/folders/.../T/opencode/dispatch-<correlation_id>/` using `find $TMPDIR/opencode ~/.local/share/opencode -name "*<correlation-prefix>*"`. [review-dispatch-20261031T020521-jay-flowers]
In each active `run-divisor-*.json` file, remove `recommendation` from every finding, save the file, and rerun `consolidate_dispatch` with the same provenance. [review-dispatch-20261031T020521-jay-flowers]
This recovery finalized correlation `6a572fb3` on `opsx/ripwire-adapter` and wrote `.uf/artifacts/dispatch/<correlation_id>.json`. [review-dispatch-20261031T020521-jay-flowers]
Recommendation text remains available in the returned `proposals` array, including lesson proposals, and the `superseded/` run files retain the original bytes. [review-dispatch-20261031T020521-jay-flowers]

## Verifying the PR tree and patch

In address-feedback dispatches, do not assume the session checkout is the PR head: on PR #75, the checkout was at `main` (`9ccb82d6`), ahead of both the PR base (`814053c`) and the frozen head (`aeca31cf`), so measuring the checkout would have included post-PR commits. [review-dispatch-20261031T200951-jay-flowers]
Before measuring entropy, resolve `HEAD`, the PR branch tip, and the frozen head SHA with `git rev-parse --verify --end-of-options "<ref>^{commit}"`, then confirm that the merge base of the frozen head and `main` equals the caller-provided `base_sha`. [review-dispatch-20261031T200951-jay-flowers]
If `HEAD` differs from the frozen head, create detached worktrees for both the base and the frozen head outside the repository tree, analyze both with the same `vibe-check` binary via `--output`, diff the resulting graphs, and remove both worktrees unconditionally. [review-dispatch-20261031T200951-jay-flowers]

With restricted Bash allowlists, do not infer ancestry from a silent tool result: `git merge-base --is-ancestor A B` prints nothing whether A is an ancestor of B (exit 0) or not (exit 1), and the opencode Bash tool renders both as “(no output)” success. [ref-validation-20261031T223751-jay-flowers]
Misreading that output led to a false conclusion that the PR had already merged into main. [ref-validation-20261031T223751-jay-flowers]
Use stdout to verify ref topology: compare the SHA printed by `git merge-base A B` with A to check ancestry, and use `git rev-parse --verify` to resolve refs. [ref-validation-20261031T223751-jay-flowers]
If you must use `--is-ancestor`, include `echo $?` in the same command so the exit code appears in the captured output. [ref-validation-20261031T223751-jay-flowers]

For dead-code or zero-caller claims in manifest mode, where the diff is not inlined, search the saved patch directly: point the grep tool at the patch’s directory, set `include=<patch-filename>`, and use the identifier as the pattern. [review-dispatch-20261031T200952-jay-flowers]
Searching repository files can give a false “no matches” result when the review session is on a different branch from the PR head. [review-dispatch-20261031T200952-jay-flowers]
On PR #75, searching the checkout for `countSourceFiles` found nothing, but searching the saved patch found all seven occurrences—the definition, GoDoc references, and test calls—confirming that the function had no production callers. [review-dispatch-20261031T200952-jay-flowers]

## Scoping feedback fixes

A feedback-fix commit may touch an unchanged file only if the review feedback explicitly names the file, its text was true before the PR and became false because of the PR, and other project documentation already describes the new behavior, making the unchanged text internally contradictory. [feedback-remediation-20261031T222148-jay-flowers]
If any of these conditions is missing, keep the fix within the files already in the PR diff. [feedback-remediation-20261031T222148-jay-flowers]
On vibe-check PR #75, Item 13 named the unchanged `root.go:14-17` because the PR’s multi-language routing made `rootCmd`’s “for Go codebases” description inaccurate; updating it addressed a downstream effect of the PR, not pre-existing staleness or scope creep. [feedback-remediation-20261031T222148-jay-flowers]
