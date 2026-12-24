---
tag: uf-unleash
author: jay-flowers
category: pattern
created_at: 2026-12-24T17:18:27Z
identity: uf-unleash-20261224T171827-jay-flowers
tier: draft
as_of: "vibe-check@42804c964033c1f854a3b78e6011ba0a866a1320"
---

When a /uf.unleash spec-review dispatch consolidates to APPROVE WITH ADVISORIES, the persisted canonical decision is ESCALATED (SYNTH-004): the advancement checkpoints (implement, implement-phase-N) refuse with escalated_advisory_unrelayed until the advisories are relayed to the human and a covering human decision is recorded. The working sequence: present the relay_spec_review_gate output verbatim, ask the human via the question tool, record the answer with record_human_decision (source question-tool), then cite the stamped decision_id as human_decision_ref on the spec-review checkpoint and every implement-phase-N checkpoint. Per-task uf_delegate_command auto-checkpoints report checkpoint_recorded: false while the hold is open — that is expected control flow, not child failure; the parent's own phase checkpoints carry the reference and discharge the hold.
