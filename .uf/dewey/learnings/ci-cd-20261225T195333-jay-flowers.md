---
tag: ci-cd
author: jay-flowers
category: gotcha
created_at: 2026-12-25T19:53:33Z
identity: ci-cd-20261225T195333-jay-flowers
tier: draft
as_of: "vibe-check@ca3bc41906f65c49f3992f55adb987048ba9c723"
---

A fail-closed version+commit pin on an external binary can be silently defeated by that binary's own release process: release pipelines that build in a container without the source .git stamp Linux assets as X.Y.Z-dev / built_from=unknown, which an exact-match pin refuses — so a CI step that downloads the release asset fails downstream with a version-mismatch error that points away from provisioning. Before wiring a release-asset download into CI, run the asset's --version and compare it against the pin. When the stamp is broken, build from the release tag instead (a clone sitting exactly on the tag stamps as the release), assert the stamp before writing the binary to the Actions cache so a bad build is never restored, and keep the runtime pin as the authoritative check.
