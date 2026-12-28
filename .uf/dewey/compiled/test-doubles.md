---
topic: test-doubles
tier: draft
compiled_at: 2026-12-28T00:31:58Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - test-doubles-20261031T020503-jay-flowers
  - test-doubles-20261031T205120-jay-flowers
  - test-doubles-20261101T143245-jay-flowers
  - hermetic-testing-20261031T020454-jay-flowers
  - test-architecture-20261031T193049-jay-flowers
  - test-infrastructure-20261031T193100-jay-flowers
---

# test-doubles

## Hermetic subprocess doubles

When a production runner sanitizes the subprocess environment, put executable wrappers on `PATH` that set and export the fake’s control variables instead of passing those variables through the runner [test-doubles-20261031T020503-jay-flowers]. Quote values embedded in shell wrappers with a POSIX single-quote helper, not `fmt %q`: its double quotes let `sh` expand dollar signs and backticks in adversarial checkout or `TMPDIR` paths [test-doubles-20261101T143245-jay-flowers].

With `metrics.SanitizeEnvironment`, passing test controls through `cmd.Env` does not work; have the wrapper set the `FAKE_*` variables and then `exec` the committed fake binary, so the controls belong to the installed double rather than the parent process [hermetic-testing-20261031T020454-jay-flowers].

In vibe-check’s `internal/ripwireadapter/fake_ripwire_test.go`, test wrappers export `FAKE_RIPWIRE_RECORDINGS` and `FAKE_RIPWIRE_VARIANT` themselves because the production runner passes only `PATH`, `HOME`, and `LANG` [test-doubles-20261031T020503-jay-flowers]. The fake reads its own control variables, replays recorded golden output selected by flag, and fails closed when `FAKE_RIPWIRE_RECORDINGS` is unset [test-doubles-20261031T020503-jay-flowers]. Production code never names the fake, `version_test.go` asserts that `FAKE_RIPWIRE_*` variables do not pass through the runner, and CI exercises the full subprocess path without the real binary [test-doubles-20261031T020503-jay-flowers].

Go’s `fmt %q` produces Go string literals, not POSIX shell literals, so interpolating a recordings path that way can corrupt the path or allow command substitution [test-infrastructure-20261031T193100-jay-flowers]. Use `shellSingleQuote` from the `internal/ripwireadapter` harness as the model: replace each `'` with `'\''`, then wrap the result in single quotes [test-infrastructure-20261031T193100-jay-flowers].

## Share wrapper code across test packages

The two copies of `installFakeRipwireWrapper` in `cmd/vibe-check/cli_ripwire_test.go` and `internal/ripwireadapter/fake_ripwire_test.go` diverged in both signature and shell quoting [test-architecture-20261031T193049-jay-flowers]. PR #75 review caught the CLI copy using `%q` instead of the adapter harness’s single-quote helper [test-infrastructure-20261031T193100-jay-flowers]. Extract the harness into an ordinary `internal` test-support package that test files can import, or at least share the shell-quoting helper so fixes reach both wrappers [test-architecture-20261031T193049-jay-flowers].

## Keep PATH-installed doubles executable

A restrictive umask such as `0177` can strip the execute bits from a file created with `os.WriteFile` and mode `0o755`, causing `exec.LookPath` to silently skip the double [test-doubles-20261031T205120-jay-flowers, test-doubles-20261101T143245-jay-flowers]. A negative assertion such as “the poison double was never invoked” then passes without proving anything, while a test that expects the double to run fails loudly because the binary appears absent, for example with `ErrRipwireAbsent` [test-doubles-20261031T205120-jay-flowers, test-doubles-20261101T143245-jay-flowers].

Follow every `os.WriteFile` that installs an executable test double with an explicit `os.Chmod(path, 0o755)` so its executable mode does not depend on the umask [test-doubles-20261101T143245-jay-flowers]. In vibe-check PR #75, this pattern applies to `installPoisonRipwire` and `installFakeRipwireWrapper` in `cmd/vibe-check/cli_ripwire_test.go` and `installFloodScript` in `internal/ripwireadapter/runner_test.go` [test-doubles-20261101T143245-jay-flowers]. The in-package `internal/ripwireadapter` harness already sets the mode explicitly and documents the umask rationale [test-doubles-20261031T205120-jay-flowers].
