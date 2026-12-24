---
tag: go-toolchain
author: jay-flowers
category: gotcha
created_at: 2026-12-24T17:17:53Z
identity: go-toolchain-20261224T171753-jay-flowers
tier: draft
as_of: "vibe-check@42804c964033c1f854a3b78e6011ba0a866a1320"
---

In go.mod, the toolchain directive is silently ignored by GOTOOLCHAIN-pinned environments (e.g. mise-managed toolchains running GOTOOLCHAIN=local), so a module-version go install can build a binary with an older toolchain than the release build — same version tag, different results. Only the go directive is a floor such environments cannot ignore: under GOTOOLCHAIN=auto the go command switches toolchains, under GOTOOLCHAIN=local the install fails loudly with "go.mod requires go >= X". Go CLI tools that analyze current Go modules should keep the go line at the newest minor they must analyze, and pair it with analyze-time detection of go/types' TooNew signature ("requires newer Go version goX (application built with goY)") that swaps in a reinstall-or-release-binary remediation. Matching the message text must only ever select remediation wording, never failure classification, so future message drift degrades to the generic error instead of misclassifying a loadable module.
