---
tag: ci-cd
author: jay-flowers
category: gotcha
created_at: 2026-12-02T02:08:13Z
identity: ci-cd-20261202T020813-jay-flowers
tier: draft
as_of: "vibe-check@366c86db9cad8d0520646cf110454775a6f1f9fe"
---

A reusable-workflow pin bump on a workflow_dispatch-only caller (e.g. release.yml's go-release.yml) is NOT exercised by PR CI: GitHub validates `uses:`/`with:` compatibility only when the caller actually runs, and Dependabot rewrites the SHA but never adapts `with:` inputs. So a minor-version interface change in the bumped workflow surfaces only at the next dispatch. Confirm the first release after such a bump; the failure mode is fail-closed (dispatch preflight precedes tag creation, so no broken artifact is published), which keeps the residual risk LOW.
