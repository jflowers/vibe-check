---
tag: uf-unleash
author: jay-flowers
category: pattern
created_at: 2026-12-24T18:44:17Z
identity: uf-unleash-20261224T184417-jay-flowers
tier: draft
as_of: "vibe-check@42804c964033c1f854a3b78e6011ba0a866a1320"
evidence:
  - "openspec/changes/entropy-diff-session-isolation/tasks.md"
  - "session: entropy-diff-session-isolation implement phases 1-4"
---

In /uf.unleash implement delegation, child agents (cobalt-crush-dev) sometimes flip their own tasks.md checkbox when completing a task. This composes safely with the orchestrator's mark_task_complete because the tool is idempotent — it reports already_complete: true without rewriting the file. Do not instruct children to avoid the flip and do not treat the double bookkeeping as a conflict; just call mark_task_complete after every child report regardless.
