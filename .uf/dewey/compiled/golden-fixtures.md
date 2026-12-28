---
topic: golden-fixtures
tier: draft
compiled_at: 2026-12-28T00:27:52Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - golden-fixtures-20261031T020456-jay-flowers
  - golden-fixtures-20261031T193101-jay-flowers
  - golden-fixtures-20261031T213404-jay-flowers
  - golden-fixtures-20261031T214200-jay-flowers
  - golden-fixtures-20261031T214205-jay-flowers
  - golden-testing-20261030T173324-jay-flowers
---

# golden-fixtures

## Pinning goldens to an external tool version

Commit a value-by-value computation ledger alongside the goldens: for every module and metric, identify whether the expected value comes from a recorded number, a fixture fact, or a formula [golden-fixtures-20261031T020456-jay-flowers]. Record every convention the design left open, because the choice encoded in the golden becomes part of the pinned contract [golden-fixtures-20261031T020456-jay-flowers]. In vibe-check, `internal/ripwireadapter/testdata/recorded/golden-notes.md` is the model: when the pinned tool version changes, the ledger makes re-recording and re-deriving the expected values mechanical rather than forensic [golden-fixtures-20261031T020456-jay-flowers]. The recorded adapter goldens are hand-computed, read-only pins refreshed by a manual re-record procedure, not by a test switch [golden-fixtures-20261031T214205-jay-flowers].

## One regeneration switch per Go test package

Before adding a golden test, grep the package for an existing update flag or environment-variable convention and reuse it [golden-fixtures-20261031T193101-jay-flowers]. When choosing or consolidating a convention, prefer a per-invocation flag: a stale `WRITE_GOLDEN=1` can persist in a terminal or CI environment, causing each gated test run to rewrite the golden and return without comparing it, silently letting a regression pass with no audit trail [golden-fixtures-20261031T214200-jay-flowers].

In vibe-check, `-update` is the convention in both `cmd/vibe-check` and `cmd/coverage-ratchet`; PR #75’s `TestRunAnalyze_GoPathByteRegression` was a one-off that introduced `WRITE_GOLDEN=1` [golden-fixtures-20261031T193101-jay-flowers, golden-fixtures-20261031T214205-jay-flowers]. With two switches, the documented `go test ./cmd/vibe-check/ -update` regenerates the established golden families but leaves the new family in comparison mode, so a failure has to teach contributors the second command [golden-fixtures-20261031T193101-jay-flowers, golden-fixtures-20261031T214205-jay-flowers].

When adding a golden family to that package, reference the existing `*updateGoldens` directly: the test files compile into the same binary, and registering `flag.Bool("update", ...)` again panics [golden-fixtures-20261031T214205-jay-flowers]. Update the flag’s usage string and any doc comment that lists the golden families it governs [golden-fixtures-20261031T214205-jay-flowers]. Give each golden one writer that writes and returns under `-update`, and have comparison-only tests call `t.Skip` in that mode so they cannot race the writer, as happened on the first run [golden-fixtures-20261031T193101-jay-flowers, golden-fixtures-20261031T214200-jay-flowers, golden-fixtures-20261031T214205-jay-flowers].

## Test warning content separately from determinism

Two-run byte equality proves warning prose is stable, not that it communicates the required disclosure: a message stripped of meaningful detail can still be identical on both runs [golden-fixtures-20261031T213404-jay-flowers]. In vibe-check’s ripwireadapter at PR #75 head `aeca31c`, `TestIntegration_Determinism` compared the full JSON byte for byte, but the golden comparison reduced `Warnings` to code-only lists and both fixture goldens used `message=code` placeholders, leaving the prose for directory-as-module, name-resolved-edges, ambiguity-rate, and unsupported-metric untested [golden-fixtures-20261031T213404-jay-flowers].

Use goldens to pin the machine contract: warning codes, sorted order, non-nil collections, and status derivation [golden-fixtures-20261031T213404-jay-flowers]. At the emitting unit, assert the meaningful parts of each dynamic message, such as numbers, paths, or listings, and pin one semantic substring for each static disclosure code [golden-fixtures-20261031T213404-jay-flowers]. Check that those substrings are stable by construction; in ripwireadapter, sorted listings, constant budgets, and canonical cycle ordering made them stable [golden-fixtures-20261031T213404-jay-flowers]. Review coverage by warning code rather than by test file: grep for each code constant alongside `.Message` substring checks, and do not count a visible message field in a code-only golden comparison as prose coverage [golden-fixtures-20261031T213404-jay-flowers].

## Normalize volatile timestamps and validate their format separately

For JSON reports with a provenance timestamp, use a regex replacement to normalize the volatile `generatedAt` value to a fixed placeholder before comparing the report byte for byte against the committed golden [golden-testing-20261030T173324-jay-flowers]. In a separate contract test, parse the original timestamp as RFC 3339 and verify that it is in UTC, so the golden pins content stability without dropping format coverage [golden-testing-20261030T173324-jay-flowers]. In `cmd/coverage-ratchet/report_test.go`, `TestRunRatchet_JSONGolden` uses `normalizeTimestamp` for the golden comparison, and `TestRunRatchet_JSON/provenance_envelope` checks the timestamp contract [golden-testing-20261030T173324-jay-flowers].
