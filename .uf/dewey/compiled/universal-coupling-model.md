---
topic: universal-coupling-model
tier: draft
compiled_at: 2026-12-28T00:33:04Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - universal-coupling-model-20260829T005320-jay-flowers
  - universal-coupling-model-20260829T005332-jay-flowers
  - universal-coupling-model-20260829T005336-jay-flowers
  - universal-coupling-model-20260829T005344-jay-flowers
  - coverage-gates-20261030T173304-jay-flowers
  - safety-net-design-20261101T001911-jay-flowers
  - security-review-20261031T200941-jay-flowers
  - test-coverage-20261029T155421-jay-flowers
  - test-coverage-20261031T193058-jay-flowers
  - vibe-check-adapters-20261030T200452-jay-flowers
  - zero-waste-20261101T155332-jay-flowers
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

The CLI does not validate project paths centrally; each adapter owns that check. [vibe-check-adapters-20261030T200452-jay-flowers]
The Go adapter calls `metrics.ValidateProjectPath` on the user-supplied path at the start of analysis, uses `metrics.SanitizeEnvironment` for subprocess environments, and bounds output capture. [vibe-check-adapters-20261030T200452-jay-flowers]
Specs for new `metrics.Adapter` implementations that claim Go adapter parity must enumerate all three controls in both requirements and tasks; listing path validation only in a constitution-alignment table leaves the claim unverifiable. [vibe-check-adapters-20261030T200452-jay-flowers]

## Metric definitions and specification review

Zone classification thresholds are part of the model, not configuration: the design non-goal was revised to align with the thresholds already defined in the metrics-schema spec. [universal-coupling-model-20260829T005344-jay-flowers]
When a design non-goal contradicts a specification requirement, check whether the non-goal needs refinement before changing the requirement. [universal-coupling-model-20260829T005344-jay-flowers]
Always name the exact metric variant and cite its measurement model, as the project constitution requires. [universal-coupling-model-20260829T005344-jay-flowers]
For cohesion, the model uses LCOM4 (Hitz and Montazeri, 1995) for its connected-component semantics. [universal-coupling-model-20260829T005344-jay-flowers]

## Adapter safety nets and production wiring

When a guard detects that a tool produced nothing over a real corpus, get evidence of that corpus from a channel the guarded tool does not control. [safety-net-design-20261101T001911-jay-flowers]
In ripwire adapter PR #75, production assembly originally passed `len(ccFiles)` to the zero-coupling guard, even though the guard’s GoDoc named `countSourceFiles` as the supplier and claimed that nothing called the guard yet. [security-review-20261031T200941-jay-flowers]
That post-prune `cc.json` census included configuration files and excluded denylist-pruned trees, so it measured a different corpus and could silently disengage the guard when the crawl indexed nothing. [security-review-20261031T200941-jay-flowers, safety-net-design-20261101T001911-jay-flowers]
The fix wired the guard to `countSourceFiles`, the adapter’s independent recursive filesystem walk over the crawl root. [safety-net-design-20261101T001911-jay-flowers]
The walk deliberately ignores the crawl denylist, so source files under `build/` and `vendor/` still count; its GoDoc explains that overcounting can only make this warning-only safety net fire more often. [safety-net-design-20261101T001911-jay-flowers]

Audit controls at their production call sites: search for callers of every helper named in the control’s GoDoc and compare the inputs actually passed with the documented inputs. [security-review-20261031T200941-jay-flowers]
A dead helper next to a live control is a review clue, especially when the substituted input changes which failures the control can detect. [security-review-20261031T200941-jay-flowers]
In the original ripwire wiring, predicate decision-table tests and standalone census tests still passed when the warning append was deleted because no test drove `Analyze` on a zero-edge corpus. [test-coverage-20261031T193058-jay-flowers]
For each MUST-level guard, add an integration test that creates the firing condition through the public entry point and asserts both the warning code and partial status in the resulting graph. [test-coverage-20261031T193058-jay-flowers]
If the documented supplier is unused, wire it into production or remove it and its standalone tests, and make the documentation match the actual wiring. [test-coverage-20261031T193058-jay-flowers, security-review-20261031T200941-jay-flowers]

## Subprocess tests and constructor coverage

