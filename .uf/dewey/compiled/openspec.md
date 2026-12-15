---
topic: openspec
tier: draft
compiled_at: 2026-12-15T12:30:21Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - openspec-20260831T231732-jay-flowers
  - openspec-20261027T175249-jay-flowers
  - openspec-20261028T015612-jay-flowers
  - openspec-20261028T015642-jay-flowers
  - openspec-20261028T121448-jay-flowers
  - openspec-20261030T173333-jay-flowers
---

# openspec

## Authoring and validating specs

Lead each ADDED requirement’s statement—the prose between `### Requirement: <name>` and the first `#### Scenario:`—with a normative clause containing SHALL or MUST, then put the rationale after it [openspec-20260831T231732-jay-flowers]. A rationale-first statement can fail `openspec validate <change> --strict` with “must contain SHALL or MUST” even when those keywords appear later in the same paragraph [openspec-20260831T231732-jay-flowers].

Check the repository’s schema and templates before copying a recent proposal: CLI validation can check the structure of sections that are present without catching a missing template section [openspec-20261028T015642-jay-flowers]. In zero-dot-force/vibe-check, `openspec/schemas/unbound-force/schema.yaml` requires a dedicated Constitution Alignment section; inline references to `AGENTS.md` gates do not replace it [openspec-20261028T015642-jay-flowers]. Both `deterministic-report` and `reusable-structural-gate` omitted that section, while `ci-regression-gate` included it; add the missing section as an erratum before archive [openspec-20261028T015642-jay-flowers].

## Keeping the record consistent

When a factual claim is disproven, search the entire change directory before calling the correction complete [openspec-20261027T175249-jay-flowers]. Check the proposal’s What Changes and Constitution Alignment sections, the design’s Context and every Decision, all `specs/**/spec.md` requirements, `tasks.md`, and any checklists, then check the user-facing CHANGELOG and README [openspec-20261027T175249-jay-flowers]. In `goreleaser-release-automation`, correcting the permissions model to say that the caller grants permissions left contradictory wording in the proposal and release checklist [openspec-20261027T175249-jay-flowers]. Archiving can preserve those contradictions, and an earlier unreconciled claim about workflow filenames in the same repository contributed to a shipped HTTP 422 defect [openspec-20261027T175249-jay-flowers].

When a review advisory supersedes a command in the design or task verification steps, update the affected Decision or Verify clause in the same change, or record a one-line erratum in the proposal’s Impact section [openspec-20261028T015612-jay-flowers]. In `reusable-structural-gate`, the workflow shipped fail-closed checksum verification and used the archive-root `./vibe-check` binary, but the design and tasks still prescribed `sha256sum --check --ignore-missing checksums.txt` and `bin/vibe-check` [openspec-20261028T015612-jay-flowers]. Following those stale verification steps could reintroduce the fail-open behavior that review had removed [openspec-20261028T015612-jay-flowers].

## Reconciling scope before submission

Treat the proposal’s Impact section as the scope contract: before submitting the branch, compare `git diff --name-only <base>...HEAD` with its New and Modified file lists [openspec-20261028T121448-jay-flowers]. An undeclared file that changes review or governance behavior is out of scope even if the walkthrough discloses it; retrospective learnings under `.uf/dewey/learnings/` are established process byproducts, not scope additions [openspec-20261028T121448-jay-flowers]. In `reusable-structural-gate`, undeclared changes to `.uf/review-matrix.yaml`, `.uf/reviewer-capabilities.yaml`, and `.gitignore` passed two approving council gates but blocked final review until the proposal documented them [openspec-20261028T121448-jay-flowers].

## Handling spec gaps during implementation

A council request to close a spec gap mid-iteration does not remove the implementation-phase rule limiting spec-artifact edits to factual corrections [openspec-20261030T173333-jay-flowers]. If an amendment is needed, use it only to document behavior that spec review already advised and code review already examined, never to approve unreviewed behavior after the fact [openspec-20261030T173333-jay-flowers]. As in `ci-coverage-ratchet-floors`, append a deviation note to the affected task explaining exactly what changed and why, keep `openspec validate --strict` passing, disclose the amendment in the fix-iteration walkthrough, and include it in the PR body for explicit human approval [openspec-20261030T173333-jay-flowers].
