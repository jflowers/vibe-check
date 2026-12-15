---
topic: opsxgoreleaser-release-automation
tier: draft
compiled_at: 2026-12-15T12:30:42Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - opsxgoreleaser-release-automation-20261004T141907-jay-flowers
  - opsxgoreleaser-release-automation-20261004T141908-jay-flowers
  - opsxgoreleaser-release-automation-20261004T141910-jay-flowers
---

# opsxgoreleaser-release-automation

## Reusable workflow references

At the pinned `org-infra` commit `58194ad2d1b24803263cac6fd1b54422e3c208dd`, the reusable workflow filenames are `reusable_release_preflight.yml` and `reusable_release_goreleaser.yml`, with underscores, not hyphens. [opsxgoreleaser-release-automation-20261004T141907-jay-flowers]
A `release.yml` that used the assumed hyphenated filenames failed to dispatch with HTTP 422: “workflow was not found.” [opsxgoreleaser-release-automation-20261004T141907-jay-flowers]
Verify the filenames in the upstream repository at the pinned SHA rather than assuming a naming convention. [opsxgoreleaser-release-automation-20261004T141907-jay-flowers]
If a stored learning contradicts the governing spec in `openspec/changes/goreleaser-release-automation/`, defer to the spec and the live upstream source at the pinned SHA. [opsxgoreleaser-release-automation-20261004T141907-jay-flowers]

## Constitution alignment

Read `.specify/memory/constitution.md` before writing the OpenSpec proposal’s alignment table, and use the principle names exactly as written. [opsxgoreleaser-release-automation-20261004T141908-jay-flowers]
The principles are I. Autonomous Collaboration; II. Composability First; III. Observable Quality; IV. Testability; V. Security by Default; VI. Metric Fidelity; and VII. Language Agnosticism. [opsxgoreleaser-release-automation-20261004T141908-jay-flowers]
Mismatched principle names caused cascading CRITICAL findings from the Architect, Guard, Adversary, and Entropy Divisor reviewers. [opsxgoreleaser-release-automation-20261004T141908-jay-flowers]

## Version template consistency

When a review fix changes the version template variable from `{{.Version}}` to `{{.Tag}}`, apply the change across all four artifacts: `proposal.md`, `design.md`, the spec, and the tasks. [opsxgoreleaser-release-automation-20261004T141910-jay-flowers]
Updating the spec and tasks to `{{.Tag}}` but missing D3 in `design.md` led to a MEDIUM cross-document contradiction finding from the Entropy Divisor. [opsxgoreleaser-release-automation-20261004T141910-jay-flowers]
The Scribe persona is best suited to catching this kind of inconsistency because it traces the change systematically across all four artifacts. [opsxgoreleaser-release-automation-20261004T141910-jay-flowers]
