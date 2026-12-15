---
topic: test-doubles
tier: draft
compiled_at: 2026-12-15T12:33:42Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - test-doubles-20261031T020503-jay-flowers
  - test-doubles-20261031T205120-jay-flowers
  - test-doubles-20261101T143245-jay-flowers
---

# test-doubles

## Hermetic subprocess doubles

When a production runner sanitizes the subprocess environment, put executable wrappers on `PATH` that set and export the fake’s control variables instead of passing those variables through the runner [test-doubles-20261031T020503-jay-flowers]. Quote values embedded in shell wrappers with a POSIX single-quote helper, not `fmt %q`: its double quotes let `sh` expand dollar signs and backticks in adversarial checkout or `TMPDIR` paths [test-doubles-20261101T143245-jay-flowers].

In vibe-check’s `internal/ripwireadapter/fake_ripwire_test.go`, test wrappers export `FAKE_RIPWIRE_RECORDINGS` and `FAKE_RIPWIRE_VARIANT` themselves because the production runner passes only `PATH`, `HOME`, and `LANG` [test-doubles-20261031T020503-jay-flowers]. The fake reads its own control variables, replays recorded golden output selected by flag, and fails closed when `FAKE_RIPWIRE_RECORDINGS` is unset [test-doubles-20261031T020503-jay-flowers]. Production code never names the fake, `version_test.go` asserts that `FAKE_RIPWIRE_*` variables do not pass through the runner, and CI exercises the full subprocess path without the real binary [test-doubles-20261031T020503-jay-flowers].

## Keep PATH-installed doubles executable

A restrictive umask such as `0177` can strip the execute bits from a file created with `os.WriteFile` and mode `0o755`, causing `exec.LookPath` to silently skip the double [test-doubles-20261031T205120-jay-flowers, test-doubles-20261101T143245-jay-flowers]. A negative assertion such as “the poison double was never invoked” then passes without proving anything, while a test that expects the double to run fails loudly because the binary appears absent, for example with `ErrRipwireAbsent` [test-doubles-20261031T205120-jay-flowers, test-doubles-20261101T143245-jay-flowers].

Follow every `os.WriteFile` that installs an executable test double with an explicit `os.Chmod(path, 0o755)` so its executable mode does not depend on the umask [test-doubles-20261101T143245-jay-flowers]. In vibe-check PR #75, this pattern applies to `installPoisonRipwire` and `installFakeRipwireWrapper` in `cmd/vibe-check/cli_ripwire_test.go` and `installFloodScript` in `internal/ripwireadapter/runner_test.go` [test-doubles-20261101T143245-jay-flowers]. The in-package `internal/ripwireadapter` harness already sets the mode explicitly and documents the umask rationale [test-doubles-20261031T205120-jay-flowers].
