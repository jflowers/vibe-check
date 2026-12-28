---
topic: scaffold-drift-test
tier: draft
compiled_at: 2026-12-28T00:30:24Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - scaffold-drift-test-20261004T155001-jay-flowers
  - scaffold-drift-test-20261004T155006-jay-flowers
  - scaffold-drift-test-20261004T155015-jay-flowers
  - opsxarchitectural-drift-tracking-20261005T165442-jay-flowers
---

# scaffold-drift-test

## Embedded asset inventory

The vibe-check scaffold package uses two separate embed directives, a variation on the approach used in gaze [scaffold-drift-test-20261004T155006-jay-flowers]. The `categories` slice drives deployment in `Run()`, while the filesystem list in `assetPaths()` drives drift detection; both independently encode which embedded filesystem belongs to each asset category [scaffold-drift-test-20261004T155006-jay-flowers]. When adding a third asset category, update both locations [scaffold-drift-test-20261004T155006-jay-flowers]. Design note D2 documents this maintenance requirement, but the code does not enforce it [scaffold-drift-test-20261004T155006-jay-flowers]. A proposed `categoriesWithFS` struct would pair each category with its `fs.FS` so deployment and drift detection could share one inventory [scaffold-drift-test-20261004T155006-jay-flowers].

## Running the drift test

`TestEmbeddedAssetsMatchSource` is an integration and contract test that reads the real `.opencode/` directory at the project root [scaffold-drift-test-20261004T155015-jay-flowers]. It relies on `findProjectRoot` walking up from the current working directory to find `go.mod`, and on `vibe-check init` having populated `.opencode/` [scaffold-drift-test-20261004T155015-jay-flowers]. On a fresh clone without initialization, the test fails with `.opencode/` directory not found` and directs users to run `vibe-check init --force .` from the repository root [scaffold-drift-test-20261004T155015-jay-flowers]. The test checks `testing.Short()`, so CI can skip it with `go test -short` [scaffold-drift-test-20261004T155015-jay-flowers]. Design D6 documents the intentional exception to TC-004: the test does not use `t.TempDir()` because it must verify the real deployment rather than a temporary copy [scaffold-drift-test-20261004T155015-jay-flowers].

## Architectural drift snapshot storage

For architectural drift tracking, the `--store` flag on `vibe-check analyze` enriches the output's provenance with `commitSHA`, `branch`, and `modulePath`; the Go binary does not store the snapshot [opsxarchitectural-drift-tracking-20261005T165442-jay-flowers]. In CI, the `mx-f-architecture-trend` agent captures the enriched output and calls `dewey_store_learning` to store the snapshot, keeping Dewey SDK dependencies out of the Go metrics core [opsxarchitectural-drift-tracking-20261005T165442-jay-flowers]. For similar features, prefer agent-side integration with MCP-exposed backends over adding HTTP or RPC clients to the core binary [opsxarchitectural-drift-tracking-20261005T165442-jay-flowers].

## Editing large Go files

Prefer the Edit tool for targeted changes, but verify that the edit landed: on Go files of 200+ lines, the tool can fail silently [scaffold-drift-test-20261004T155001-jay-flowers]. The Write tool reliably replaces an entire file, but it can strip non-exported GoDoc and inline comments, and exported GoDoc was also lost in this implementation [scaffold-drift-test-20261004T155001-jay-flowers]. After a full-file replacement with Write, always run `golangci-lint` so `revive` can flag missing comments on exported types and functions, and budget time to restore those comments with targeted edits [scaffold-drift-test-20261004T155001-jay-flowers]. In this implementation, targeted Edit calls restored the GoDoc for `Options`, `Result`, and `Run` [scaffold-drift-test-20261004T155001-jay-flowers]. The removal of function-level comments on existing tests was retained as intentional cleanup because the project conventions do not require GoDoc for unexported functions [scaffold-drift-test-20261004T155001-jay-flowers].
