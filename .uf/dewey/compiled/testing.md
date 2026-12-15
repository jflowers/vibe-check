---
topic: testing
tier: draft
compiled_at: 2026-12-15T12:34:27Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - testing-20261101T143234-jay-flowers
  - testing-20261101T143247-jay-flowers
  - testing-20261101T143248-jay-flowers
  - testing-20261101T143251-jay-flowers
---

# testing

## Make executable test doubles discoverable

In Go, `os.WriteFile(path, data, 0o755)` does not guarantee an executable fixture: the process umask can strip the execute bits [testing-20261101T143234-jay-flowers, testing-20261101T143247-jay-flowers]. Because `exec.LookPath` silently skips non-executable files, a negative assertion that a poison binary never runs can pass without exercising the guard that should reject it [testing-20261101T143234-jay-flowers, testing-20261101T143247-jay-flowers].

Follow `os.WriteFile` with an explicit `os.Chmod(path, 0o755)` for every executable test fixture, and comment that the permission change prevents a vacuous pass [testing-20261101T143234-jay-flowers, testing-20261101T143247-jay-flowers]. Vibe-check PR #75 applied this pattern in `cli_ripwire_test.go` and `runner_test.go` [testing-20261101T143247-jay-flowers].

## Check that every expected map key was matched

When comparing per-item values with an expectation map, check `len(got) == len(want)` and track which expected keys were matched, then assert that none remain unmatched [testing-20261101T143248-jay-flowers]. Equal counts alone do not catch a misspelled or stale key: a missing lookup returns the zero value, which can match a legitimate zero result [testing-20261101T143248-jay-flowers]. In vibe-check PR #75, the `wantLines` assertions in `assembly_test.go` needed this check because the TypeScript root module legitimately has `totalLines` of zero [testing-20261101T143248-jay-flowers].

## Quote generated shell wrappers for POSIX sh

Do not use `fmt` with `%q` to embed filesystem paths in generated POSIX shell wrappers: it emits double quotes, inside which the shell still interprets dollar signs and backticks [testing-20261101T143251-jay-flowers]. Instead, enclose each value in POSIX single quotes and escape embedded single quotes with `'\''` [testing-20261101T143251-jay-flowers].

Give the quoting helper a dedicated table test covering a single quote, a dollar sign, a backtick, and an empty string, since ordinary temporary paths do not exercise those cases [testing-20261101T143251-jay-flowers]. Test each duplicated copy independently because helpers in `_test.go` files are not importable across packages [testing-20261101T143251-jay-flowers].
