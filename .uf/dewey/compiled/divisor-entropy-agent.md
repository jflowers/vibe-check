---
topic: divisor-entropy-agent
tier: draft
compiled_at: 2026-12-15T12:26:03Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - divisor-entropy-agent-20260831T182255-jay-flowers
  - divisor-entropy-agent-20260831T190914-jay-flowers
  - divisor-entropy-agent-20260831T192522-jay-flowers
  - divisor-entropy-agent-20260831T210347-jay-flowers
  - divisor-entropy-agent-20260831T231711-jay-flowers
---

# divisor-entropy-agent

## Scope and current status

`add-divisor-entropy-agent` is the vibe-check OpenSpec change for GitHub issue #3 on branch `opsx/add-divisor-entropy-agent`; it adds the divisor-entropy Review Council agent, a deterministic `vibe-check diff` command, and an embedded-asset scaffolder exposed through `vibe-check init`. [divisor-entropy-agent-20260831T210347-jay-flowers, divisor-entropy-agent-20260831T231711-jay-flowers]

The working artifacts are under `openspec/changes/add-divisor-entropy-agent/`: `proposal.md`, `design.md`, `tasks.md`, and the specs for `analyze-command`, `diff-command`, `divisor-entropy-agent`, and `init-command`. [divisor-entropy-agent-20260831T231711-jay-flowers]

At the latest handoff, Step 6 spec review was complete: Adversary scored 9/10, Architect scored 9/10 for both Alignment and Domain, Guard approved with advisories at 8/10, and Testing scored 9/10; no HIGH or CRITICAL findings remained, and advisories F1–F7 were fixed. [divisor-entropy-agent-20260831T231711-jay-flowers] `openspec validate add-divisor-entropy-agent --strict` passed, and the spec-review-passed marker was written at the end of `tasks.md`. [divisor-entropy-agent-20260831T231711-jay-flowers] All implementation checkboxes were still unchecked, and the code-review marker had not been written. [divisor-entropy-agent-20260831T231711-jay-flowers]

## Delta and verdict contract

The agent runs `vibe-check analyze` on the base and PR refs, then delegates the verdict to `vibe-check diff <base.json> <pr.json>` rather than computing deltas in its prompt. [divisor-entropy-agent-20260831T210347-jay-flowers] The CLI is a thin wrapper around pure, table-tested Go logic in `metrics/`: `ComputeDelta` produces a `GraphDelta`, and `DecideVerdict` applies `VerdictThresholds` to return a `Verdict`. [divisor-entropy-agent-20260831T192522-jay-flowers, divisor-entropy-agent-20260831T231711-jay-flowers]

The protected defaults return `REQUEST_CHANGES` for any new cycle, ΔInstability ≥ 0.15, ΔDistance ≥ 0.20, or ΔLCOM ≥ 2; smaller positive shifts return `COMMENT`, and improvement or stability returns `APPROVE`. [divisor-entropy-agent-20260831T231711-jay-flowers] Float deltas are rounded to four decimal places, half away from zero, before comparison; the inclusive `diff` thresholds intentionally differ from the strict `>` absolute ceilings in `analyze`. [divisor-entropy-agent-20260831T210347-jay-flowers, divisor-entropy-agent-20260831T231711-jay-flowers] Cycle identity uses equality of member sets because each reported cycle represents a Tarjan strongly connected component. [divisor-entropy-agent-20260831T192522-jay-flowers]

Added and removed packages are reported but do not trigger delta gates; the proposed zone-of-pain/uselessness gate for new packages was dropped because absolute quality is already covered by `vibe-check analyze --max-distance`. [divisor-entropy-agent-20260831T210347-jay-flowers] The change delivers a point-in-time base-to-PR comparison, not longitudinal architectural-drift tracking. [divisor-entropy-agent-20260831T210347-jay-flowers]

A successful `analyze` exit is not proof of reliable measurements: package-load failures can produce warnings and zeroed type metrics while still emitting a valid graph. [divisor-entropy-agent-20260831T190914-jay-flowers, divisor-entropy-agent-20260831T192522-jay-flowers] The Partial-Build Degraded Verdict requirement checks `ModuleGraph.Warnings` and whether `Status` is `complete` on both inputs; unreliable measurements produce `COMMENT`, annotate affected packages, and suppress misleading added/removed-package output. [divisor-entropy-agent-20260831T210347-jay-flowers] Nil `ComputeDelta` inputs also set the unreliable flag and produce `COMMENT`, never a false `APPROVE`. [divisor-entropy-agent-20260831T231711-jay-flowers]

## Agent permissions and scaffolding

Divisor-entropy is the second divisor to enable bash, after divisor-curator; it follows curator’s deny-by-default pattern with specific allows, and its temperature of 0.1 matches divisor-architect rather than curator’s 0.2. [divisor-entropy-agent-20260831T192522-jay-flowers, divisor-entropy-agent-20260831T210347-jay-flowers] The final nine-entry allowlist is `git merge-base *`, `git rev-parse *`, `git worktree add *`, `git worktree remove *`, `git worktree prune`, `git fetch origin *`, `git check-ref-format *`, `vibe-check analyze *`, and `vibe-check diff *`. [divisor-entropy-agent-20260831T210347-jay-flowers, divisor-entropy-agent-20260831T231711-jay-flowers] `vibe-check analyze` gains `--output`/`-o` so the agent can write the graph files needed by `diff` without requiring additional shell permissions. [divisor-entropy-agent-20260831T231711-jay-flowers]

