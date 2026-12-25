---
tag: ci-cd
author: jay-flowers
category: pattern
created_at: 2026-12-25T19:53:57Z
identity: ci-cd-20261225T195357-jay-flowers
tier: draft
as_of: "vibe-check@ca3bc41906f65c49f3992f55adb987048ba9c723"
---

Reusable workflows consumed cross-repo must keep provisioning logic inline (run: blocks): run: steps execute against the caller's checkout, which does not contain the workflow repository's script files, so inline workflow bash cannot be factored out into a tested script file. Hermetic coverage for such bash: a Go test reads the workflow YAML, extracts the step's run: block by step name, executes it with bash against t.TempDir() fixture trees, and asserts the step's GITHUB_OUTPUT — pinning the shipped script without restructuring the workflow. Canonical case: vibe-check's Language step (.github/workflows/reusable_structural_gate.yml), which re-implements cmd/vibe-check/detect.go's detectLanguage order to choose the toolchain; the extraction test mirrors detect_test.go's fixture cases against the bash copy, so the two implementations cannot drift silently (PR #211 feedback, default.md TC-001).
