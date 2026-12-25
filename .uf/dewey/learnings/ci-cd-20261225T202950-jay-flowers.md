---
tag: ci-cd
author: jay-flowers
category: pattern
created_at: 2026-12-25T20:29:50Z
identity: ci-cd-20261225T202950-jay-flowers
tier: draft
as_of: "vibe-check@08d44f0e0d20f21d33f4bb0f6350e9dc8b6d846c"
---

A reusable workflow that builds a third-party tool on `runs-on: ubuntu-latest` inherits the runner image's preinstalled toolchain as an undeclared, mutable dependency. ubuntu-latest is a rolling alias whose preinstalled compiler set changes across image generations, while callers pin the workflow by commit SHA and cannot control runs-on — so a rotation that drops the hardcoded compiler (e.g. CC=gcc-14 for C++23) breaks every cache-miss consumer with a confusing cmake error, intermittently (warm caches keep working), until each consumer bumps its pin. Assert the toolchain up front (command -v with an actionable ::error naming the missing tool), provision it when absent (apt-get fallback), or pin the image version — and document the prerequisite in the workflow header and the consumer-facing README section.
