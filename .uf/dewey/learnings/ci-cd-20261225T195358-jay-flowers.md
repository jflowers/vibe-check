---
tag: ci-cd
author: jay-flowers
category: gotcha
created_at: 2026-12-25T19:53:58Z
identity: ci-cd-20261225T195358-jay-flowers
tier: draft
as_of: "vibe-check@ca3bc41906f65c49f3992f55adb987048ba9c723"
---

Executing a GitHub Actions `shell: bash` step from a Go test has four fidelity traps beyond "run the script": (1) run it under bash, not /bin/sh — `set -euo pipefail` uses non-POSIX pipefail, and GitHub's shell: bash itself adds -eo pipefail; (2) skip via exec.LookPath("bash") on hosts without bash (Windows) so `go test ./...` stays green — Actions runners always ship bash, dev machines may not; (3) any $GITHUB_OUTPUT append runs under set -u: unset, it kills the script, so the harness must point it at a temp file, which conveniently is also the assertion point; (4) chmod-000 "unreadable subtree" fixtures do not block reads when tests run as root (containers), so that case needs a root guard or environment-dependent assertions.
