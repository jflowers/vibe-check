---
topic: testing
tier: draft
compiled_at: 2026-12-28T00:32:44Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - testing-20261101T143234-jay-flowers
  - testing-20261101T143247-jay-flowers
  - testing-20261101T143248-jay-flowers
  - testing-20261101T143251-jay-flowers
  - shell-quoting-20261101T143233-jay-flowers
  - task-authoring-20261028T015633-jay-flowers
  - test-architecture-20261031T234627-jay-flowers
  - test-tooling-20261031T234611-jay-flowers
---

# testing

## Make executable test doubles discoverable

In Go, `os.WriteFile(path, data, 0o755)` does not guarantee an executable fixture: the process umask can strip the execute bits [testing-20261101T143234-jay-flowers, testing-20261101T143247-jay-flowers]. Because `exec.LookPath` silently skips non-executable files, a negative assertion that a poison binary never runs can pass without exercising the guard that should reject it [testing-20261101T143234-jay-flowers, testing-20261101T143247-jay-flowers].

Follow `os.WriteFile` with an explicit `os.Chmod(path, 0o755)` for every executable test fixture, and comment that the permission change prevents a vacuous pass [testing-20261101T143234-jay-flowers, testing-20261101T143247-jay-flowers]. Vibe-check PR #75 applied this pattern in `cli_ripwire_test.go` and `runner_test.go` [testing-20261101T143247-jay-flowers].

## Check that every expected map key was matched

When comparing per-item values with an expectation map, check `len(got) == len(want)` and track which expected keys were matched, then assert that none remain unmatched [testing-20261101T143248-jay-flowers]. Equal counts alone do not catch a misspelled or stale key: a missing lookup returns the zero value, which can match a legitimate zero result [testing-20261101T143248-jay-flowers]. In vibe-check PR #75, the `wantLines` assertions in `assembly_test.go` needed this check because the TypeScript root module legitimately has `totalLines` of zero [testing-20261101T143248-jay-flowers].

## Quote generated shell wrappers for POSIX sh

Do not use `fmt` with `%q` to embed filesystem paths in generated POSIX shell wrappers: it emits double quotes, inside which the shell still interprets dollar signs and backticks [testing-20261101T143251-jay-flowers]. Instead, enclose each value in POSIX single quotes and escape embedded single quotes with `'\''` [testing-20261101T143251-jay-flowers].

An adversarial checkout path or `TMPDIR` value can cause arbitrary command execution when a double-quoted wrapper runs [shell-quoting-20261101T143233-jay-flowers]. Use a named helper such as `shellSingleQuote` to make the quoting rule explicit and easy to review [shell-quoting-20261101T143233-jay-flowers]. Before writing a helper that embeds a filesystem path in a shell script, search the package for an existing quoting helper and reuse it [test-architecture-20261031T234627-jay-flowers]. Keep copies local to their test packages until a third consumer needs the helper, then move it into a shared test-support package [shell-quoting-20261101T143233-jay-flowers].

Give the quoting helper a dedicated table test covering a single quote, a dollar sign, a backtick, and an empty string, since ordinary temporary paths do not exercise those cases [testing-20261101T143251-jay-flowers]. Test each duplicated copy independently because helpers in `_test.go` files are not importable across packages [testing-20261101T143251-jay-flowers].

When review feedback hardens quoting or executable permissions, check every shell-script generator in the changeset, not just the helper named in the feedback [test-tooling-20261031T234611-jay-flowers]. In vibe-check PR #75, the review fixes hardened the wrapper in `cmd/vibe-check/cli_ripwire_test.go`, but the same changeset added `installFloodScript` in `internal/ripwireadapter/runner_test.go`, which embedded a temporary blob path in double quotes instead of using the `shellSingleQuote` helper already in that package’s `fake_ripwire_test.go` [shell-quoting-20261101T143233-jay-flowers, test-architecture-20261031T234627-jay-flowers, test-tooling-20261031T234611-jay-flowers]. More generally, when a fix names a class of hazards such as quoting, permissions, or bounds, search the diff for other instances before closing the review item [test-tooling-20261031T234611-jay-flowers].

## Make verification steps runnable across platforms

A Task Verify clause pinned to a `linux/amd64` CI runner cannot run unchanged on macOS: Linux ELF binaries fail with an exec-format error, and macOS does not ship GNU `sha256sum` by default [task-authoring-20261028T015633-jay-flowers]. Document how to run the exact sequence in a Linux container or how to substitute the platform-matched release archive for a local smoke test [task-authoring-20261028T015633-jay-flowers]. On macOS, select the exact archive’s line from `checksums.txt` and pipe it to `shasum -a 256 --check` [task-authoring-20261028T015633-jay-flowers].

The Verify clause for vibe-check’s `opsx/reusable-structural-gate` task 1.2 assumed `linux_amd64`; substituting the `darwin` archive and `shasum -a 256` let the local dry run verify URL resolution, checksum-line format, and fail-closed behavior when `grep` found no match [task-authoring-20261028T015633-jay-flowers].
