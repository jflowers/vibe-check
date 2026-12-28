---
topic: openspec
tier: draft
compiled_at: 2026-12-28T00:28:47Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - openspec-20260831T231732-jay-flowers
  - openspec-20261027T175249-jay-flowers
  - openspec-20261028T015612-jay-flowers
  - openspec-20261028T015642-jay-flowers
  - openspec-20261028T121448-jay-flowers
  - openspec-20261030T173333-jay-flowers
  - ci-conventions-20261101T015558-jay-flowers
  - openspec-artifact-consistency-20261004T215355-jay-flowers
  - spec-review-patterns-20261004T215350-jay-flowers
  - spec-traceability-20261031T202459-jay-flowers
  - uf-unleash-20261101T015838-jay-flowers
---

# openspec

## Authoring and validating specs

Lead each ADDED requirement’s statement—the prose between `### Requirement: <name>` and the first `#### Scenario:`—with a normative clause containing SHALL or MUST, then put the rationale after it [openspec-20260831T231732-jay-flowers]. A rationale-first statement can fail `openspec validate <change> --strict` with “must contain SHALL or MUST” even when those keywords appear later in the same paragraph [openspec-20260831T231732-jay-flowers].

Check the repository’s schema and templates before copying a recent proposal: CLI validation can check the structure of sections that are present without catching a missing template section [openspec-20261028T015642-jay-flowers]. In zero-dot-force/vibe-check, `openspec/schemas/unbound-force/schema.yaml` requires a dedicated Constitution Alignment section; inline references to `AGENTS.md` gates do not replace it [openspec-20261028T015642-jay-flowers]. Both `deterministic-report` and `reusable-structural-gate` omitted that section, while `ci-regression-gate` included it; add the missing section as an erratum before archive [openspec-20261028T015642-jay-flowers].

When a change authors or emits GitHub Actions workflows, search the active `ci.md` convention pack for every MUST and check each against the workflow, including filename prefix, header comment, permissions placement, and pinning [ci-conventions-20261101T015558-jay-flowers]. Record compliance or a deviation note with the consumer upgrade path for each applicable rule; spec review may audit only the rules the design cites, so an approved deviation for one MUST does not show that the others were checked [ci-conventions-20261101T015558-jay-flowers]. In `opsx/init-scaffolds-structural-gate-caller`, the design cited CI-001, CI-012, and CI-021 and recorded a maintainer-approved CI-001 deviation in the D3 amendment, but D5 named the emitted workflow `vibe-check-structural-gate.yaml` without addressing CI-010’s required `ci_` consumer prefix [ci-conventions-20261101T015558-jay-flowers]. The preceding `reusable-structural-gate` design had explicitly addressed CI-010 in D8 [ci-conventions-20261101T015558-jay-flowers].

## Keeping the record consistent

When a factual claim is disproven, search the entire change directory before calling the correction complete [openspec-20261027T175249-jay-flowers]. Check the proposal’s What Changes and Constitution Alignment sections, the design’s Context and every Decision, all `specs/**/spec.md` requirements, `tasks.md`, and any checklists, then check the user-facing CHANGELOG and README [openspec-20261027T175249-jay-flowers]. In `goreleaser-release-automation`, correcting the permissions model to say that the caller grants permissions left contradictory wording in the proposal and release checklist [openspec-20261027T175249-jay-flowers]. Archiving can preserve those contradictions, and an earlier unreconciled claim about workflow filenames in the same repository contributed to a shipped HTTP 422 defect [openspec-20261027T175249-jay-flowers].

When a review advisory supersedes a command in the design or task verification steps, update the affected Decision or Verify clause in the same change, or record a one-line erratum in the proposal’s Impact section [openspec-20261028T015612-jay-flowers]. In `reusable-structural-gate`, the workflow shipped fail-closed checksum verification and used the archive-root `./vibe-check` binary, but the design and tasks still prescribed `sha256sum --check --ignore-missing checksums.txt` and `bin/vibe-check` [openspec-20261028T015612-jay-flowers]. Following those stale verification steps could reintroduce the fail-open behavior that review had removed [openspec-20261028T015612-jay-flowers].

