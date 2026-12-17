---
tag: regression-guard
author: jay-flowers
category: gotcha
created_at: 2026-12-17T15:32:44Z
identity: regression-guard-20261217T153244-jay-flowers
tier: draft
as_of: "vibe-check@1b17053e2d6a870a759fccad571a896a3f46a97d"
---

git grep signals "match found" with exit 0 and "no match" with exit 1; every error condition produces a different nonzero status. A CI tripwire written as `if git grep &lt;pattern&gt;; then &lt;fail&gt;; fi` therefore fails open: an errored grep is indistinguishable from a verified-clean tree and the guard silently passes exactly when its own machinery is broken. Guards whose job is to fail must classify all three outcomes — 0 = match (fail), 1 = clean (pass), anything else = guard malfunction (fail closed). Canonical case: the name-guard workflow added by vibe-check PR #182, whose `if git grep -n -I -i -E \"$pattern\"` treats a hypothetical git grep error as a clean result. Same shape applies to plain `grep -q` legs fed from stdin.