The primary ref defense is validation with `^[A-Za-z0-9._/-]+$` and `git rev-parse --verify --end-of-options <ref>^{commit}`; any OpenCode catch-all denial of compound or metacharacter commands is defense in depth, not a guarantee. [divisor-entropy-agent-20260831T210347-jay-flowers] OpenCode’s last-matching-rule precedence was verified, but the static frontmatter contract test does not establish how compound commands are parsed at runtime. [divisor-entropy-agent-20260831T190914-jay-flowers] The Git allowlist is not read-only: fetch and worktree operations mutate local state. [divisor-entropy-agent-20260831T182255-jay-flowers]

`vibe-check analyze` forces `GOTOOLCHAIN=local` in the sanitized subprocess environment rather than passing through a host value or relying on a shell prefix that the agent’s allowlist would reject. [divisor-entropy-agent-20260831T190914-jay-flowers, divisor-entropy-agent-20260831T210347-jay-flowers] Analysis still executes target build tooling, so trusted refs are a required operating constraint, and privileged CI should also export `GOTOOLCHAIN=local`. [divisor-entropy-agent-20260831T210347-jay-flowers, divisor-entropy-agent-20260831T231711-jay-flowers]

The scaffolder uses `scaffold.Run(opts Options)(*Result,error)`, reports `Forced`, and reuses `metrics.ValidateProjectPath` for the existing-root requirement; `RunInit` honors `ctx.Err`, and the drift check uses `--force`. [divisor-entropy-agent-20260831T182255-jay-flowers, divisor-entropy-agent-20260831T192522-jay-flowers] The embedded asset carries a stable, versionless marker and a `## Security / Operating Constraints` section. [divisor-entropy-agent-20260831T231711-jay-flowers] Guard verified that the scaffold requires no new Go dependencies: Cobra and an embed-plus-defensive-copy precedent already exist. [divisor-entropy-agent-20260831T182255-jay-flowers]

## Review lessons

Check Constitution alignment claims against the design and implementation rather than trusting the summary table: Guard flagged the original claim of determinism while the prompt still computed the delta, and only the move to pure Go justified a Principle VI PASS. [divisor-entropy-agent-20260831T182255-jay-flowers, divisor-entropy-agent-20260831T210347-jay-flowers] Principle III remains PARTIAL because the JSON payloads lack provenance metadata, and Principle V remains PARTIAL because analysis executes target build tooling. [divisor-entropy-agent-20260831T210347-jay-flowers] Verify novelty claims such as “only” or “all existing” against sibling-agent frontmatter; curator was already a precedent for granular bash permissions. [divisor-entropy-agent-20260831T182255-jay-flowers]

When a deterministic function becomes the sole verdict authority, trace every normative gate and required output through its input and output types and into a test. [divisor-entropy-agent-20260831T192522-jay-flowers] Architect found that the draft model omitted abstractness (`A`), could not express the then-required new-package zone gate, ignored graph warnings, and had no field for required entropy-direction output. [divisor-entropy-agent-20260831T192522-jay-flowers] The review also caught stale “no metrics API changes” wording and an unexplained difference between inclusive delta triggers and strict absolute ceilings. [divisor-entropy-agent-20260831T192522-jay-flowers]

Cross-check threat-model requirements against reused code, the exact command allowlist, and documented runtime behavior. [divisor-entropy-agent-20260831T190914-jay-flowers] In review, the reused environment sanitizer did not preserve `GOTOOLCHAIN`, while the bare-command allowlist prevented setting it inline; the mitigation had to move into `analyze` itself. [divisor-entropy-agent-20260831T190914-jay-flowers, divisor-entropy-agent-20260831T210347-jay-flowers] Also check requirements against tasks, tests, fixtures, and the shipped asset: the final review cycle caught missing degraded-build coverage, blocked file output and ref validation, non-normative trusted-ref constraints, and an underspecified asset marker. [divisor-entropy-agent-20260831T231711-jay-flowers]

Guard verified bidirectional traceability for all seven issue acceptance criteria, no orphan tasks, and a defined coverage strategy with ≥80% targets. [divisor-entropy-agent-20260831T182255-jay-flowers] That review found `.golangci.yml` but no in-tree `.github/workflows/` despite the changelog’s reference to `ci.yml`, so the documented coverage target was not evidence of an existing CI coverage gate. [divisor-entropy-agent-20260831T182255-jay-flowers]

## Resuming implementation

Re-run `/uf.unleash` on `opsx/add-divisor-entropy-agent`; the spec-review marker and unchecked tasks should resume the workflow at Step 7 Implement, not reopen Step 6. [divisor-entropy-agent-20260831T231711-jay-flowers] Load the `pre-flight` skill to derive the current build and test commands from repository configuration rather than hardcoding them; the handoff records `go build ./...`, `go test -race -count=1 ./...`, `go vet ./...`, and `golangci-lint run ./...` as the known `AGENTS.md` commands. [divisor-entropy-agent-20260831T231711-jay-flowers]

Execute the 11 task groups phase by phase, taking non-`[P]` tasks sequentially before parallel tasks, limiting parallel batches to four workers, checking off each task on completion, and running pre-flight in hard-gate mode after each phase. [divisor-entropy-agent-20260831T231711-jay-flowers] After implementation, proceed through Step 8 Code Review, Step 9 Retrospective, and Step 10 Demo; write the code-review marker only after council approval. [divisor-entropy-agent-20260831T231711-jay-flowers]
