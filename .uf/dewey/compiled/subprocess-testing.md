---
topic: subprocess-testing
tier: draft
compiled_at: 2026-12-15T12:33:19Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - subprocess-testing-20261031T020450-jay-flowers
  - subprocess-testing-20261031T193045-jay-flowers
  - subprocess-testing-20261031T220408-jay-flowers
  - subprocess-testing-20261031T220410-jay-flowers
  - subprocess-testing-20261031T220417-jay-flowers
  - subprocess-testing-20261031T220419-jay-flowers
  - subprocess-testing-20261031T220425-jay-flowers
---

# subprocess-testing

## Test doubles under environment sanitization

When production code allowlists subprocess environment variables, test controls such as `FAKE_RIPWIRE_RECORDINGS` can be stripped before the double starts; for example, `metrics.SanitizeEnvironment` allows only `PATH`, `HOME`, and `LANG` [subprocess-testing-20261031T020450-jay-flowers].

Write a wrapper script into `t.TempDir()` and prepend that directory to `PATH` in the execution environment so the runner finds the wrapper instead of the real command [subprocess-testing-20261031T020450-jay-flowers]. Embed the control values in the wrapper and have it export them before using `exec` to launch the test double, so the controls are set after sanitization without loosening the production allowlist [subprocess-testing-20261031T020450-jay-flowers, subprocess-testing-20261031T220417-jay-flowers].

## Installing shell wrappers and probes

Do not use Go’s `%q` to interpolate paths or values into `#!/bin/sh` scripts: its double-quoted strings still allow POSIX `sh` to expand dollar expressions and backticks, so a checkout path or `TMPDIR` containing those characters can silently change the script’s meaning [subprocess-testing-20261031T193045-jay-flowers]. Use POSIX single-quote escaping instead: replace each `'` with `'\''`, then wrap the result in single quotes, as `shellSingleQuote` does in `internal/ripwireadapter/fake_ripwire_test.go` [subprocess-testing-20261031T193045-jay-flowers]. Explicitly call `os.Chmod` with `0o755` after writing the script, because the process umask can mask the mode passed to `os.WriteFile` [subprocess-testing-20261031T193045-jay-flowers].

## Bounded stdout and stderr

A shared bounded reader does not make a single-stream test sufficient: that test exercises the helper but does not verify the other pipe’s reader, oversized flag, or error-label selection [subprocess-testing-20261031T220417-jay-flowers, subprocess-testing-20261031T220425-jay-flowers]. In vibe-check PR #75, `TestRunner_OversizedOutput` lowered `maxOutputBytes` to 8 bytes but invoked a stdout-only `--version` replay, leaving the stderr path untested [subprocess-testing-20261031T220410-jay-flowers, subprocess-testing-20261031T220419-jay-flowers]. If the limit is an unexported field with no setter, put the reduced-limit tests in the runner’s package; CLI or other external tests cannot lower it [subprocess-testing-20261031T220410-jay-flowers].

- Table-drive one case per bounded stream, keeping the other stream silent or at or below the limit so each case isolates the offending stream [subprocess-testing-20261031T220408-jay-flowers, subprocess-testing-20261031T220425-jay-flowers].
- For the flood cases, write beyond both the configured limit and the OS pipe buffer so the tests exercise concurrent draining and process termination, not just oversized-flag propagation [subprocess-testing-20261031T220425-jay-flowers].
- Use a small inline probe installed through `installProbeScript` rather than extending the committed fake when all the test needs is output on a particular stream [subprocess-testing-20261031T220408-jay-flowers, subprocess-testing-20261031T220410-jay-flowers]. To test error precedence, an existing fail-closed fake whose short stderr message exceeds a reduced limit can also verify that oversize takes precedence over exit status [subprocess-testing-20261031T220408-jay-flowers].
- In every case, assert that `errors.Is` matches `errOutputOversized`, that the returned output is nil, and that the error identifies the correct stream and limit [subprocess-testing-20261031T220408-jay-flowers, subprocess-testing-20261031T220425-jay-flowers]. Match a phrase such as `more than N bytes of stdout` or `more than N bytes of stderr`; a bare digit can match a temporary path, and checking the label on only one case does not verify both branches [subprocess-testing-20261031T220408-jay-flowers, subprocess-testing-20261031T220410-jay-flowers].

Keep the type, field, constant, and run-contract GoDoc consistent about which streams are bounded; in PR #75, the type doc correctly named both streams while other comments described a stdout-only limit [subprocess-testing-20261031T220410-jay-flowers].
