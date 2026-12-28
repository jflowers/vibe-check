---
topic: vibe-check-command-and-reporter
tier: draft
compiled_at: 2026-12-28T00:33:36Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - vibe-check-command-and-reporter-20260902T143441-jay-flowers
  - vibe-check-command-and-reporter-20260902T143445-jay-flowers
  - vibe-check-command-and-reporter-20260902T143457-jay-flowers
  - cli-architecture-20261030T173307-jay-flowers
  - documentation-review-20260902T173604-jay-flowers
  - regression-guard-20261217T153246-jay-flowers
  - revamp-vibe-check-reporter-20261005T192252-jay-flowers
  - revamp-vibe-check-reporter-20261005T192257-jay-flowers
  - spec-verification-20261031T202456-jay-flowers
  - task-verification-20261031T202454-jay-flowers
  - test-quality-20261213T172537-jay-flowers
---

# vibe-check-command-and-reporter

## Scaffold Deployment

Use `deployCategory` to share the deployment logic for agents and commands: glob for embedded assets, prepare the destination with `ensureDir`, iterate over the files, and prefix each result path with its category. [vibe-check-command-and-reporter-20260902T143441-jay-flowers]

`Run()` calls `deployCategory` for each category and merges the `Result` slices. [vibe-check-command-and-reporter-20260902T143441-jay-flowers] Category prefixes distinguish entries such as `agents/divisor-entropy.md` and `commands/vibe-check.md`. [vibe-check-command-and-reporter-20260902T143441-jay-flowers]

Reuse `ensureDir` and `verifyContained` for both destinations to preserve symlink safety, containment checks, and path validation. [vibe-check-command-and-reporter-20260902T143441-jay-flowers]

Keep the embedded agent and command assets in separate `embed.FS` variables, each with its own `//go:embed` directive. [vibe-check-command-and-reporter-20260902T143441-jay-flowers] A `//go:embed` glob that matches no files causes a compile-time failure, so the spec should not describe zero-match embedding as a successful case. [vibe-check-command-and-reporter-20260902T143457-jay-flowers]

## CLI Architecture

The two binaries, `cmd/vibe-check` and `cmd/coverage-ratchet`, intentionally duplicate about 115 lines of CLI scaffolding: `exitCodeError` and `exitCode` in both `main.go` files, `provenanceEnvelope` and `newProvenanceEnvelope` in both `provenance.go` files (differing only in `producerName`), and `versionString` and `semanticVersion` in `root.go` and `ratchet.go`, respectively. [cli-architecture-20261030T173307-jay-flowers] CS-004 mandates extraction only when duplication spans more than two locations, so the current duplication is permitted. [cli-architecture-20261030T173307-jay-flowers] Follow the existing `cmd/vibe-check` pattern when adding a binary rather than inventing a competing one; issue #73 tracks extracting the exit-code mapping and a producer-parameterized provenance constructor into `internal/climain` before the third binary is added. [cli-architecture-20261030T173307-jay-flowers]

## Test Organization

Treat the AD-007 400-line file-size threshold as a MUST rule and plan the split during implementation rather than waiting for code review. [vibe-check-command-and-reporter-20260902T143445-jay-flowers]

- Keep deployment lifecycle tests in `scaffold_test.go`: deploy, skip, force, sorting, and mixed results. [vibe-check-command-and-reporter-20260902T143445-jay-flowers] Keep `orderedGlobFS` and `emptyFS` there because the lifecycle tests use them. [vibe-check-command-and-reporter-20260902T143445-jay-flowers]
- Keep symlink, traversal, and containment tests in `security_test.go`. [vibe-check-command-and-reporter-20260902T143445-jay-flowers]
- Keep embedded asset contract tests and the `frontmatterDescription` and `bashPermissions` helpers in `contract_test.go`. [vibe-check-command-and-reporter-20260902T143445-jay-flowers]

Shared constants remain accessible across the test files because they are in the same package. [vibe-check-command-and-reporter-20260902T143445-jay-flowers]

## Acceptance Verification and Regression Tests

Before checking off a task in `tasks.md`, map its Verify clause to a concrete test by name and confirm that the test exercises the specified scenario at the specified level. [spec-verification-20261031T202456-jay-flowers, task-verification-20261031T202454-jay-flowers] Phrases such as “crawl test,” “CLI test,” and “two-run byte equality” specify the required evidence; a lower-level test with a matching case name does not count, so add the required test or leave the task open. [spec-verification-20261031T202456-jay-flowers]

In PR #75 (`ripwire-adapter`), Task 3.3 was marked complete even though `guard_test.go` tested only the guard predicate and every `Analyze` fixture had dependency edges, leaving the required synthetic empty-edge crawl untested. [spec-verification-20261031T202456-jay-flowers, task-verification-20261031T202454-jay-flowers] Deleting the production `guardWarnings` append in `assembly.go` still left the entire suite green. [spec-verification-20261031T202456-jay-flowers]

