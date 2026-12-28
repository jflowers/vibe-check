---
topic: ci-cd
tier: draft
compiled_at: 2026-12-28T00:23:02Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - ci-cd-20261027T162127-jay-flowers
  - ci-cd-20261027T162130-jay-flowers
  - ci-cd-20261027T162132-jay-flowers
  - ci-cd-20261027T170319-jay-flowers
  - ci-cd-20261028T004026-jay-flowers
  - ci-cd-20261028T004640-jay-flowers
  - ci-cd-20261028T005833-jay-flowers
  - ci-cd-20261028T010649-jay-flowers
  - ci-cd-20261028T015606-jay-flowers
  - ci-cd-20261028T015627-jay-flowers
  - ci-cd-20261028T015636-jay-flowers
  - ci-cd-20261028T121441-jay-flowers
  - ci-cd-20261028T141718-jay-flowers
  - ci-cd-20261028T141720-jay-flowers
  - ci-cd-20261202T020813-jay-flowers
  - ci-cd-20261216T184226-jay-flowers
---

# ci-cd

## Pin and verify reusable release workflows

For `complytime/org-infra`, CI-010 uses the underscore prefix: the release workflows are `reusable_release_preflight.yml` and `reusable_release_goreleaser.yml`, verified at commit `58194ad2d1b24803263cac6fd1b54422e3c208dd`. [ci-cd-20261027T162127-jay-flowers, ci-cd-20261027T162130-jay-flowers, ci-cd-20261027T162132-jay-flowers]
The earlier guidance to use hyphens is superseded: those filenames did not exist at the pinned commit, and the resulting `release.yml` passed YAML validation but failed on dispatch with HTTP 422, “workflow was not found.” [ci-cd-20261027T162127-jay-flowers, ci-cd-20261027T162130-jay-flowers, ci-cd-20261027T162132-jay-flowers]

Before adding or updating an external workflow pin, check the exact filename and declared inputs in the upstream repository at that commit; for example, do not pass `go-version-file` to the preflight workflow, which does not declare it. [ci-cd-20261027T162130-jay-flowers, ci-cd-20261027T162132-jay-flowers]
When a stored learning contradicts the governing convention, verify it against the pinned upstream source and correct the stale learning rather than changing the code to match it. [ci-cd-20261027T162127-jay-flowers, ci-cd-20261027T162130-jay-flowers]

Commit-time validation and ordinary PR CI do not resolve external `uses:` references or validate their `with:` inputs for a dispatch-only release workflow. [ci-cd-20261027T162132-jay-flowers, ci-cd-20261027T170319-jay-flowers]
Before relying on a fix for a real release, dispatch the workflow with a deliberately invalid tag such as `verify-dispatch`: the expected result is that workflow resolution succeeds and preflight rejects the tag on semver validation before any tag is created or release artifact is built. [ci-cd-20261027T170319-jay-flowers]
Run `gh workflow run <workflow> --ref <branch>` against the fix branch if the workflow is already registered on the default branch; otherwise, verify immediately after merge. [ci-cd-20261027T170319-jay-flowers]

Dependabot rewrites the pinned SHA but does not adapt `with:` inputs, so even a minor-version interface change can go unnoticed until the next dispatch. [ci-cd-20261202T020813-jay-flowers]
Confirm that the first release after a pin bump succeeds. [ci-cd-20261202T020813-jay-flowers]
The residual risk is low because the workflow fails closed: dispatch preflight runs before tag creation, so an incompatible pin does not result in a broken artifact being published. [ci-cd-20261202T020813-jay-flowers]

## Audit the move to a central dependency merge gate

When replacing an in-repo Dependabot automerge workflow with a central merge gate such as bump-bot in `unbound-force/dependency-ops`, review merge observability, pin-adoption latency, and activation sequencing. [ci-cd-20261216T184226-jay-flowers]

**Merge observability:** Merges made with `GITHUB_TOKEN` suppress push events, so automated dependency merges did not trigger `ci.yml` on main. [ci-cd-20261216T184226-jay-flowers]
Main could therefore accumulate unverified dependency merges between CI-passing commits, weakening the assumption in `release.yml` preflight that CI checks passed on HEAD. [ci-cd-20261216T184226-jay-flowers]
Merging with an App token triggers push CI on main and closes that gap. [ci-cd-20261216T184226-jay-flowers]

**Pin-adoption latency:** Own-org reusable-workflow pin bumps, such as `jflowers/ship` pins in `ci.yml` and `release.yml`, move from merging immediately after required checks to requiring gate reviewer approval and a cooldown. [ci-cd-20261216T184226-jay-flowers]
The 14-day cooldown for GitHub Actions updates can leave callers up to two weeks behind upstream releases. [ci-cd-20261216T184226-jay-flowers]
The tradeoff is latency, not release safety: an incompatible pin still fails closed at dispatch. [ci-cd-20261216T184226-jay-flowers]

**Activation sequencing:** Because the cutover spans repositories, record the plan to merge the gate-registration PR on the same day as the retirement in a `dependabot.yml` comment or the gate repository’s runbook, not just in PR bodies. [ci-cd-20261216T184226-jay-flowers]
Document the fallback in the same place: manually merge Dependabot PRs if the gate is late or unavailable. [ci-cd-20261216T184226-jay-flowers]

## Dogfood locally and fail closed on missing PR context

