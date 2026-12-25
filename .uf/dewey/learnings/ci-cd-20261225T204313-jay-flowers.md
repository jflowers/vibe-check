---
tag: ci-cd
author: jay-flowers
category: gotcha
created_at: 2026-12-25T20:43:13Z
identity: ci-cd-20261225T204313-jay-flowers
tier: draft
as_of: "vibe-check@9865ea9b6dc290254e532872a4aa0f2111473f98"
---

Env-routing a reusable workflow's inputs into run: scripts preserves the input-injection defense only while each value lands as a standalone quoted word ("$VAR", "${args[@]}"). Embedding the value mid-word inside a larger double-quoted string — e.g. git clone --branch "v${VERSION}" — breaks that containment: $(...) and backtick command substitution execute inside double quotes, and a literal double quote escapes the word, so a crafted value executes shell at the interpolation point even though the input was env-routed and the workflow header still reads as defended. Fix at the point of use: validate the input's format at the top of the consuming step — allowlist, ::error naming the offending value, exit 2 — matching the fail-closed semantics vibe-check's gates already apply to their own config inputs (coverage-ratchet floor domain validation; the structural gate's Language step, hermetically pinned by extracting the step's run: block and executing it with bash in cmd/vibe-check/language_step_test.go). 'Leave validation to the downstream tool' does not transfer when the interpolation happens before the tool runs: analyze's pin check verifies the built binary, but the clone-time interpolation precedes any tool interception.
