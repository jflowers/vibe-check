---
topic: test-quality
tier: draft
compiled_at: 2026-12-28T00:32:15Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - test-quality-20261030T173337-jay-flowers
  - test-quality-20261031T202458-jay-flowers
  - test-quality-20261031T204457-jay-flowers
  - test-quality-20261031T210659-jay-flowers
  - test-quality-20261031T213354-jay-flowers
  - test-quality-20261031T213359-jay-flowers
  - test-quality-20261031T213409-jay-flowers
  - test-quality-20261031T213414-jay-flowers
  - test-quality-20261031T234625-jay-flowers
  - test-quality-20261101T015604-jay-flowers
  - test-quality-20261101T172958-jay-flowers
  - test-quality-20261101T173000-jay-flowers
---

# test-quality

## Test the output users actually see

Engine tests can prove that a shared result model contains the right statuses, but only renderer tests prove that those statuses become the right fields and values in each output format. [test-quality-20261030T173337-jay-flowers] Cover the full `{check, update} × {table, JSON}` matrix with at least one renderer assertion per combination, including mappings such as a refused package’s floor appearing as `null` in JSON and `"-"` in a table, and an update serializing as `updated:true`. [test-quality-20261030T173337-jay-flowers] In vibe-check’s `cmd/coverage-ratchet`, `TestRunRatchet_JSON` covered only check mode and `TestRunRatchet_Update` covered only table output, leaving the refused and updated JSON branches in `report.go` untested. [test-quality-20261030T173337-jay-flowers]

When a spec lists several required output elements, assert each one rather than treating a section heading and a couple of examples as coverage for the whole list. [test-quality-20261101T015604-jay-flowers] Prioritize instructions that prevent silent failures: the `init --ci` next steps need to tell users to edit `branches:` when the default branch is not `main`, because otherwise the gate never triggers and the required check can block merging. [test-quality-20261101T015604-jay-flowers]

## Assert warning codes and load-bearing message text

A partial-status assertion cannot prove that a specific warning was emitted if another warning already guarantees that status. [test-quality-20261031T202458-jay-flowers] In the ripwire adapter’s zero-coupling guard test, the always-present `unsupported-metric` warning kept `Status==Partial` true even if the `guardWarnings` append was removed; asserting the guard’s own code catches that regression, and asserting its message protects the explanation. [test-quality-20261031T202458-jay-flowers]

Codes-only goldens protect warning identity, not wording, but they do not establish that wording is untested: producer tests may pin it separately. [test-quality-20261031T213354-jay-flowers, test-quality-20261031T213359-jay-flowers, test-quality-20261031T213409-jay-flowers] Inventory every emitted code, find its message assertion in the producer tests, and read any test cited by the fixture ledger before accepting either a coverage claim or a review claim that prose can drift. [test-quality-20261031T213354-jay-flowers, test-quality-20261031T213359-jay-flowers, test-quality-20261031T213414-jay-flowers]

In vibe-check PR #75, convention C5 in `golden-notes.md` cited task 4.5 for separate warning-text coverage, but that task pinned only error-budget values. [test-quality-20261031T213354-jay-flowers, test-quality-20261031T213414-jay-flowers] Other producer tests brought the total to seven of eleven warning codes with message assertions, covering details such as denylist entries, parse-error paths, guard counts, cycle corroboration, abstractness keywords, and dependency-window counts. [test-quality-20261031T213359-jay-flowers, test-quality-20261031T213409-jay-flowers] The actual gaps were four static disclosures: `directory-as-module`, `name-resolved-edges`, `ambiguity-rate`, and `unsupported-metric`, whose spec required the message to name duplication as unavailable. [test-quality-20261031T213354-jay-flowers, test-quality-20261031T213414-jay-flowers]

Use exact equality for static disclosure messages and targeted substrings for interpolated messages rather than full-text goldens that tie fixture re-recording to wording changes. [test-quality-20261031T213414-jay-flowers] Bind a value to what it describes—for example, assert `1.9% of edges lost` rather than `1.9%` alone, so swapping values between clauses cannot pass. [test-quality-20261031T213409-jay-flowers]