A same-repository caller must use a literal reference such as `./.github/workflows/reusable_structural_gate.yml`: job-level `uses:` does not accept expressions, and the local form does not accept `@ref` because it resolves from the caller’s own ref. [ci-cd-20261028T010649-jay-flowers, ci-cd-20261028T015636-jay-flowers]
Document this local-reference exception to CI-001 in the design decisions; external callers must still pin to a full 40-character commit SHA. [ci-cd-20261028T015636-jay-flowers]
For a local reference, `actionlint` checks that the callee exists, declares `workflow_call`, and accepts the supplied `with:` inputs, so a clean lint run provides meaningful pre-merge evidence that is not available for cross-repository references. [ci-cd-20261028T010649-jay-flowers]

A gate that compares against `github.event.pull_request.base.sha` can pass without checking anything when called on a non-PR event: the base ref is empty, checkout falls back to the event SHA, and the gate compares head against itself. [ci-cd-20261028T010649-jay-flowers, ci-cd-20261028T015606-jay-flowers]
In a caller that also triggers on non-PR events, put `if: github.event_name == 'pull_request'` on the calling job. [ci-cd-20261028T010649-jay-flowers, ci-cd-20261028T015606-jay-flowers]
In the callee, also route the base SHA through a step environment variable and emit `::error::` and exit nonzero if it is empty, before checkout can use it as a ref. [ci-cd-20261028T015606-jay-flowers]
The vibe-check dogfood caller shipped with the event guard; the callee-side check was a review recommendation, not a shipped safeguard. [ci-cd-20261028T015606-jay-flowers]

## Keep fork PR execution least-privileged

By default, `actions/checkout` persists job credentials for later steps, so a reusable gate that builds or analyzes untrusted PR code should set `persist-credentials: false` on every checkout that does not need subsequent Git remote access. [ci-cd-20261028T004640-jay-flowers]
Treat compilation and analysis as part of that execution surface, not just explicit test steps: cgo, build steps, make targets, and code-generation scripts can run over the working tree. [ci-cd-20261028T004640-jay-flowers]

On `pull_request`, a same-repository dogfood job resolves its local callee from the PR merge ref, so a fork author who can change the caller can also change the callee; that gives the author no more authority than changing the calling workflow itself. [ci-cd-20261028T141718-jay-flowers]
The vibe-check dogfood job deliberately accepts fork PRs under the restricted fork-run model: a read-only `GITHUB_TOKEN`, no exposed secrets, and maintainer approval where required. [ci-cd-20261028T141718-jay-flowers]
Do not carry this reasoning over to `pull_request_target`: the workflow comes from the trusted base and can have write credentials and secrets, so guard against checking out and executing fork PR code in that privileged context. [ci-cd-20261028T141718-jay-flowers]
The build-from-source self-gate retains its fork guard for a separate reason: it builds the PR’s own source into the binary that is supposed to enforce the gate. [ci-cd-20261028T141718-jay-flowers]

## Forward inputs as arguments, not shell source

Optional `workflow_call` string inputs default to empty strings, so test for a nonempty value with `[ -n "$VAR" ]` rather than testing whether the variable exists. [ci-cd-20261028T005833-jay-flowers]
Map inputs into the step’s `env:` block, append the flag and its quoted value to a Bash array only when nonempty, and expand `"${args[@]}"` to pass the result; this keeps each supplied value in one argument and sends no extra flag when the caller provides no override. [ci-cd-20261028T005833-jay-flowers]
An empty array can be expanded this way under `set -u` on Bash 4.4 or later. [ci-cd-20261028T005833-jay-flowers]
Leave semantic validation to the CLI when it already enforces the rule, such as vibe-check’s tighten-only delta overrides. [ci-cd-20261028T005833-jay-flowers]

Do not interpolate caller values into `run:` scripts with `${{ }}`; environment routing and shell quoting prevent accidental interpretation as shell code. [ci-cd-20261028T005833-jay-flowers, ci-cd-20261028T121441-jay-flowers]
When assessing severity, distinguish that containment from a change in authority: a value set directly in the caller’s `with:` block comes from the same workflow revision as the caller itself—the PR merge ref for `pull_request`, or the trusted base for `pull_request_target`. [ci-cd-20261028T121441-jay-flowers]

## Verify release downloads and isolate temporary files

When installing a single release asset, require exactly one checksum entry matching its full filename and pipe that entry to `sha256sum --check -` under `set -euo pipefail`, or use the explicit GitHub Actions `shell: bash` setting for pipeline failure handling. [ci-cd-20261028T004026-jay-flowers]
Do not rely on `sha256sum --check --ignore-missing checksums.txt` to prove that the intended asset was verified: the recorded test reported success with only the checksum manifest present. [ci-cd-20261028T004026-jay-flowers]
Negative-test the install step with a renamed asset, no asset, and a tampered archive; all three should exit nonzero. [ci-cd-20261028T004026-jay-flowers]

Use retries on every direct download, for example `curl -fsSLO --retry 3 --retry-delay 2`, so a transient network or CDN error does not needlessly fail the gate. [ci-cd-20261028T141720-jay-flowers]
Separate requests to `releases/latest/download` can resolve to different releases if one is published between requests; the checksum mismatch correctly fails closed, but you can avoid the spurious failure by resolving the tag once and downloading both the archive and manifest from that tag. [ci-cd-20261028T141720-jay-flowers]

Keep installed tools and intermediate output such as `head.json` and `base.json` under `$RUNNER_TEMP` or another directory outside the checkout. [ci-cd-20261028T015627-jay-flowers]
Writing intermediates at the checkout root can overwrite caller-tracked files or cause an `if: always()` report step to read a pre-existing caller file after analysis has failed. [ci-cd-20261028T015627-jay-flowers]
