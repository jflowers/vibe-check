---
topic: go-testing
tier: draft
compiled_at: 2026-12-28T00:27:19Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - go-testing-20261101T001913-jay-flowers
  - go-testing-20261101T001914-jay-flowers
  - go-testing-20261101T155330-jay-flowers
  - go-testing-20261101T155334-jay-flowers
  - go-testing-20261101T161330-jay-flowers
  - go-testing-20261101T161335-jay-flowers
  - ci-merge-tree-20261101T161332-jay-flowers
  - ci-supply-chain-20261101T002536-jay-flowers
  - dependency-management-20261101T015600-jay-flowers
  - error-path-testing-20261030T173326-jay-flowers
  - review-process-20261031T193047-jay-flowers
  - version-pinning-20261101T002550-jay-flowers
  - version-pinning-20261101T015552-jay-flowers
---

# go-testing

## Make PATH-shim tests prove the shim was reachable

After writing a PATH-shim script with `WriteFile`, call `os.Chmod(script, 0o755)` explicitly: the process umask can strip execute bits from the mode passed to `WriteFile`. [go-testing-20261101T001913-jay-flowers] Because `exec.LookPath` skips non-executable files, a poison-binary test can pass vacuously: the “never invoked” assertion succeeds because the shim was invisible, not because the code correctly avoided it. [go-testing-20261101T001913-jay-flowers] In vibe-check PR #75, both `installPoisonRipwire` and `installFakeRipwireWrapper` added the post-write `Chmod` and a comment explaining the vacuous-pass risk. [go-testing-20261101T001913-jay-flowers]

Use POSIX shell single-quoting when interpolating paths into shell wrappers, not `fmt %q`: the latter produces double quotes, which still let `sh` expand dollar signs and backticks in adversarial `TMPDIR` paths. [go-testing-20261101T001913-jay-flowers]

## Make first-error diagnostics deterministic

When a fail-closed validator reports only the first missing attribute, iterate an ordered slice of label/value pairs rather than a map, whose iteration order can vary between runs. [go-testing-20261101T001914-jay-flowers] In vibe-check PR #75, `internal/ripwireadapter/parse_deps.go` replaced `requireInts(map[string]*int)` with variadic `intAttr` pairs in declaration order. [go-testing-20261101T001914-jay-flowers] Pin the chosen first error in the malformed-input table, as the `wantErr` entry did with `"<deps> missing files attribute"`, so a later reordering or return to map iteration can fail a regression test. [go-testing-20261101T001914-jay-flowers]

## Inject filesystem enumeration failures through `fs.GlobFS`

To exercise a production call to `fs.Glob`, use a small struct that embeds `fs.FS` and implements `Glob(string) ([]string, error)` with a value receiver. [go-testing-20261101T155330-jay-flowers, go-testing-20261101T155334-jay-flowers] When the supplied filesystem implements `fs.GlobFS`, `fs.Glob` dispatches to its `Glob` method instead of walking the filesystem itself. [go-testing-20261101T155330-jay-flowers, go-testing-20261101T155334-jay-flowers]

Use a `globErrFS` that returns a sentinel error, then assert with `errors.Is` that the sentinel survives the production `%w` wrap. [go-testing-20261101T155330-jay-flowers, go-testing-20261101T155334-jay-flowers] For success-path enumeration, an `orderedGlobFS` can return canned matches in a chosen order or return no matches without using a real filesystem or `embed.FS`. [go-testing-20261101T155330-jay-flowers, go-testing-20261101T155334-jay-flowers] Pairing canned matches with `emptyFS` lets enumeration advertise a ghost entry and exercise the subsequent read-failure branch hermetically. [go-testing-20261101T155330-jay-flowers]

## Test the behavior at a seam that survives the CI merge

When PR CI builds the feature branch merged into the current tip of main, branch-local success does not establish that the merge tree will type-check. [go-testing-20261101T161330-jay-flowers, go-testing-20261101T161335-jay-flowers] In vibe-check PR #75, `TestRun_GlobEnumerationError` called the branch version of `run`, but main had independently added a third `ciAssets fs.FS` parameter, so the call passed locally and failed type-checking in CI. [go-testing-20261101T161330-jay-flowers, go-testing-20261101T161335-jay-flowers]

The replacement, `TestDeployCategory_GlobEnumerationError`, targets `deployCategory(assets, cat, root, writeFile, force)`, which owns the `fs.Glob` call and had the same signature in both trees. [go-testing-20261101T161330-jay-flowers, go-testing-20261101T161335-jay-flowers] For this injected-error case, a nil `writeFile` and a temp-directory root that has not been resolved with `EvalSymlinks` are safe because the glob is the first operation and its error returns before any write. [go-testing-20261101T161330-jay-flowers] Prefer the innermost function that owns the behavior over an outer wrapper whose signature is still evolving, and explain that choice in a test comment. [go-testing-20261101T161335-jay-flowers]

