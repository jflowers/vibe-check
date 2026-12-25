---
tag: ci-cd
author: jay-flowers
category: gotcha
created_at: 2026-12-25T21:17:26Z
identity: ci-cd-20261225T211726-jay-flowers
tier: draft
as_of: "vibe-check@a5d4a2124beb803510f11af4598bc8f6f15deea0"
---

When a reusable gate's verdict semantics differ by language, the consumer-facing docs must state so per language. vibe-check's diff --gate forces a partial-build verdict to COMMENT ("never APPROVE", metrics/verdict.go), and ripwire-backed Python/TypeScript analyses are marked partial whenever any warning fires — so for those languages the gate blocks tool failures but not entropy regressions. Documenting provisioning (which toolchain gets installed) without documenting enforcement (which verdicts can fail the job) hands repo admins a required check that proves nothing about the risk it was added for, and the dogfood — green by design because its verdict is COMMENT — cannot reveal the gap. State the downgrade rule, the warning surface that triggers it, and the condition under which it lifts in the durable docs (README), not only the PR body.
