---
tag: ci-cd
author: jay-flowers
category: gotcha
created_at: 2026-12-27T22:02:08Z
identity: ci-cd-20261227T220208-jay-flowers
tier: draft
as_of: "vibe-check@2a2b745db4e579cbda68513031f3e34cc0ec940b"
---

When moving a reusable-workflow gate job into an aggregate workflow that also triggers on push, the job must keep an `if: github.event_name == 'pull_request'` guard. On push events `github.event.pull_request.base.sha` is empty, so the callee's base checkout checks out nothing and `diff --gate` passes vacuously: the gate spends runner time verifying nothing, and an exact-result aggregate (which wants `skipped` on push) turns red on every push. Condensed wiring instructions for the move must carry the guard, not just the aggregate comparison rule.
