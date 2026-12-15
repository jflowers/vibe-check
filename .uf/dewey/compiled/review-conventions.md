---
topic: review-conventions
tier: draft
compiled_at: 2026-12-15T12:31:18Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - review-conventions-20261029T155359-jay-flowers
  - review-conventions-20261029T181234-jay-flowers
  - review-conventions-20261030T173305-jay-flowers
---

# review-conventions

## File-size reviews in vibe-check

The convention pack’s `AD-007` rule sets a 400-line limit for source files; established practice in vibe-check applies that limit to production source files only and follows a larger norm for `*_test.go` files [review-conventions-20261029T155359-jay-flowers, review-conventions-20261030T173305-jay-flowers].

On main, test files range from roughly 450 to 1737 lines while production files stay under 400 lines [review-conventions-20261029T155359-jay-flowers]. For example, `metrics/report/render_test.go` is 1737 lines, `cmd/vibe-check/analyze_test.go` is 1689, and `cmd/vibe-check/diff_test.go` is 1627 [review-conventions-20261029T155359-jay-flowers, review-conventions-20261030T173305-jay-flowers]. Under this established practice, architect reviewers should flag only production files against `AD-007`; flagging a test file for length is a false MEDIUM finding [review-conventions-20261029T155359-jay-flowers, review-conventions-20261030T173305-jay-flowers].

## Recording project-specific overrides

Learnings provide advisory context and do not override convention-pack requirements; use the pack’s `*-custom.md` files for project-specific threshold overrides [review-conventions-20261029T181234-jay-flowers]. Codify vibe-check’s production-only scope for `AD-007` as a `CR-NNN` rule in `agent-design-custom.md`, with a justification based on established repository practice, so the override is versioned with the pack and visible to every agent that loads it [review-conventions-20261029T181234-jay-flowers]. A draft learning alone leaves the unmodified MUST rule authoritative for agents that never read the learnings [review-conventions-20261029T181234-jay-flowers].
