---
tag: go-toolchain
author: jay-flowers
category: gotcha
created_at: 2026-12-24T17:42:00Z
identity: go-toolchain-20261224T174200-jay-flowers
tier: draft
as_of: "vibe-check@42804c964033c1f854a3b78e6011ba0a866a1320"
---

In a Go module, only the `go` directive enforces build-toolchain currency in both GOTOOLCHAIN modes; the `toolchain` directive is silently ignored under GOTOOLCHAIN=local (e.g., mise-managed environments), so `go install module@tag` can build a binary whose linked go/types is older than the release binary of the same tag — that binary then rejects every package of a newer-`go` module with go/types' "requires newer Go version goX (application built with goY)" signature. Distribute-by-install CLI tools must encode their true minimum toolchain in the `go` line (major.minor, not patch — patch-pinning needlessly rejects compatible older-patch builders) and treat `toolchain` as a dev/CI default only. The stale-binary failure is detectable in go/packages pkg.Errors for an actionable reinstall message; the neighboring failure (host toolchain older than the target module) fails earlier at `go list` time with "go.mod requires go >= X" and needs a different remedy (upgrade the local toolchain). Canonical case: vibe-check issue #193, fixed by raising go 1.26.0 → 1.27.0 while keeping toolchain go1.27.5.
