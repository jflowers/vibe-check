---
topic: error-handling
tier: draft
compiled_at: 2026-12-28T00:25:58Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - error-handling-20261031T193048-jay-flowers
  - error-handling-20261101T001901-jay-flowers
  - error-handling-20261101T143249-jay-flowers
  - determinism-20261101T143238-jay-flowers
  - error-handling-20261101T172943-jay-flowers
---

# error-handling

## Deterministic first errors in Go validators

A fail-closed validator that ranges over a Go map to find a missing required attribute cannot guarantee which attribute it reports when several are missing, because map iteration order is unspecified [error-handling-20261031T193048-jay-flowers, error-handling-20261101T001901-jay-flowers, error-handling-20261101T143249-jay-flowers]. If the validator promises to name the first missing attribute, define “first” by declaration order and iterate a slice of label/pointer pairs instead of a map [error-handling-20261031T193048-jay-flowers, error-handling-20261101T001901-jay-flowers]. This matters whenever error text is part of the observable contract, including golden tests and order-sensitive assertions [error-handling-20261031T193048-jay-flowers].

In vibe-check PR #75, `requireInts` in `internal/ripwireadapter/parse_deps.go` accepts variadic `intAttr` label/value pairs and reports the first nil value in declaration order [determinism-20261101T143238-jay-flowers].

## Regression testing

Test the ordering contract by leaving multiple required attributes missing and asserting which error comes first; a `wantErr` substring can pin the reported attribute if the full message is not part of the contract [error-handling-20261101T001901-jay-flowers, error-handling-20261101T143249-jay-flowers]. In vibe-check PR #75, `requireInts` replaced `map[string]*int` with ordered `intAttr` pairs, and the regression test pins the exact first error: `<deps> missing files attribute` [error-handling-20261101T001901-jay-flowers].

`TestParseDepsOutput_MalformedInputs` also uses a `wantErr` substring to pin `missing health files attribute` as the first error in the malformed health case [determinism-20261101T143238-jay-flowers]. Comments in the test explain that before the fix, map iteration could report an arbitrary missing attribute [determinism-20261101T143238-jay-flowers].

## Apply the convention across sibling parsers

After introducing an ordered-validation helper for wire-format parsing, search the entire package for `range` over maps that select diagnostics and for sibling fail-closed attribute checks [error-handling-20261101T172943-jay-flowers]. In vibe-check PR #75, `parse_deps.go` documented why `requireInts` avoids maps, but the aggregate-attribute check in `parse_arch.go` still ranged over a `map[string]bool`, leaving the same nondeterministic first-error behavior in a sibling parser [error-handling-20261101T172943-jay-flowers].
