---
topic: subprocess-testing
tier: draft
compiled_at: 2026-12-28T00:31:22Z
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
  - hang-regression-20261126T210949-jay-flowers
  - opsxarchitectural-drift-tracking-20261005T165458-jay-flowers
  - os-exec-20261126T210947-jay-flowers
  - output-bounding-20261031T210653-jay-flowers
  - security-20261031T210650-jay-flowers
  - subprocess-testing-20261126T203157-jay-flowers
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

## Suppressing stderr

Use `cmd.Stderr = io.Discard` when you want to make suppression explicit, as in the Git metadata helper that should stay quiet outside a repository [opsxarchitectural-drift-tracking-20261005T165458-jay-flowers]. In Go’s os/exec API, nil stderr also suppresses output by connecting it to the null device; inheriting the parent’s stderr requires assigning it explicitly.

## Bounded error previews

Keep the defense against untrusted subprocess output in one helper per package as soon as a second call site needs it [output-bounding-20261031T210653-jay-flowers, security-20261031T210650-jay-flowers]. In vibe-check PR #75, `previewVersionOutput` capped its preview at 120 bytes and used `strings.TrimSpace`, while `previewBytes` capped its preview at 512 bytes without trimming; only the version helper documented the flood-protection rationale [output-bounding-20261031T210653-jay-flowers]. The cross-binary precedent of deferring extraction until a third binary, tracked in issue #73, does not apply to two call sites in the same package [output-bounding-20261031T210653-jay-flowers].

Give the shared helper an explicit limit, document the reason for any deliberately different limits, and put the trim policy and security rationale in the helper’s GoDoc [output-bounding-20261031T210653-jay-flowers, security-20261031T210650-jay-flowers]. With one implementation, changes such as rune-aware truncation, control-character handling, or trimming before applying the bound reach both call sites [security-20261031T210650-jay-flowers]. Test the helper directly with table cases for the cap, trimming, truncation, ellipsis, and empty fallback; indirect error substring checks with short inputs do not exercise the bound [output-bounding-20261031T210653-jay-flowers, security-20261031T210650-jay-flowers].

## Bounding subprocess waits

Draining `cmd.StdoutPipe` and `cmd.StderrPipe` to EOF before calling `cmd.Wait` can hang if a grandchild inherits the pipes: killing the direct child on oversize or context cancellation does not close the grandchild’s copies (golang/go#23019) [os-exec-20261126T210947-jay-flowers]. Use `cmd.WaitDelay` with non-`*os.File` writers on `cmd.Stdout` and `cmd.Stderr` so os/exec manages the copy loops and closes abandoned pipes when the delay expires after process exit or context cancellation [os-exec-20261126T210947-jay-flowers]. Have each bounded writer return an error when output crosses its capture limit so os/exec closes that stream immediately and a grandchild still writing to it gets EPIPE [os-exec-20261126T210947-jay-flowers].

After `Wait` returns, check the context error first, then oversize, then `exec.ErrWaitDelay`, then exit status [os-exec-20261126T210947-jay-flowers, hang-regression-20261126T210949-jay-flowers]. Treat `exec.ErrWaitDelay` as a hard error even if the direct child exited successfully, because the capture may be incomplete [os-exec-20261126T210947-jay-flowers]. Set the default delay in the runner constructor and apply the same default at the use site when the field is zero, so struct literals cannot silently disable the bound [os-exec-20261126T210947-jay-flowers].

## Regression-testing inherited-pipe hangs

Make the hang deterministic: have a shell probe background a pipe-holding grandchild with `sleep 60 &`, write its PID to a file before flooding or triggering another failure, and then wait or exit as the case requires [hang-regression-20261126T210949-jay-flowers, subprocess-testing-20261126T203157-jay-flowers]. Killing the direct subprocess then leaves the grandchild holding the pipe open, and the recorded PID lets the test kill the grandchild in `t.Cleanup` even if the direct subprocess is killed during the flood [hang-regression-20261126T210949-jay-flowers, subprocess-testing-20261126T203157-jay-flowers]. In vibe-check PR #113, a 1 MiB flood removed the pre-fix timing dependency on whether the output fit into the 64 KiB pipe buffer before the kill [subprocess-testing-20261126T203157-jay-flowers].

Wrap every runner call in a helper that runs it in a goroutine and selects between its result and `time.After(runDeadline)`, failing the named test well before the package timeout if the call hangs [hang-regression-20261126T210949-jay-flowers, subprocess-testing-20261126T203157-jay-flowers]. Keep the expected return bound separate from the hang deadline: PR #113 used a test-only wait delay of about 200ms, a slack return bound of 5s, and a 20s hang deadline [subprocess-testing-20261126T203157-jay-flowers]. For the zero-field fallback case, assert that the elapsed time is at least the default delay so the test checks that the fallback actually took effect [subprocess-testing-20261126T203157-jay-flowers].

Test error precedence with co-occurring failures, including cancellation plus oversize and oversize plus abandoned pipes [subprocess-testing-20261126T203157-jay-flowers]. For cancellation plus oversize, trigger cancellation at a fixed interval after the PID file appears and place that interval well inside the wait-delay window so the context error is visible when the runner classifies the result after `Wait` [hang-regression-20261126T210949-jay-flowers, subprocess-testing-20261126T203157-jay-flowers]. Document the scheduling assumption: even with a trigger at +300ms and a 2s window, scheduler starvation can delay cancellation until after the window closes and change the observed error class [subprocess-testing-20261126T203157-jay-flowers].
