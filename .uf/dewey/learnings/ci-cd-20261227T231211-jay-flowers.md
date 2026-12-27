---
tag: ci-cd
author: jay-flowers
category: pattern
created_at: 2026-12-27T23:12:11Z
identity: ci-cd-20261227T231211-jay-flowers
tier: draft
as_of: "vibe-check@30625362705ee8dc4630d39eef1bc01453d3a921"
---

When a reusable workflow_call input forwards a CLI flag that only exists in newer releases of the invoked tool, document the minimum tool version in the input's description and lean on the tool's unknown-flag path for fail-closed skew handling. In vibe-check's reusable structural gate, the new max-new-package-lcom input carries "Requires a vibe-check release that has the flag", and an older pinned binary rejects the unknown flag as a non-exitCodeError, which main.go maps to exit 2 (tool failure) — so version skew fails the gate job loudly with a diagnostic instead of silently dropping the threshold. Unset inputs must be forwarded only when non-empty (bash -n guard on the env var) so the no-override invocation stays byte-identical to the self-gate's and the CLI's protected defaults remain authoritative.
