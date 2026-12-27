---
tag: ci-cd
author: jay-flowers
category: gotcha
created_at: 2026-12-27T22:02:07Z
identity: ci-cd-20261227T220207-jay-flowers
tier: draft
as_of: "vibe-check@2a2b745db4e579cbda68513031f3e34cc0ec940b"
---

A GitHub Actions gate blocks a merge only through a same-workflow aggregate job, never by marking the gate's own check required. A job skipped by its `if:` counts as passing for a required check, and a job that calls a reusable workflow reports under the compound name `caller / Callee Job Name` when it runs but only the caller's bare name with conclusion `skipped` when the caller's `if:` skips it — so requiring either name either wedges skipped runs forever or is satisfied only by the skip. Working pattern (vibe-check #238): put the gate job in the same workflow as the required aggregate job, add it to the aggregate's `needs:`, run the aggregate with `if: always()`, and compare `needs.<gate>.result` against the exact value the event calls for — `success` on a code pull request, `skipped` on a push or chore PR — never a "not failure" test.
