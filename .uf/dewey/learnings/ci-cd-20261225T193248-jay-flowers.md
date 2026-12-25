---
tag: ci-cd
author: jay-flowers
category: gotcha
created_at: 2026-12-25T19:32:48Z
identity: ci-cd-20261225T193248-jay-flowers
tier: draft
as_of: "vibe-check@7d605f398d1f06e327fa2dd7d43a133deaa81443"
---

A CI step that provisions an external tool whose consumer fail-closed pins the tool's self-reported identity must assert that identity at install time: ripwire's v0.7.0 release asset self-reports '0.7.0-dev, built_from=unknown', vibe-check's pin expects '0.7.0 @ 5a3df04', analyze refused the provisioned binary, and a structural-gate Python dogfood failed on its own introducing PR — while the install step's --version smoke test passed, because it proved only that the binary runs. Parse the smoke test's output against the consumer's expected identity (or expose the accepted pin from the consumer binary and check it) so the failure attributes to the provisioning step with an actionable message.
