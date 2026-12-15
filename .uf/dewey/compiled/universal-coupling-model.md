---
topic: universal-coupling-model
tier: draft
compiled_at: 2026-12-15T12:34:42Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - universal-coupling-model-20260829T005320-jay-flowers
  - universal-coupling-model-20260829T005332-jay-flowers
  - universal-coupling-model-20260829T005336-jay-flowers
  - universal-coupling-model-20260829T005344-jay-flowers
---

# universal-coupling-model

## Model and adapter architecture

The universal coupling model in vibe-check uses two layers: Layer 1 defines the universal metrics model, and Layer 2 supplies language adapters. [universal-coupling-model-20260829T005320-jay-flowers]
Keep the model in a flat `metrics` package rather than under `internal/`, because the model itself is the public API. [universal-coupling-model-20260829T005320-jay-flowers]
Use `Module` as the universal unit of analysis and describe it in language-neutral terms. [universal-coupling-model-20260829T005320-jay-flowers]
Use named metric types such as `Instability` with underlying type `float64`, and document each metric’s range and measurement citations in GoDoc. [universal-coupling-model-20260829T005320-jay-flowers]

External adapters use JSON-RPC 2.0 over stdin/stdout with newline-delimited framing. [universal-coupling-model-20260829T005320-jay-flowers]
Configure `ExternalAdapter` through functional options such as `WithAnalyzeTimeout` and `WithMaxResponseSize` so configuration can grow without breaking the constructor signature. [universal-coupling-model-20260829T005320-jay-flowers]
Document this as a custom rule because it departs from the AP-001 `Options` struct convention. [universal-coupling-model-20260829T005320-jay-flowers]

## Metric definitions and specification review

Zone classification thresholds are part of the model, not configuration: the design non-goal was revised to align with the thresholds already defined in the metrics-schema spec. [universal-coupling-model-20260829T005344-jay-flowers]
When a design non-goal contradicts a specification requirement, check whether the non-goal needs refinement before changing the requirement. [universal-coupling-model-20260829T005344-jay-flowers]
Always name the exact metric variant and cite its measurement model, as the project constitution requires. [universal-coupling-model-20260829T005344-jay-flowers]
For cohesion, the model uses LCOM4 (Hitz and Montazeri, 1995) for its connected-component semantics. [universal-coupling-model-20260829T005344-jay-flowers]

## Subprocess tests and constructor coverage

Test subprocess communication with the standard-library-compatible `TestHelperProcess` pattern: relaunch the test binary via `os.Args[0]` and use `GO_WANT_HELPER_PROCESS` to activate the helper instead of building a separate test binary. [universal-coupling-model-20260829T005332-jay-flowers]
Declare the helper’s parameter as `_ *testing.T` because it serves as a subprocess entry point rather than a regular test. [universal-coupling-model-20260829T005332-jay-flowers]
Do not combine `t.Setenv` with `t.Parallel`; Go 1.17+ enforces that restriction. [universal-coupling-model-20260829T005332-jay-flowers]
The stderr capture buffer, `limitedBuffer`, must report the full write length even on internal errors to avoid breaking the subprocess pipe. [universal-coupling-model-20260829T005332-jay-flowers]

Gaze can report 0% contract coverage for constructors such as `NewExternalAdapter` and `NewRegistry` when tests call them without directly asserting on their return values. [universal-coupling-model-20260829T005332-jay-flowers]
Close that gap with explicit non-nil checks and assertions on default values. [universal-coupling-model-20260829T005332-jay-flowers]

## Lint configuration and validator complexity

For golangci-lint v2, put `version: "2"` at the top level of `.golangci.yml` and list `gofmt` and `goimports` under `formatters.enable`, not `linters.enable`. [universal-coupling-model-20260829T005336-jay-flowers]
Do not list `gosimple` separately: v2 merged it into `staticcheck`, and a separate entry causes an error. [universal-coupling-model-20260829T005336-jay-flowers]

The hand-written JSON schema validator in `metrics/validate.go` avoids external dependencies; use helpers such as `validateModule` and `validateWarning` to keep the main `Validate` function simple. [universal-coupling-model-20260829T005336-jay-flowers]
Gaze flagged `Validate` at complexity 16, making it the codebase’s only Q4 Dangerous function. [universal-coupling-model-20260829T005336-jay-flowers]
