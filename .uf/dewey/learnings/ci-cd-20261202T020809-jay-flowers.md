---
tag: ci-cd
author: jay-flowers
category: pattern
created_at: 2026-12-02T02:08:09Z
identity: ci-cd-20261202T020809-jay-flowers
tier: draft
as_of: "vibe-check@366c86db9cad8d0520646cf110454775a6f1f9fe"
---

When reviewing a Dependabot pin bump of a jflowers/ship reusable workflow, cross-check the target SHA against other pins already merged in the repo. In vibe-check, ci.yml and .github/workflows/vibe-check-structural-gate.yaml already pinned pr-scope.yml at 3b0ce8bf47183be402df9eaec16644c213eee5f7 # v0.12.0, which corroborates the SHA↔tag mapping the Dependabot comment asserts — the strongest local equivalent of the CI-003 version-comment accuracy check when the source-repo API is unreachable in the review sandbox. Also grep for the old SHA to confirm no stale references or lockstep manifest need updating.
