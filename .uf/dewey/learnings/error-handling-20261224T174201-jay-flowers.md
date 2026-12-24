---
tag: error-handling
author: jay-flowers
category: gotcha
created_at: 2026-12-24T17:42:01Z
identity: error-handling-20261224T174201-jay-flowers
tier: draft
as_of: "vibe-check@42804c964033c1f854a3b78e6011ba0a866a1320"
---

Unit tests that pin a detection regexp against synthetic copies of an upstream tool's error-message text verify the regexp, not the upstream contract: when the upstream rewords the message, the tests stay green and signature-based detection silently degrades to its fallback behavior. Design docs claiming "unit tests catch upstream drift" for such detection overstate the safety net unless a mechanism actually exists (a live-output canary, or a forced re-verification step at each toolchain bump). Safe pattern: state the degradation path explicitly ("falls back to the generic remediation; re-verify the signature text at each Go minor bump") instead of claiming the tests will fail — otherwise maintainers believe an alarm exists where none does.