Generate intermediate values through the code under test: feeding hand-constructed post-fix outputs to `metrics.ComputeDelta` only retests its arithmetic and cannot catch regressions in the upstream scenario. [test-quality-20261213T172537-jay-flowers] For the LCOM gate, analyze two real fixture states—a base state and one with a regenerated generated file that adds accessors—then diff the resulting `ModuleGraphs` end to end and assert both the deltas and the `DecideVerdict` outcome. [test-quality-20261213T172537-jay-flowers] Include human-module deltas at or above the gate threshold so the test proves that real signal still triggers the gate. [test-quality-20261213T172537-jay-flowers]

A grep-based CI guard that only runs against clean trees exercises the no-match path, so a broken or overly narrow pattern can leave CI green; PR #182’s name guard exercised only that path on its introducing PR. [regression-guard-20261217T153246-jay-flowers] In the same workflow, run the exact guard pattern against a known-bad canary and fail if it is not caught. [regression-guard-20261217T153246-jay-flowers] If writing the canary literally would make the workflow match itself, construct both the pattern and the canary from split strings such as `'gh''ud'`. [regression-guard-20261217T153246-jay-flowers]

## Design Review and Task Planning

Constitution Principle IV requires the design document to include a coverage strategy. [vibe-check-command-and-reporter-20260902T143457-jay-flowers] The Tester rated its omission CRITICAL while other reviewers rated it MEDIUM or HIGH; the review resolved the issue by adding a Test Strategy section covering scaffold Go code, embedded asset contracts, and agent behavioral validation. [vibe-check-command-and-reporter-20260902T143457-jay-flowers]

Add a dedicated documentation section to `tasks.md` so initial planning does not overlook updates to `README`, `AGENTS.md`, `CHANGELOG`, `doc.go`, and the GoDoc in `init.go`. [vibe-check-command-and-reporter-20260902T143457-jay-flowers]

Run a multi-persona review of artifacts from `/opsx-propose` before implementation: the `opsx/revamp-vibe-check-reporter` review drew three approvals and seven requests for changes from 10 Divisor agents, surfacing 8 HIGH findings and 8 LOW/MEDIUM findings. [revamp-vibe-check-reporter-20261005T192252-jay-flowers] The review caught a design legend that described the raw `Ce` count instead of the Instability ratio `I=Ce/(Ca+Ce)`, and it found no trending-mode requirements in the spec even though task 3.8 required trending. [revamp-vibe-check-reporter-20261005T192252-jay-flowers] It also found that grade thresholds and recommendation rules existed only in the design, that the agent output format lacked an automated regression test, and that manual scaffold sync lacked automated drift detection at the spec-review stage. [revamp-vibe-check-reporter-20261005T192252-jay-flowers] Keep template-driven grade thresholds and recommendation rules in both a design table and independently testable spec requirements so they survive refactoring and can be verified automatically. [revamp-vibe-check-reporter-20261005T192252-jay-flowers] The LOW/MEDIUM findings—including an emoji count mismatch, inconsistent terminology, ambiguous thresholds, and missing CHANGELOG tasks—were resolved before implementation; the HIGH findings were reported as advisories for human judgment. [revamp-vibe-check-reporter-20261005T192252-jay-flowers]

## Reporter Output and Reference Drift

Treat manually maintained examples as part of the output contract: all four code-review findings for the reporter revamp were in `.opencode/references/vibe-check-example-report.md`. [revamp-vibe-check-reporter-20261005T192257-jay-flowers] Recommendation #3 was titled “Reduce abstractness” even though its body identified zero abstractness and called for “Add interfaces.” [revamp-vibe-check-reporter-20261005T192257-jay-flowers] The example added a `**Legend**:` prefix the agent did not emit, used “Stable (Ca > 10)” instead of “Heavily depended-on (Ca > 10),” and showed an Instability Spread grade of “C” where the threshold table called for “C+” for ≤ 2 extremes. [revamp-vibe-check-reporter-20261005T192257-jay-flowers] Four one-line edits fixed the example, but the example-to-template pair still lacked an automated check, unlike the scaffold assets and their `.opencode` source, which are protected by `contract_test.go`. [revamp-vibe-check-reporter-20261005T192257-jay-flowers]

## Documentation Review

The curator approved `opsx/vibe-check-command-and-reporter`, which ships the `/vibe-check` slash command and `vibe-check-reporter` agent as embedded scaffold assets, with two LOW findings. [documentation-review-20260902T173604-jay-flowers] One was extra spacing in `AGENTS.md` at line 347 before `vibe-check init`; the other was the unresolved label-creation gap first flagged in the go-analyze review, with both vibe-check#31 and website#282 still showing `labels: []` at review time. [documentation-review-20260902T173604-jay-flowers]

All documentation gates passed: `CHANGELOG.md` added three spec-linked entries for the command, agent, and scaffold extension; `README.md` documented both asset categories in its init section; `AGENTS.md` updated project structure and architecture; and `doc.go` and `embed.go` updated their GoDoc. [documentation-review-20260902T173604-jay-flowers] Section 5 (Documentation Updates) in `tasks.md` prevented the earlier planning gap, and Task 5.6 was satisfied by filing vibe-check#31 for in-repo docs and unbound-force/website#282 for website sync, both open at review time. [documentation-review-20260902T173604-jay-flowers] No separate blog or tutorial issue was needed because blog#27 already covered the broader agent story and the command was self-documenting. [documentation-review-20260902T173604-jay-flowers]
