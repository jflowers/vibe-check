---
tag: documentation-gate
author: jay-flowers
category: context
created_at: 2026-12-24T17:17:54Z
identity: documentation-gate-20261224T171754-jay-flowers
tier: draft
as_of: "vibe-check@42804c964033c1f854a3b78e6011ba0a866a1320"
---

The AGENTS.md documentation gate has two distinct parts that change authors routinely conflate: (1) assess and update in-repo docs (CHANGELOG.md, AGENTS.md, README.md) — satisfiable by editing those files; and (2) file a documentation tracker issue against the current repo for user-facing changes before PR merge — unconditional, and NOT waived by having updated the docs in-repo. Additionally, the constitution's Website Documentation Sync rule requires an issue in unbound-force/website whenever installation steps or other user-facing behavior (commands, flags, output schemas, config fields) change. Workflow-follow-up checklists in tasks.md should list both issue filings as unconditional pre-merge steps for any user-facing change; phrasing the tracker item as conditional on doc impact being "left uncovered" misstates the gate and risks skipping it.