Retarget the test without weakening its assertion: the replacement still used `errors.Is` to check that the sentinel survived in the error chain. [ci-merge-tree-20261101T161332-jay-flowers]

Before pushing fixes, simulate the merge of `origin/main` and `HEAD` with `git merge-tree` and verify the resulting tree in a temporary worktree with build, vet, and race-enabled tests. [go-testing-20261101T161330-jay-flowers, go-testing-20261101T161335-jay-flowers] Run the coverage ratchet against that same merge tree when it is part of CI. [go-testing-20261101T161335-jay-flowers]

## Exercise both failure points of an atomic write

Create a directory at the staged `.tmp` path to make `os.WriteFile` fail with `EISDIR`, and in a separate test create a directory at the final target path to make `os.Rename` fail. [error-path-testing-20261030T173326-jay-flowers] Assert that neither failure leaves a staged file behind and that both map to the tool-failure exit code 2. [error-path-testing-20261030T173326-jay-flowers] The coverage ratchet exercises these paths in `TestWriteBaseline_RenameFailureCleansStagedFile` in `internal/coverratchet/baseline_test.go` and `TestRunRatchet_UpdateBaselineWriteFailure` in `cmd/coverage-ratchet/ratchet_test.go`. [error-path-testing-20261030T173326-jay-flowers]

## Reconcile generated CI pins with the distribution path

A binary built with `go install module@version` can report its module version through `debug.ReadBuildInfo`, but the module-cache build has no `vcs.revision` and does not receive the release linker flags, so it cannot derive its own release commit offline. [ci-supply-chain-20261101T002536-jay-flowers, version-pinning-20261101T002550-jay-flowers] A GoReleaser-built binary can emit SHA-pinned `uses:` references offline when `-X main.commit={{.Commit}}` embeds the full 40-character release commit. [version-pinning-20261101T002550-jay-flowers] Check the linker flags in `.goreleaser.yaml` and the variables in `cmd/*/main.go` before ruling out offline SHA pinning. [version-pinning-20261101T002550-jay-flowers]

Without an embedded commit, resolve the release tag over the network and fail closed if resolution is unavailable. [ci-supply-chain-20261101T002536-jay-flowers] A `git ls-remote` query for `refs/tags/<tag>^{}` resolves an annotated tag but returns no match for a lightweight tag, which can make an existing tag look missing. [version-pinning-20261101T015552-jay-flowers] If the peeled query succeeds but returns no match, fall back to `refs/tags/<tag>`, which points directly to the commit for a lightweight tag, or document that releases must use annotated tags. [version-pinning-20261101T015552-jay-flowers] Capture Git’s stderr rather than relying on `.Output()` alone, so failures such as DNS errors or a missing repository don’t all surface as `exit status 128`. [version-pinning-20261101T015552-jay-flowers] Bound the subprocess with `context.WithTimeout`; a signal-only context does not impose a deadline on a stalled connection. [version-pinning-20261101T015552-jay-flowers]

Reconcile the generator’s pinning policy explicitly with both the convention pack and the consumer README. [ci-supply-chain-20261101T002536-jay-flowers] In vibe-check’s init-scaffolds-structural-gate-caller design, D3 used the README’s tag guidance for the `version:` input to justify tag-pinning the `uses:` ref, even though the README recommends a SHA for `uses:` and the generated callers were in tension with CI-001 and Constitution Principle V. [ci-supply-chain-20261101T002536-jay-flowers]

## Account for transitive test dependencies in `go.sum` verification

Promoting a module already in the graph from a `/go.mod`-only checksum entry to a direct requirement can add `h1:` zip checksums for its test-only transitive dependencies, even if the main module never compiles them. [dependency-management-20261101T015600-jay-flowers] Promoting `go.yaml.in/yaml/v3` at `v3.0.4` added zip checksums for both that module and `gopkg.in/check.v1`, although design D13 predicted only the YAML module’s checksum. [dependency-management-20261101T015600-jay-flowers] List those transitive test-dependency checksums explicitly in dependency notes and expected `go.sum` deltas so the next audit can account for them. [dependency-management-20261101T015600-jay-flowers]

## Reconcile scaffolding comments before review

In a multi-task PR, comments about what a later task must wire up go stale as soon as that wiring lands in the same diff. [review-process-20261031T193047-jay-flowers] In vibe-check’s ripwire adapter, `guard.go` still said nothing called the guard after `assembly.go` wired it in, `adapter_test.go` still described `Analyze` as a stub, and `parse_cc.go` referred to nonexistent task consumers. [review-process-20261031T193047-jay-flowers] Before requesting review, search for “yet,” “not implemented,” “must call,” and task-number references, then check each comment against the final wiring or keep wiring-state comments in the file that does the wiring. [review-process-20261031T193047-jay-flowers]
