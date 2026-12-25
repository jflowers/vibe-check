---
tag: ci-cd
author: jay-flowers
category: pattern
created_at: 2026-12-25T21:17:27Z
identity: ci-cd-20261225T211727-jay-flowers
tier: draft
as_of: "vibe-check@a5d4a2124beb803510f11af4598bc8f6f15deea0"
---

When a fail-closed version pin lives in the consuming tool (post-build), the provisioning workflow should still assert content at fetch time. A tag clone is sometimes mandatory — cmake version stamping stamps the release only when HEAD sits exactly on the tag — so pinning by checking out a commit SHA directly is not always available. Clone-the-tag-then-assert works: after `git clone --branch vX --depth 1`, assert `git rev-parse HEAD` matches the pinned commit and fail fast with a ::error naming the upstream tag move. This converts an upstream retag from a late, cause-ambiguous refusal inside the consumer (whose error names the caller's correctly-configured input) into an immediate, actionable provisioning failure, keeps same-input builds reproducible across time, and closes the gap where the workflow's own version-line check (prefix-only, no built_from) is weaker than the pin it exists to serve.
