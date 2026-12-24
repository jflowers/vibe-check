---
tag: uf-unleash
author: jay-flowers
category: gotcha
created_at: 2026-12-24T17:18:26Z
identity: uf-unleash-20261224T171826-jay-flowers
tier: draft
as_of: "vibe-check@42804c964033c1f854a3b78e6011ba0a866a1320"
---

When /uf.unleash runs a code review on an OpenSpec change whose implementation creates NEW source files outside the spec directory, capture_review_diff only assembles tracked changes plus untracked files under the feature dir — new untracked production files (e.g. internal/goadapter/toolchain.go) are silently absent from the review diff, so reviewers see call sites without the callee. The fix is to run `git add -N <new files>` (intent-to-add, no content staged, nothing committed) before capturing the code-review diff; intent-to-add makes new files appear as tracked changes in the diff. Always cross-check the capture result's files list against `git status --short` for untracked implementation files before dispatching reviewers.
