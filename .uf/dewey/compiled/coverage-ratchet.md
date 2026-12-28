---
topic: coverage-ratchet
tier: draft
compiled_at: 2026-12-28T00:24:37Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - coverage-ratchet-20261030T173319-jay-flowers
  - coverage-ratchet-20261030T173322-jay-flowers
  - coverage-ratchet-20261030T173328-jay-flowers
  - coverage-ratchet-20261030T173334-jay-flowers
  - coverage-ratchet-20261030T173338-jay-flowers
  - coverage-ratchet-20261030T204459-jay-flowers
  - coverage-ratchet-20261030T204502-jay-flowers
  - coverage-ratchet-20261030T204504-jay-flowers
  - coverage-ratchet-20261030T204508-jay-flowers
  - coverage-ratchet-20261031T193056-jay-flowers
  - governance-20261101T172952-jay-flowers
---

# coverage-ratchet

## Derive floors from the gate, not the test summary

Go test rounds per-package coverage to the nearest tenth of a percent, while a statement-weighted gate that truncates to one decimal can report 89.2% from the same profile that Go displays as 89.3%; using the display value as the floor makes the first at-floor run fail by 0.1 percentage points [coverage-ratchet-20261030T173319-jay-flowers]. Derive committed floors from the gate’s own `--update` output, and add a deviation note when task text quotes the rounded display values [coverage-ratchet-20261030T173319-jay-flowers]. In vibe-check’s `tasks.md` 3.1 note, the display values for `internal/goadapter` and `internal/scaffold` were 89.3% and 87.9%, while the committed floors were 89.2% and 87.8% [coverage-ratchet-20261030T173319-jay-flowers].

## Check what the profile can see and how it counts

A ratchet that relies only on `go test -coverprofile` misses brand-new packages with no test files: they are absent from the profile and bypass both unregistered-package checks and entry bars [coverage-ratchet-20261030T173334-jay-flowers]. Deleting every test from a registered package is still caught because the package disappears from the profile and leaves a stale floor [coverage-ratchet-20261030T173334-jay-flowers]. Cross-reference `go list ./...` against the profile’s package set to detect packages that have never had tests [coverage-ratchet-20261030T173334-jay-flowers].

Profiles produced under `-race` use atomic mode, so statement-weighted aggregation must count a block’s statements as covered whenever `Count > 0`, not only when the count equals one [coverage-ratchet-20261030T173338-jay-flowers]. Test that path explicitly with counts greater than one, such as the 7 and 4 in `internal/coverratchet/testdata/atomic.out` [coverage-ratchet-20261030T173338-jay-flowers].

## Accommodate measurement variance without loosening the ratchet

A floor set at a typical measurement can make CI fail intermittently when coverage varies between runs [coverage-ratchet-20261030T173322-jay-flowers]. In vibe-check, racing external-adapter subprocess tests made metrics coverage vary from about 82.1% to 82.9% under `-race`, so a human-reviewed baseline edit set the floor to 82.0%, below the observed band [coverage-ratchet-20261030T173322-jay-flowers]. Record the variance band and rationale in the CHANGELOG rather than only in the review thread, and track both test stabilization and the subsequent floor raise, as vibe-check did in issue #71 [coverage-ratchet-20261030T173322-jay-flowers]. Keep the gate strictly tighten-only so the accommodation is closed by raising the floor, not silently widened by lowering it [coverage-ratchet-20261030T173322-jay-flowers].

## Reconcile floors against the tree CI gates

A green gate proves coverage did not fall below the floor; it does not prove the floor still matches measured coverage [coverage-ratchet-20261030T173328-jay-flowers, coverage-ratchet-20261030T204508-jay-flowers]. Tests added after baseline generation can leave silent headroom even within the same PR: vibe-check’s `internal/coverratchet` floor stayed at 96.0% after error-path tests raised measured coverage to 97.2%, while the CHANGELOG claimed only metrics deviated from measured coverage [coverage-ratchet-20261030T173328-jay-flowers].

Before submission, compare every committed floor against the final gated tree, not just the feature head: merge main locally or project the merge result when CI gates the merge commit [coverage-ratchet-20261030T173328-jay-flowers, coverage-ratchet-20261030T204459-jay-flowers, coverage-ratchet-20261030T204508-jay-flowers]. Base-branch changes can create headroom even in packages the PR never touched: vibe-check’s `internal/scaffold` floor was 87.8% on the branch, but the merge result measured 91.6% after main’s `init-registers-divisor-entropy` commits added scaffold code and tests [coverage-ratchet-20261030T204459-jay-flowers, coverage-ratchet-20261030T204502-jay-flowers, coverage-ratchet-20261030T204508-jay-flowers]. Use targeted, reviewed baseline edits for reconciliation; a blanket `--update` can overwrite intentional variance accommodations and bring back intermittent failures [coverage-ratchet-20261030T173328-jay-flowers, coverage-ratchet-20261030T204459-jay-flowers, coverage-ratchet-20261030T204508-jay-flowers].

Measuring the merge result does not make its higher floor safe to commit on an unchanged feature head: checks run against that head still see the lower measurement [coverage-ratchet-20261030T204502-jay-flowers, coverage-ratchet-20261030T204504-jay-flowers, coverage-ratchet-20261030T204508-jay-flowers]. Rebase onto main and re-derive the affected floors if possible; otherwise, list the divergence in the CHANGELOG’s floor exceptions and open an issue for a targeted, reviewed raise after merge [coverage-ratchet-20261030T204504-jay-flowers, coverage-ratchet-20261030T204508-jay-flowers]. A PR-body disclosure alone does not keep the durable exceptions list accurate, as the omitted scaffold discrepancy showed [coverage-ratchet-20261030T204502-jay-flowers, coverage-ratchet-20261030T204504-jay-flowers].

## Explain tests added to satisfy the gate

A feature change can put a package below its floor and force authors to cover existing behavior in that package even when no feature task calls for those tests [coverage-ratchet-20261031T193056-jay-flowers]. In vibe-check PR #75, `cmd/vibe-check` gained `TestDuplicationPercent` and LCOM and duplication flag-wiring tests alongside a floor raise from 92.7% to 93.1%, although no ripwire-adapter task covered those behavior assertions [coverage-ratchet-20261031T193056-jay-flowers]. Name the coverage driver in the PR body or a spec task note—for example, that the tests recover the package floor after a registry refactor—so reviewers can distinguish gate compliance from unrelated scope expansion [coverage-ratchet-20261031T193056-jay-flowers].

In a governed PR with a tighten-only ratchet, use floor raises as a scope audit trail: diff `coverage-floors.json`, map each raised package to the spec’s tasks, and flag raises in packages the spec does not touch as unattributed scope [governance-20261101T172952-jay-flowers]. In vibe-check PR #75, the `internal/scaffold` floor rose from 87.8% to 91.6% because the ripwire-adapter PR bundled about 333 lines of scaffold tests with no corresponding task and no mention in the proposal’s Impact section [governance-20261101T172952-jay-flowers]. The committed baseline thus recorded work that the spec did not account for [governance-20261101T172952-jay-flowers].
