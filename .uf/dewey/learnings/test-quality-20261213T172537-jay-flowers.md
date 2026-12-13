---
tag: test-quality
author: jay-flowers
category: gotcha
created_at: 2026-12-13T17:25:37Z
identity: test-quality-20261213T172537-jay-flowers
tier: draft
as_of: "vibe-check@a4436ac1924e6270d0c4062cdc74ba5b635e740e"
---

A test named after a consumer-failure scenario that hand-constructs the post-fix expected outputs and feeds them to a downstream pure function (e.g., metrics.ComputeDelta) only re-verifies that function's arithmetic — already covered by its own package's tests — and stays green through regressions in the very code the scenario is about. Scenario-level regression protection requires producing the intermediate values through the code under test: for the vibe-check LCOM gate, analyze two real fixture states (base plus a regenerated generated file with added accessors), diff the resulting ModuleGraphs end-to-end, and assert both the deltas and the DecideVerdict outcome (with human-module deltas at or above the gate threshold, so the "real signal still fires" claim is actually observed).