For each warning code, enumerate the emitted message’s load-bearing clauses, including numbers and identifying details, and look for an assertion that protects each one. [test-quality-20261101T172958-jay-flowers] In vibe-check PR #75 at head `6a5e15e`, the cycle-approximation warning test pinned the verdict “does not corroborate” but not “20 SCCs × 12 members,” the caps that explain the approximation as required by the spec scenario. [test-quality-20261101T172958-jay-flowers] The message interpolated `ripwireCycleMaxSCCs` and `ripwireCycleMaxMembers` via `fmt.Sprintf`, but neither value was pinned, unlike the analogous error-budget values (1.9%, 2.2%, and 0.16%) in `budget_test.go`. [test-quality-20261101T172958-jay-flowers] For interpolated constants, assert the rendered substring or pin the constant values directly, as in `TestDenylistNamesMatchRipwire`. [test-quality-20261101T172958-jay-flowers]

## Verify fixture conventions against real consumers

Before pinning a field to a default, inspect its consumers rather than relying on its GoDoc or fixture ledger, and disclose the convention on a user-facing surface. [test-quality-20261031T204457-jay-flowers] In PR #75, convention C3 pinned `totalLines=0` and rejected summing `cc.json` line counts on the premise that `TotalLines` existed only to calculate duplication percentage. [test-quality-20261031T204457-jay-flowers] But `metrics/report/render.go` also sums `TotalLines` for the report header and uses it to sort modules, so ripwire-analyzed projects rendered as “0 lines,” with no explanation in the public sourcing matrix or warning stream. [test-quality-20261031T204457-jay-flowers]

For a module-field change, review the module goldens, integration `wantCodes` lists, and convention ledger, plus the invariant-test rationale, which should name the field and its own disclosure rather than explain a different field. [test-quality-20261031T204457-jay-flowers] If the disclosure extends an existing warning message without changing its code, add a message-level assertion: unchanged code lists cannot detect its removal. [test-quality-20261031T204457-jay-flowers]

## Test the behavior a change is meant to guarantee

Before consolidating helpers, inventory what their tests actually pin: short-input pass-through and sentinel classification say nothing about bounds or formatting. [test-quality-20261031T210659-jay-flowers] In PR #75, `previewVersionOutput` capped output at 120 and trimmed whitespace, while `previewBytes` capped it at 512 without trimming; the suite would have passed if the merge chose either cap or dropped trimming or the `<empty>` fallback. [test-quality-20261031T210659-jay-flowers] Land the extraction with table-driven cases for the bound, truncation marker, empty fallback, quoting, trim policy, and multibyte boundaries, parameterized for callers with different contracts; test inner preview caps even when the outer subprocess capture limit already has oversize tests. [test-quality-20261031T210659-jay-flowers]

For deterministic error ordering, create an input with several competing failures and assert which one is reported first, not merely that an error occurred. [test-quality-20261031T234625-jay-flowers] For the map-to-ordered-pairs change in `requireInts`, omit all required attributes and check that the error names the first-declared attribute; an `err != nil` check would also pass with the old unordered implementation. [test-quality-20261031T234625-jay-flowers]

For first-match-wins selection, test each adjacent pair in the precedence chain, or verify the complete order with a multi-marker tree; one representative pair can miss a reorder. [test-quality-20261101T173000-jay-flowers] Vibe-check’s `detectLanguage` in `cmd/vibe-check/detect.go` uses an ordered slice to give `go.mod` precedence over Python markers and Python markers precedence over `tsconfig.json`. [test-quality-20261101T173000-jay-flowers] Because `TestDetectLanguage_MarkerPriority` checks only that Go beats TypeScript, moving `tsconfig.json` ahead of the Python markers would pass the suite while routing mixed Python/TypeScript monorepos to the TypeScript adapter. [test-quality-20261101T173000-jay-flowers]

For write ordering, induce the conflict the order is designed to contain and assert that the later target is untouched. [test-quality-20261101T015604-jay-flowers] For example, put a regular file where the first write expects a directory; a test that fails at the initial validation gate does not exercise that conflict branch. [test-quality-20261101T015604-jay-flowers]