Test subprocess communication with the standard-library-compatible `TestHelperProcess` pattern: relaunch the test binary via `os.Args[0]` and use `GO_WANT_HELPER_PROCESS` to activate the helper instead of building a separate test binary. [universal-coupling-model-20260829T005332-jay-flowers]
Declare the helper’s parameter as `_ *testing.T` because it serves as a subprocess entry point rather than a regular test. [universal-coupling-model-20260829T005332-jay-flowers]
Do not combine `t.Setenv` with `t.Parallel`; Go 1.17+ enforces that restriction. [universal-coupling-model-20260829T005332-jay-flowers]
The stderr capture buffer, `limitedBuffer`, must report the full write length even on internal errors to avoid breaking the subprocess pipe. [universal-coupling-model-20260829T005332-jay-flowers]

Gaze can report 0% contract coverage for constructors such as `NewExternalAdapter` and `NewRegistry` when tests call them without directly asserting on their return values. [universal-coupling-model-20260829T005332-jay-flowers]
Close that gap with explicit non-nil checks and assertions on default values. [universal-coupling-model-20260829T005332-jay-flowers]

## Fix-round test coverage and review

When a fix adds defensive early returns to parallel code paths, enumerate every new guard and compare that list with the added fixtures before closing the round. [test-coverage-20261029T155421-jay-flowers]
In the init UF-registration change, `spliceCapabilities` and `spliceMatrix` both gained missing-section and inline-value guards, but only the capabilities path got fixtures, leaving the matrix’s missing `advisor:` section and inline advisor value untested even though the spec explicitly names the missing-section case. [test-coverage-20261029T155421-jay-flowers]
Use the changed code rather than the fix walkthrough as the coverage checklist, because walkthrough examples may not exercise every touched path. [test-coverage-20261029T155421-jay-flowers]

For a test-only review-council fix, trace each expected value to the current implementation rather than to behavior the spec merely calls for. [zero-waste-20261101T155332-jay-flowers]
Assertions that match real code paths complete coverage under the governing change’s test strategy even when the PR branch is named for a different stacked change; assertions for behavior the implementation does not have are orphaned tests. [zero-waste-20261101T155332-jay-flowers]
Check that the imports needed by appended tests already exist, that coverage floors are unchanged, and that review-phase fixes leave `tasks.md` untouched. [zero-waste-20261101T155332-jay-flowers]
In PR #75 fix commit `78ac86c`, the scaffold edge-case tests were verified against `lines.go`, `splice.go`, `register.go`, and `scaffold.go`. [zero-waste-20261101T155332-jay-flowers]

## Tighten-only coverage gates

In `internal/coverratchet`, reject floors outside `(0, 100]` or with more than one decimal place as malformed input (exit 2), because a zero floor silently disables the gate for that package. [coverage-gates-20261030T173304-jay-flowers]
Fail the gate if any baseline entry has no measurement, so a narrowed or empty coverage profile cannot pass vacuously and the baseline must match the module’s coverable packages. [coverage-gates-20261030T173304-jay-flowers]
Make update mode all-or-nothing: any violation returns the input baseline unchanged, and the caller writes only when the result is OK. [coverage-gates-20261030T173304-jay-flowers]
Use the same exact-integer truncation for floors and measurements (`covered*1000/total`, then divide by ten to express the percentage), so a measurement equal to its floor passes without an epsilon and a recorded floor never exceeds what the producing run measured. [coverage-gates-20261030T173304-jay-flowers]

## Lint configuration and validator complexity

For golangci-lint v2, put `version: "2"` at the top level of `.golangci.yml` and list `gofmt` and `goimports` under `formatters.enable`, not `linters.enable`. [universal-coupling-model-20260829T005336-jay-flowers]
Do not list `gosimple` separately: v2 merged it into `staticcheck`, and a separate entry causes an error. [universal-coupling-model-20260829T005336-jay-flowers]

The hand-written JSON schema validator in `metrics/validate.go` avoids external dependencies; use helpers such as `validateModule` and `validateWarning` to keep the main `Validate` function simple. [universal-coupling-model-20260829T005336-jay-flowers]
Gaze flagged `Validate` at complexity 16, making it the codebase’s only Q4 Dangerous function. [universal-coupling-model-20260829T005336-jay-flowers]
