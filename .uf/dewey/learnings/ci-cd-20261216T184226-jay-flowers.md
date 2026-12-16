---
tag: ci-cd
author: jay-flowers
category: pattern
created_at: 2026-12-16T18:42:26Z
identity: ci-cd-20261216T184226-jay-flowers
tier: draft
as_of: "vibe-check@08019e415e897a900dc90449f132e4e11735053d"
---

Retiring an in-repo Dependabot automerge workflow in favor of a central merge gate (bump-bot in unbound-force/dependency-ops) changes three operational properties at once, and a review should audit all three: (1) Merge observability — GITHUB_TOKEN automerges suppress push events, so merged bumps never triggered ci.yml on main; main could accumulate unverified dependency merges between CI-passing commits, weakening release.yml's preflight assumption that CI checks passed on HEAD. An App-token gate merge starts push CI on main, closing that gap. (2) Pin-adoption latency — own-org reusable-workflow pin bumps (e.g. jflowers/ship pins in ci.yml/release.yml) go from merging immediately after required checks to gate reviewer approval plus cooldowns (GitHub Actions 14d), so reusable-workflow callers trail upstream releases by up to two weeks; the failure mode stays fail-closed at dispatch (prior learning ci-cd-20261202T020813-jay-flowers), so the cost is latency, not safety. (3) Activation sequencing — retire-and-replace spans repositories, so the cutover plan (same-day merge of the gate-registration PR) and the graceful fallback (manually merging Dependabot PRs while the gate is late or down) must live in a durable artifact — the dependabot.yml comment or the gate repo's runbook — not only in PR bodies.
