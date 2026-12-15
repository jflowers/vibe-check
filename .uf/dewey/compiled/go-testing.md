---
topic: go-testing
tier: draft
compiled_at: 2026-12-15T12:29:03Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - go-testing-20261101T001913-jay-flowers
  - go-testing-20261101T001914-jay-flowers
  - go-testing-20261101T155330-jay-flowers
  - go-testing-20261101T155334-jay-flowers
  - go-testing-20261101T161330-jay-flowers
  - go-testing-20261101T161335-jay-flowers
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

Before pushing fixes, simulate the merge of `origin/main` and `HEAD` with `git merge-tree` and verify the resulting tree in a temporary worktree with build, vet, and race-enabled tests. [go-testing-20261101T161330-jay-flowers, go-testing-20261101T161335-jay-flowers] Run the coverage ratchet against that same merge tree when it is part of CI. [go-testing-20261101T161335-jay-flowers]