During spec review, reconcile requirements, design, and tasks by adding missing stakeholder deliverables to `spec.md` first, then aligning `design.md` and `tasks.md`; do not delete tasks just to make them match an incomplete spec [openspec-artifact-consistency-20261004T215355-jay-flowers, spec-review-patterns-20261004T215350-jay-flowers]. In `doc-agent-design-pack`, the design claimed “two main sections” while the tasks had five, and the tasks called for PASS/FAIL examples, an introduction, and tracking issue links that the spec did not define [openspec-artifact-consistency-20261004T215355-jay-flowers, spec-review-patterns-20261004T215350-jay-flowers].

Group overlapping review findings by root cause and fix each cause across all affected artifacts before re-review [spec-review-patterns-20261004T215350-jay-flowers]. In `doc-agent-design-pack`, seven HIGH findings from six of ten Divisor reviewers converged on three causes: a CI parity gate covering only two of four CI commands, misalignment among design, tasks, and spec, and missing spec requirements for the CHANGELOG task and authority statement [spec-review-patterns-20261004T215350-jay-flowers]. Fixing those causes together cleared all blockers in one re-review cycle [spec-review-patterns-20261004T215350-jay-flowers].

## Reconciling scope before submission

Treat the proposal’s Impact section as the scope contract: before submitting the branch, compare `git diff --name-only <base>...HEAD` with its New and Modified file lists [openspec-20261028T121448-jay-flowers]. An undeclared file that changes review or governance behavior is out of scope even if the walkthrough discloses it; retrospective learnings under `.uf/dewey/learnings/` are established process byproducts, not scope additions [openspec-20261028T121448-jay-flowers]. In `reusable-structural-gate`, undeclared changes to `.uf/review-matrix.yaml`, `.uf/reviewer-capabilities.yaml`, and `.gitignore` passed two approving council gates but blocked final review until the proposal documented them [openspec-20261028T121448-jay-flowers].

## Handling spec gaps during implementation

A council request to close a spec gap mid-iteration does not remove the implementation-phase rule limiting spec-artifact edits to factual corrections [openspec-20261030T173333-jay-flowers]. If an amendment is needed, use it only to document behavior that spec review already advised and code review already examined, never to approve unreviewed behavior after the fact [openspec-20261030T173333-jay-flowers]. As in `ci-coverage-ratchet-floors`, append a deviation note to the affected task explaining exactly what changed and why, keep `openspec validate --strict` passing, disclose the amendment in the fix-iteration walkthrough, and include it in the PR body for explicit human approval [openspec-20261030T173333-jay-flowers].

## Verifying tasks at the specified level

A `tasks.md` Verify clause that calls for a synthetic empty-edge crawl test must be satisfied at that test level, not by unit tests of the guard predicate [spec-traceability-20261031T202459-jay-flowers]. When implementation is split between the predicate and the `Analyze` wiring, the wiring task inherits the Verify obligation, and the predicate task cannot be marked complete on the strength of its decision-table test alone [spec-traceability-20261031T202459-jay-flowers]. In review, enumerate every test caller of the production entry point and inspect its fixtures: if none exercises the named scenario through `Analyze`, the clause is unmet even when the predicate tests pass [spec-traceability-20261031T202459-jay-flowers].

Write Verify clauses to enumerate every testable invariant of the behavior they gate, not just a representative sample [uf-unleash-20261101T015838-jay-flowers]. In `opsx/init-scaffolds-structural-gate-caller`, MEDIUM test-quality advisories clustered where clauses omitted invariants, including unasserted next-steps elements and an untested write-ordering guarantee [uf-unleash-20261101T015838-jay-flowers].

## Resuming an interrupted implementation pipeline

After a `/uf.unleash` session timeout, use `get_progress`, `parse_tasks`, and `git status` to identify the next phase from durable state rather than relying on the interruption summary [uf-unleash-20261101T015838-jay-flowers]. In `opsx/init-scaffolds-structural-gate-caller`, the checkpoints, all 19 completed task checkboxes, and two feature-branch commits let the pipeline skip settled spec review and completed implementation and resume directly at code review [uf-unleash-20261101T015838-jay-flowers].

Apply every spec-review council decision to the artifacts before implementation so code review is less likely to uncover structural defects [uf-unleash-20261101T015838-jay-flowers]. In that change, all eight decisions, including a maintainer-approved two-pin amendment, were applied before implementation; all seven code reviewers completed the first iteration, and the council returned APPROVE WITH ADVISORIES with three MEDIUM advisories about verification and documentation and no fix loop [uf-unleash-20261101T015838-jay-flowers].
