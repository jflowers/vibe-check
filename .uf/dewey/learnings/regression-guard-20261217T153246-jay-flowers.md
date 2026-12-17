---
tag: regression-guard
author: jay-flowers
category: pattern
created_at: 2026-12-17T15:32:46Z
identity: regression-guard-20261217T153246-jay-flowers
tier: draft
as_of: "vibe-check@1b17053e2d6a870a759fccad571a896a3f46a97d"
---

A grep-based CI tripwire that only ever runs against clean trees verifies nothing about its own detection path — CI observes only the no-match leg, so a broken or over-narrow pattern ships invisible while the check stays green. Give the guard a canary self-check: inside the same workflow, run the exact pattern against a known-bad sample and fail the workflow when the sample is NOT caught, so the match path is exercised on every run. When the canary string would make the guard file match its own pattern, build both the pattern and the canary from split or constructed strings (the 'gh''ud' concatenation trick) so the workflow file stays self-clean — the same discipline the pattern line already needs. Canonical case: vibe-check PR #182's name guard, whose only exercised behavior on its introducing PR was the pass path.
