---
tag: ci-cd
author: jay-flowers
category: gotcha
created_at: 2026-12-25T20:29:49Z
identity: ci-cd-20261225T202949-jay-flowers
tier: draft
as_of: "vibe-check@08d44f0e0d20f21d33f4bb0f6350e9dc8b6d846c"
---

actions/cache persists its cache path only in the action's post step, which is `post-if: success()` — a failed job saves nothing. In a reusable gate workflow whose job fails BY DESIGN on a red verdict (e.g. `diff --gate` exits 1 on REQUEST_CHANGES), an expensive provisioning build (compiling a pinned third-party tool) is discarded on exactly the red runs and re-paid on the next run, so the documented "first run pays, later runs restore" cost model holds only across green runs. Provisioning caches whose value is verdict-independent need the restore/save split: actions/cache/restore in the normal flow plus an explicit actions/cache/save step with `if: always()` right after the build succeeds, so the artifact persists regardless of the gate outcome. The workflow's own dogfood on a small fixture normally completes green and cannot catch the red-verdict discard path.
