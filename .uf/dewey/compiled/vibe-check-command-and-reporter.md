---
topic: vibe-check-command-and-reporter
tier: draft
compiled_at: 2026-12-15T12:35:01Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - vibe-check-command-and-reporter-20260902T143441-jay-flowers
  - vibe-check-command-and-reporter-20260902T143445-jay-flowers
  - vibe-check-command-and-reporter-20260902T143457-jay-flowers
---

# vibe-check-command-and-reporter

## Scaffold Deployment

Use `deployCategory` to share the deployment logic for agents and commands: glob for embedded assets, prepare the destination with `ensureDir`, iterate over the files, and prefix each result path with its category. [vibe-check-command-and-reporter-20260902T143441-jay-flowers]

`Run()` calls `deployCategory` for each category and merges the `Result` slices. [vibe-check-command-and-reporter-20260902T143441-jay-flowers] Category prefixes distinguish entries such as `agents/divisor-entropy.md` and `commands/vibe-check.md`. [vibe-check-command-and-reporter-20260902T143441-jay-flowers]

Reuse `ensureDir` and `verifyContained` for both destinations to preserve symlink safety, containment checks, and path validation. [vibe-check-command-and-reporter-20260902T143441-jay-flowers]

Keep the embedded agent and command assets in separate `embed.FS` variables, each with its own `//go:embed` directive. [vibe-check-command-and-reporter-20260902T143441-jay-flowers] A `//go:embed` glob that matches no files causes a compile-time failure, so the spec should not describe zero-match embedding as a successful case. [vibe-check-command-and-reporter-20260902T143457-jay-flowers]

## Test Organization

Treat the AD-007 400-line file-size threshold as a MUST rule and plan the split during implementation rather than waiting for code review. [vibe-check-command-and-reporter-20260902T143445-jay-flowers]

- Keep deployment lifecycle tests in `scaffold_test.go`: deploy, skip, force, sorting, and mixed results. [vibe-check-command-and-reporter-20260902T143445-jay-flowers] Keep `orderedGlobFS` and `emptyFS` there because the lifecycle tests use them. [vibe-check-command-and-reporter-20260902T143445-jay-flowers]
- Keep symlink, traversal, and containment tests in `security_test.go`. [vibe-check-command-and-reporter-20260902T143445-jay-flowers]
- Keep embedded asset contract tests and the `frontmatterDescription` and `bashPermissions` helpers in `contract_test.go`. [vibe-check-command-and-reporter-20260902T143445-jay-flowers]

Shared constants remain accessible across the test files because they are in the same package. [vibe-check-command-and-reporter-20260902T143445-jay-flowers]

## Design Review and Task Planning

Constitution Principle IV requires the design document to include a coverage strategy. [vibe-check-command-and-reporter-20260902T143457-jay-flowers] The Tester rated its omission CRITICAL while other reviewers rated it MEDIUM or HIGH; the review resolved the issue by adding a Test Strategy section covering scaffold Go code, embedded asset contracts, and agent behavioral validation. [vibe-check-command-and-reporter-20260902T143457-jay-flowers]

Add a dedicated documentation section to `tasks.md` so initial planning does not overlook updates to `README`, `AGENTS.md`, `CHANGELOG`, `doc.go`, and the GoDoc in `init.go`. [vibe-check-command-and-reporter-20260902T143457-jay-flowers]
