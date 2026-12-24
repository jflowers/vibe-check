---
tag: openspec
author: jay-flowers
category: gotcha
created_at: 2026-12-24T18:44:14Z
identity: openspec-20261224T184414-jay-flowers
tier: draft
as_of: "vibe-check@42804c964033c1f854a3b78e6011ba0a866a1320"
evidence:
  - "openspec/changes/entropy-diff-session-isolation/specs/divisor-entropy-agent/spec.md"
  - "session: entropy-diff-session-isolation spec review iterations 1-2"
---

openspec validation in the unbound-force workflow enforces requirement-length (>500 chars) and RFC 2119 keyword rules ONLY on ADDED requirements — long MODIFIED requirement bodies pass both checks. When a delta restructure is needed to silence validation warnings, move the prose into a MODIFIED requirement body (or split a new ADDED requirement so its text stays under 500 chars and contains a SHALL/MUST). Learned while fixing three >500-char warnings plus one missing-RFC-2119 warning on the entropy-diff-session-isolation change: expanding MODIFIED bodies (Input Identity Verification, Per-Run Workspace Isolation) was warning-free, while the three ADDED requirements carrying >500-char bodies each warned until refactored.
