# Diff Command Golden Fixtures

This directory holds the schema-valid base/PR `ModuleGraph` JSON fixture
pairs and the committed golden files that pin the `vibe-check diff`
command's `--markdown` and default-table outputs byte-for-byte (tasks 4.1
and 4.2 of the `deterministic-report` OpenSpec change). They back
`TestRunDiff_MarkdownGoldenFiles`, `TestRunDiff_DefaultTableGolden`,
`TestRunDiff_MarkdownSpecScenarios`, `TestRunDiff_MarkdownGateExitCodes`,
`TestDiffCommand_MarkdownGateExitsOne`, and `TestDiffGoldenFixtures_Contract`
in `cmd/vibe-check/diff_test.go`.

The `modulemismatch` and `expectation` pairs (task 2.3 of the
`entropy-diff-session-isolation` OpenSpec change) pin the diff command's
input-identity behavior against committed data: a reproducible exit-2
module-mismatch refusal and matching `--expect-base-sha`/`--expect-pr-sha`
expectations. They carry provenance at schema version `1.4` and back
`TestDiffIdentityFixtures_Contract` and `TestRunDiff_IdentityFixtures`.

The pairs mirror the in-code fixture builders in `diff_test.go`
(`improvementFixtures`, `degradeCycleFixtures`, `commentBandFixtures`), so
the committed goldens and the in-code scenario tests pin the same graphs
through both surfaces; the identity pairs wrap the same improvement graphs
in provenance. Every fixture passes `metrics.Validate` — the golden pairs
at schema version `1.3` (intentionally, proving backward compatibility),
the identity pairs at `1.4`.

## Fixture pairs

| Pair        | Pins                                                                                                                          |
|-------------|-------------------------------------------------------------------------------------------------------------------------------|
| `improved`  | `ex/a` improves on every gated metric and the base cycle is resolved: APPROVE, direction improving, no reasons, one resolved cycle (the spec's approve-verdict scenario). |
| `declined`  | `ex/a` crosses all three metric gates (ΔInstability +0.30, ΔDistance +0.25, ΔLCOM +2) and a new `ex/b`→`ex/c` cycle appears, plus one added and one removed package: REQUEST_CHANGES, direction degrading, four reasons, one new cycle (the spec's request-changes-verdict scenario). |
| `mixed`     | `ex/a` instability rises by 0.05, below every gate: COMMENT, direction stable, the single materiality reason.                   |
| `modulemismatch` | Same-schema pair whose `provenance.input.modulePath` values differ (`github.com/zero-dot-force/vibe-check` vs `github.com/other/mod`); no commitSHAs, so the module check is the pair's only identity datum — diffing it reproduces the exit-2 input-identity refusal. |
| `expectation` | Pair with identical `provenance.input.modulePath` and identical 40-hex `commitSHA` on both sides, over the improvement graphs: matching `--expect-base-sha`/`--expect-pr-sha` (either or both) exit 0 with the normal APPROVE verdict. |

Each pair lives at `<name>-base.json` / `<name>-pr.json`. The `--markdown`
golden for a pair lives at `<name>.golden.md`; the default-table golden
(the spec's default-output-unchanged requirement, pinned on the richest
fixture) lives at `declined.golden.table.txt`.

The identity pairs have no golden files: `modulemismatch` drives a refusal
that emits no output, and `expectation`'s report is asserted directly by
its test rather than pinned as golden bytes.

## Determinism

The diff markdown renderer derives every byte from the two input files and
renders no timestamps and no provenance identity, so the golden pairs carry
no provenance discipline: any schema-valid pair renders the same golden
regardless of who produced it or when. Every test run compares against the
committed golden bytes, so each run doubles as a repeated-runs
byte-stability check across machines and time.

## Regenerating the goldens

From the repository root:

```
go test ./cmd/vibe-check/ -update
```

The same single-writer flag regenerates the report goldens under
`../report/`. Review the resulting diff before committing — a golden change
is an output-format change and requires spec justification.
