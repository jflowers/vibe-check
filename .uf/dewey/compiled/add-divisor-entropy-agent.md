---
topic: add-divisor-entropy-agent
tier: draft
compiled_at: 2026-12-15T12:23:15Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - add-divisor-entropy-agent-20260901T023412-jay-flowers
  - add-divisor-entropy-agent-20260901T023423-jay-flowers
  - add-divisor-entropy-agent-20260901T023437-jay-flowers
---

# add-divisor-entropy-agent

## Verify delegated work before continuing

During the 2026-08-31 divisor-entropy implementation on the `add-divisor-entropy-agent` branch of `vibe-check`, an autonomous `/uf.unleash` run reported the `cobalt-crush-dev` task as completed even though it returned an empty result and did not create `internal/scaffold/scaffold.go` [add-divisor-entropy-agent-20260901T023412-jay-flowers]. The `gaze-reporter` review was later cancelled under context pressure [add-divisor-entropy-agent-20260901T023412-jay-flowers].

After a delegation reports completion, immediately read the expected output file or check `git status` instead of assuming the artifact exists [add-divisor-entropy-agent-20260901T023412-jay-flowers]. If implementation or review did not happen, doing it yourself is a sanctioned fallback; in a long autonomous pipeline, checking early keeps a silent no-op from surfacing several steps later as a broken build gate [add-divisor-entropy-agent-20260901T023412-jay-flowers].

## Keep CLI logic testable outside Cobra

The `analyze`, `diff`, and `init` subcommands put their logic in `RunXxx(ctx context.Context, opts XxxOptions) (*XxxResult, error)`: validate flags, call the domain layer, map exit codes, and check `ctx.Err()` before a single buffered stdout write so cancellation does not emit partial output [add-divisor-entropy-agent-20260901T023423-jay-flowers]. The exit-code mapping is `0` for success, `1` for an `analyze` policy violation, and `2` for a tool or I/O failure [add-divisor-entropy-agent-20260901T023423-jay-flowers].

Cobra’s `RunE` is a thin wrapper that wires `cmd.OutOrStdout()` and `cmd.ErrOrStderr()`, binds flags, sets up `signal.NotifyContext(SIGINT/SIGTERM)`, and returns `exitCodeError{code,err}` for `main()` to translate into the process exit code [add-divisor-entropy-agent-20260901T023423-jay-flowers]. An unexported `writeFile func(path string, data []byte, perm fs.FileMode) error` field on the options struct defaults to `os.WriteFile` when nil, letting tests trigger exit code `2` deterministically without relying on root privileges or a read-only filesystem [add-divisor-entropy-agent-20260901T023423-jay-flowers].

`init` reuses `diff`’s `writeListSection` helper [add-divisor-entropy-agent-20260901T023423-jay-flowers]. `embed.go` follows `metrics/schema.go`’s pattern of a `//go:embed` variable with an exported accessor so staticcheck’s unused check passes [add-divisor-entropy-agent-20260901T023423-jay-flowers].

## Compare base-to-PR entropy with explicit verdict rules

The entropy engine in `metrics/delta.go` and `metrics/verdict.go` uses `ComputeDelta` to match modules by `Module.Path` and identify cycles by their sorted member sets, so rotating a cycle does not change its identity [add-divisor-entropy-agent-20260901T023437-jay-flowers]. `DecideVerdict` rounds floats to four decimal places, with ties rounded away from zero, using `math.Round(x*1e4)/1e4` [add-divisor-entropy-agent-20260901T023437-jay-flowers].

For reliable inputs, `DecideVerdict` returns `REQUEST_CHANGES` for ΔInstability ≥ 0.15, ΔDistance ≥ 0.20, ΔLCOM ≥ 2, or any new circular dependency [add-divisor-entropy-agent-20260901T023437-jay-flowers]. Smaller non-zero regressions receive `COMMENT`, while improving or stable results receive `APPROVE` [add-divisor-entropy-agent-20260901T023437-jay-flowers]. These gates are inclusive, unlike `analyze` threshold checks, which use strict `>` comparisons [add-divisor-entropy-agent-20260901T023437-jay-flowers]. A nil graph, a `Status` other than `complete`, or a load-error warning from a partial build forces `COMMENT` so unreliable input cannot produce a false `APPROVE` [add-divisor-entropy-agent-20260901T023437-jay-flowers].

## Scaffold embedded assets without following symlinks

In `internal/scaffold/scaffold.go`, `Run` delegates to the unexported `run(assets fs.FS, opts)` so tests can supply `fstest.MapFS` to verify output order [add-divisor-entropy-agent-20260901T023437-jay-flowers]. The writer validates the target with `metrics.ValidateProjectPath`, walks to the deepest existing ancestor using `Lstat` to reject symlink or non-directory components, and checks containment with `filepath.EvalSymlinks` and `filepath.Rel` to reject `..` escapes [add-divisor-entropy-agent-20260901T023437-jay-flowers].

The writer uses mode `0o755` for directories and `0o644` for files, and normalizes the file mode on forced overwrites with `O_TRUNC` and `Chmod` [add-divisor-entropy-agent-20260901T023437-jay-flowers]. The `Result` slices contain asset basenames in stable sorted order [add-divisor-entropy-agent-20260901T023437-jay-flowers]. Running `go run ./cmd/vibe-check init .` regenerates `.opencode/agents/divisor-entropy.md` byte-for-byte from the embedded source of truth, keeping the deployed Review Council agent in sync with the embedded asset [add-divisor-entropy-agent-20260901T023437-jay-flowers].
