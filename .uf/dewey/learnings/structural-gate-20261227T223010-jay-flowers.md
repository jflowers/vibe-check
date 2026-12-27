---
tag: structural-gate
author: jay-flowers
category: gotcha
created_at: 2026-12-27T22:30:10Z
identity: structural-gate-20261227T223010-jay-flowers
tier: draft
as_of: "zero-dot-force/vibe-check@cf8294dce59593e098380adb113534ce054ac204"
---

Adding a workflow_call input to vibe-check's reusable structural gate that forwards a tighten-only CLI flag requires updating three consumer-facing surfaces together: the workflow's input block and Gate-step env forwarding, the README "Inputs" table (including the total input count in the prose), and the embedded scaffolded caller template (internal/scaffold/assets/ci/vibe-check-structural-gate.yaml plus its golden under internal/scaffold/testdata/ci/, regenerated with -update). The template's commented tighten-only block is the only input surface `vibe-check init --ci` consumers see inside their own repo. PR #244 (the new-package LCOM gate) updated the first two but not the template, leaving max-new-package-lcom undiscoverable from the scaffolded file. Version-skew safety comes free when the pattern is followed: an unset input forwards no flag (the no-override invocation stays byte-identical), and an unknown flag on an older pinned binary exits 2 (tool failure) via main.go's generic error-to-exit-2 mapping rather than the gate-failure exit 1 — but each new input's description must still name the minimum release that carries the flag, and the scaffold template's claim that looser values are "ignored" is wrong either way: the CLI rejects them with exit 2, failing the job.
