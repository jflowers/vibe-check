---
topic: github-actions
tier: draft
compiled_at: 2026-12-28T00:26:11Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - github-actions-20261027T162125-jay-flowers
  - github-actions-20261027T175246-jay-flowers
  - github-actions-20261101T002538-jay-flowers
  - github-actions-20261101T015602-jay-flowers
  - ci-20261217T153243-jay-flowers
---

# github-actions

## Verify reusable workflows at the pinned revision

For `complytime/org-infra` at SHA `58194ad2d1b24803263cac6fd1b54422e3c208dd`, the release workflows are `reusable_release_preflight.yml` and `reusable_release_goreleaser.yml`, with underscores rather than hyphens. [github-actions-20261027T162125-jay-flowers] The earlier, unverified draft claimed hyphenated filenames; a `release.yml` written from that guidance failed at dispatch with HTTP 422, “workflow was not found.” [github-actions-20261027T162125-jay-flowers]

When writing or reviewing a job-level `uses:` reference, resolve the filename in the target repository at the pinned SHA and check every `with:` input against the callee’s `workflow_call` declarations. [github-actions-20261027T162125-jay-flowers] At that pin, preflight accepts only `tag`, not `go-version-file`; Go setup from `go.mod` happens inside `reusable_release_goreleaser.yml`. [github-actions-20261027T162125-jay-flowers] Prefer authored specs and design artifacts and the CI-010 `reusable_` naming convention over unverified draft notes, and record filename claims only after confirming them at the pinned ref. [github-actions-20261027T162125-jay-flowers]

## Grant permissions per reusable-workflow job

A called workflow inherits the caller job’s `GITHUB_TOKEN` permissions and can narrow them but cannot elevate them; granting extra scopes at the caller can therefore silently widen the callee’s effective access. [github-actions-20261027T175246-jay-flowers] A workflow-level `permissions: {}` with no job-level grants can cause reusable-workflow jobs to report `startup_failure` before any step runs, leaving no job logs. [github-actions-20261027T175246-jay-flowers]

Keep `permissions: {}` at the workflow level as the default deny, then grant each reusable-workflow job exactly the scopes its callee declares at the pinned SHA. [github-actions-20261027T175246-jay-flowers] Add an inline comment tying each grant to that SHA so pin updates prompt a permissions review. [github-actions-20261027T175246-jay-flowers] In `zero-dot-force/vibe-check`, run 40547660936 failed at startup with empty top-level permissions; in run 40548509351, jobs started after preflight received `contents:write` and `checks:read` and the GoReleaser job received `contents:write` and `id-token:write` for cosign/syft. [github-actions-20261027T175246-jay-flowers]

Commit-time lint and PR CI do not establish that reusable-workflow filenames, inputs, and permissions match the pinned callee; those defects surface at dispatch or run time. [github-actions-20261027T162125-jay-flowers, github-actions-20261027T175246-jay-flowers] For this release flow, dispatch with a deliberately invalid tag to verify workflow resolution and job startup: preflight rejects the tag without creating anything. [github-actions-20261027T175246-jay-flowers]

## Avoid silent failures in required PR checks

A static `pull_request` template with `branches: [main]` silently skips PRs targeting a differently named default branch: there is no error, notice, or run history. [github-actions-20261101T002538-jay-flowers] If branch protection requires the check, those PRs can wait indefinitely for a result that never reports. [github-actions-20261101T002538-jay-flowers] This is a different silent failure from a non-PR trigger that leaves the base context empty and lets a gate pass without checking anything. [github-actions-20261101T002538-jay-flowers]

For templates intended for arbitrary repositories, omit the branch filter when possible: a `pull_request`-only trigger still provides `github.event.pull_request.base.sha`. [github-actions-20261101T002538-jay-flowers] If the template must keep `branches: [main]`, make the assumption explicit in the spec by asserting the emitted trigger and filter rather than saying the template “targets the default branch.” [github-actions-20261101T002538-jay-flowers] Keep the emitted bytes deterministic and warn at init time when local metadata shows that the default branch is not `main`. [github-actions-20261101T002538-jay-flowers, github-actions-20261101T015602-jay-flowers]

## Check local metadata before requiring network access

Use `git symbolic-ref refs/remotes/origin/HEAD` as a best-effort offline probe for the default branch, without network access or `gh`. [github-actions-20261101T015602-jay-flowers] An ordinary clone sets this ref, but it may be absent when remotes were configured manually or the target is not a Git repository; document the fallback instead of treating a missing ref as confirmation that the branch is `main`. [github-actions-20261101T015602-jay-flowers] Before rejecting init-time detection as incompatible with offline use, consider local Git metadata, filesystem state, and environment variables separately from network-backed lookups. [github-actions-20261101T015602-jay-flowers] The `vibe-check` design D9 for `opsx/init-scaffolds-structural-gate-caller` (2026-10-31) illustrates the mistake: its rationale treated detection as network-bound even though a learning committed on the same branch recommended the offline Git probe. [github-actions-20261101T015602-jay-flowers]

## Guard against reintroducing scrubbed names

When scrubbing a name from a repository, add a guard workflow that uses `git-grep` to search tracked files case-insensitively for spellings with a hyphen, underscore, space, or no separator. [ci-20261217T153243-jay-flowers] Pass the PR title and body through environment variables and feed their values to grep as input, never as the regex, to avoid untrusted-pattern injection. [ci-20261217T153243-jay-flowers] Split the pattern literal in the guard file itself, for example `'gh[-_ ]?h''ud'`, so the guard does not match its own source. [ci-20261217T153243-jay-flowers]

In the workflow header, state whether the guard is standalone and advisory or aggregated into the required check, following the repository’s convention for documenting advisory structural gates. [ci-20261217T153243-jay-flowers] Use the same concurrency group as sibling workflows. [ci-20261217T153243-jay-flowers]
