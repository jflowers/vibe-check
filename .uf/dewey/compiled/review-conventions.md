---
topic: review-conventions
tier: draft
compiled_at: 2026-12-28T00:29:42Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - review-conventions-20261029T155359-jay-flowers
  - review-conventions-20261029T181234-jay-flowers
  - review-conventions-20261030T173305-jay-flowers
  - convention-pack-authoring-20260901T210545-jay-flowers
  - convention-pack-authoring-20260901T210556-jay-flowers
---

# review-conventions

## File-size reviews in vibe-check

The convention pack’s `AD-007` rule sets a 400-line limit for source files; established practice in vibe-check applies that limit to production source files only and follows a larger norm for `*_test.go` files [review-conventions-20261029T155359-jay-flowers, review-conventions-20261030T173305-jay-flowers].

On main, test files range from roughly 450 to 1737 lines while production files stay under 400 lines [review-conventions-20261029T155359-jay-flowers]. For example, `metrics/report/render_test.go` is 1737 lines, `cmd/vibe-check/analyze_test.go` is 1689, and `cmd/vibe-check/diff_test.go` is 1627 [review-conventions-20261029T155359-jay-flowers, review-conventions-20261030T173305-jay-flowers]. Under this established practice, architect reviewers should flag only production files against `AD-007`; flagging a test file for length is a false MEDIUM finding [review-conventions-20261029T155359-jay-flowers, review-conventions-20261030T173305-jay-flowers].

## Recording project-specific overrides

Learnings provide advisory context and do not override convention-pack requirements; use the pack’s `*-custom.md` files for project-specific threshold overrides [review-conventions-20261029T181234-jay-flowers]. Codify vibe-check’s production-only scope for `AD-007` as a `CR-NNN` rule in `agent-design-custom.md`, with a justification based on established repository practice, so the override is versioned with the pack and visible to every agent that loads it [review-conventions-20261029T181234-jay-flowers]. A draft learning alone leaves the unmodified MUST rule authoritative for agents that never read the learnings [review-conventions-20261029T181234-jay-flowers].

## Convention pack structure

When creating a pack in `.opencode/uf/packs/`, use an existing pack such as `go.md` or `default.md` as the structural template [convention-pack-authoring-20260901T210556-jay-flowers]. Before submitting for review, check for all five structural elements: YAML frontmatter with `pack_id`, `language`, and `version`; the template marker immediately after the frontmatter; rule headings in the form `### AD-NNN Rule Name [MUST]`; Severity, Rationale, Threshold, Enforcement, and Example fields for each rule; and a trailing `## Custom Rules` section pointing to the `*-custom.md` companion file [convention-pack-authoring-20260901T210556-jay-flowers]. The agent-design-pack code review raised four LOW findings for missing template elements [convention-pack-authoring-20260901T210556-jay-flowers].

## Verifying CLI-based enforcement

Before specifying a convention pack rule that relies on a vibe-check CLI flag, check `cmd/vibe-check/analyze.go` to confirm that the flag exists and that its semantics match the rule [convention-pack-authoring-20260901T210545-jay-flowers]. The supported flags are `--max-instability`, `--max-distance`, `--max-lcom` (integer), `--no-circular-deps`, `--timeout`, and `--output` (short form `-o`) [convention-pack-authoring-20260901T210545-jay-flowers]. In the agent-design-pack session, three spec reviewers independently flagged `AD-002`’s `--max-ce` and `AD-009`’s `--min-cohesion=0.5` as nonexistent or semantically incompatible with the CLI [convention-pack-authoring-20260901T210545-jay-flowers].

For any rule that references an unimplemented flag, explicitly label it a “forward reference to a planned feature” and specify a fallback enforcement method, such as heuristic review or inspection of JSON output [convention-pack-authoring-20260901T210545-jay-flowers]. Follow this pattern, established in the `AD-002`/`AD-008` fixes, for future rules that reference planned tooling [convention-pack-authoring-20260901T210545-jay-flowers].
