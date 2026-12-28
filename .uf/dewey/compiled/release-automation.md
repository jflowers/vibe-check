---
topic: release-automation
tier: draft
compiled_at: 2026-12-28T00:29:17Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - release-automation-20261027T194043-jay-flowers
  - release-automation-20261027T194046-jay-flowers
  - release-automation-20261027T194207-jay-flowers
  - release-automation-20261027T194211-jay-flowers
  - release-automation-20261028T015603-jay-flowers
  - goreleaser-20261027T185601-jay-flowers
  - release-pipeline-20261126T210154-jay-flowers
---

# release-automation

## Configure release preflight checks explicitly

At pinned SHA `58194ad2d1b24803263cac6fd1b54422e3c208dd`, `complytime/org-infra`’s `reusable_release_preflight.yml` accepts both `tag` and `ci_checks`, as well as optional `allow_prerelease` and `skip_*` flags [release-automation-20261027T194043-jay-flowers].

Auto-discovery recognizes only `ci_checks.yml`, `ci_local.yml`, and `ci_security.yml`, so it finds no required checks in a repository whose CI lives in `ci.yml` [release-automation-20261027T194207-jay-flowers]. The empty list becomes `[""]`, causing “Verify CI checks passed on HEAD” to abort with `Check '' not found` before creating a tag [release-automation-20261027T194043-jay-flowers, release-automation-20261027T194207-jay-flowers].

Pass `ci_checks` as a single-quoted JSON array of bare job check-run names that exactly match the check runs on the commit being released; omit workflow-name prefixes such as `CI / test` and matrix suffixes such as ` (combo)` [release-automation-20261027T194043-jay-flowers]. Include only jobs from workflows that run on pushes to `main`, so the checks exist on HEAD at dispatch time; pull-request-only gates such as `structural-gate` cannot satisfy this preflight [release-automation-20261027T194043-jay-flowers]. For vibe-check, use `ci_checks: '["lint", "test"]'`: those are the check-run names observed on main HEAD `34bca97`, and build and vet are steps inside `test`, not separate jobs [release-automation-20261027T194043-jay-flowers, release-automation-20261027T194207-jay-flowers].

To validate an input change before merging, dispatch the release workflow from a feature branch with a scratch semver tag such as `v0.1.99`, using a branch HEAD that cannot pass the required checks so verification stops before tag creation [release-automation-20261027T194043-jay-flowers, release-automation-20261027T194207-jay-flowers]. In vibe-check probe run `40568510866`, preflight echoed `REQUIRED_CHECKS` as `["lint","test"]` and failed verification before creating a tag, confirming that the input was accepted and parsed [release-automation-20261027T194043-jay-flowers, release-automation-20261027T194207-jay-flowers].

## Keep the release allowlist in sync with CI

Renaming or removing a listed job causes preflight to fail before tag creation, but adding a job is silent: the new job does not gate releases until it is added to `ci_checks` [release-automation-20261027T194046-jay-flowers, release-automation-20261027T194211-jay-flowers]. Document the coupling in both places—a comment beside `ci_checks` in `release.yml` and a comment near the job IDs in the CI workflow—and explicitly say to update the list when jobs are added or renamed [release-automation-20261027T194046-jay-flowers, release-automation-20261027T194211-jay-flowers]. Prefer an automated drift check that compares the allowlist with the push-triggered CI job keys so additions surface in CI rather than silently bypassing the release gate [release-automation-20261027T194046-jay-flowers]. When updating the requirements artifacts for an input change, record it in `tasks.md` as well as in the spec, design, checklist, and `CHANGELOG` [release-automation-20261027T194211-jay-flowers].

## Use the binary path from the release archive

GoReleaser puts the binary named by `builds.binary` at the archive root, not under `bin/`, unless `wrap_in_directory` adds a wrapper directory [release-automation-20261028T015603-jay-flowers]. When switching install, usage, or smoke-test steps from a source build to a release artifact, derive the executable path from `.goreleaser.yaml` rather than copying the source-build path [release-automation-20261028T015603-jay-flowers]. For vibe-check, the extracted archive provides `./vibe-check`, whereas the source-build CI gate produces `bin/vibe-check`; using either path for the other layout fails with a file-not-found error [release-automation-20261028T015603-jay-flowers]. A spec review caught this mismatch before merge: `tasks.md` item 1.2 called for `bin/vibe-check --version`, but the shipped `reusable_structural_gate.yml` correctly invoked `./vibe-check` [release-automation-20261028T015603-jay-flowers].

## Verify changelog groups with a snapshot release

In GoReleaser v2, `changelog.use: github-native` silently ignores the entire `changelog.groups` block because GitHub generates the release notes [goreleaser-20261027T185601-jay-flowers]. In default git mode, commits that match no group regexp are silently omitted unless the configuration includes a catch-all group with no regexp, conventionally `- title: Others` with the highest `order` [goreleaser-20261027T185601-jay-flowers].

Compare the group titles promised by the spec and checklist with the actual YAML, and check that the last group has no regexp [goreleaser-20261027T185601-jay-flowers]. In vibe-check, the spec, tasks, checklist, and changelog promised four groups, but `.goreleaser.yaml` defined only three; native GitHub notes masked the gap, and removing `use: github-native` as specified would have dropped most release-automation commits (`chore` and `ci`) from the v0.2.0 notes without a catch-all [goreleaser-20261027T185601-jay-flowers]. Validate group coverage with `goreleaser release --snapshot` or a real release dispatch; `goreleaser build --snapshot` does not run the changelog pipeline [goreleaser-20261027T185601-jay-flowers].

## Review new inputs when bumping reusable workflow pins

Before approving a SHA bump that introduces inputs such as `go_install` or `go_install_check`, verify that the claimed tag resolves to the pinned commit SHA; for an annotated tag, dereference it to the commit rather than using the tag object SHA [release-pipeline-20261126T210154-jay-flowers]. At that exact SHA, check each new input’s name, type, and default, and confirm that the check string uses the expansion context shown in the callee’s example, such as `$BIN` exported by the callee’s `bash -c` step [release-pipeline-20261126T210154-jay-flowers].

For `go install module@tag` verification, confirm that the runner’s toolchain or `GOTOOLCHAIN=auto` can satisfy the module’s `go` directive in `go.mod`; otherwise the first release run fails because of an environment mismatch, not a packaging defect [release-pipeline-20261126T210154-jay-flowers]. If the verification job is non-blocking and runs after release, classify that first-run toolchain risk as low and advisory, not high [release-pipeline-20261126T210154-jay-flowers].
