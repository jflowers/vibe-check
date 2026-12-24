---
tag: testing
author: jay-flowers
category: pattern
created_at: 2026-12-24T18:44:16Z
identity: testing-20261224T184416-jay-flowers
tier: draft
as_of: "vibe-check@42804c964033c1f854a3b78e6011ba0a866a1320"
evidence:
  - "internal/ripwireadapter/version.go"
  - ".github/workflows/ci.yml"
  - "session: entropy-diff-session-isolation phase checkpoints 1-4"
---

When a fail-closed external-tool version pin (e.g. internal/ripwireadapter/version.go pinning ripwire 0.7.0) rejects an ambient newer dev binary on a workstation, run the test suite CI-equivalently instead of fighting the pin: filter the tool-bearing PATH entries out of PATH for the test invocation (e.g. strip the mise install/shim dirs providing ripwire) so the integration test skips cleanly exactly as it does in CI where the tool is absent. Classify the ambient-PATH failure as environmental/pre-existing in phase-checkpoint inventories, and record both the ambient failure and the CI-equivalent green run — the pin is doing its job and must not be loosened.
