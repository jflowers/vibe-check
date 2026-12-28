---
topic: structural-entropy
tier: draft
compiled_at: 2026-12-28T00:30:41Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - structural-entropy-20261028T015650-jay-flowers
  - structural-entropy-20261029T155410-jay-flowers
  - structural-entropy-20261030T173314-jay-flowers
  - structural-entropy-20261030T173317-jay-flowers
  - structural-entropy-20261030T200512-jay-flowers
  - structural-entropy-20261031T020458-jay-flowers
  - structural-entropy-20261031T193053-jay-flowers
  - structural-entropy-20261031T200949-jay-flowers
  - structural-entropy-20261031T210655-jay-flowers
  - structural-entropy-20261031T223734-jay-flowers
  - structural-entropy-20261031T223746-jay-flowers
  - structural-entropy-20261031T234620-jay-flowers
  - structural-entropy-20261101T001909-jay-flowers
  - structural-entropy-20261101T015556-jay-flowers
  - structural-entropy-20261101T143242-jay-flowers
  - entropy-divisor-20261101T002549-jay-flowers
  - structural-entropy-20261101T172949-jay-flowers
---

# structural-entropy

## What the structural gate measures

`vibe-check diff` compares package-level Ca, Ce, Instability, Abstractness, Distance, and LCOM, and reports changes in dependency cycles and package membership [structural-entropy-20261028T015650-jay-flowers]. The protected gate triggers on increases of at least 0.15 in Instability, 0.20 in Distance, or 2 in LCOM, or on new cycles; added packages are informational and do not trigger those delta thresholds [structural-entropy-20261030T200512-jay-flowers]. An all-zero comparison with no cycle changes can produce `APPROVE` with stable entropy, while even a small non-zero shift below the blocking thresholds can produce `COMMENT` rather than a gate failure [structural-entropy-20261028T015650-jay-flowers, structural-entropy-20261101T015556-jay-flowers].

### Changes that hold structure steady

An OpenSpec branch confined to `openspec/`, `.uf/` YAML, and `.gitignore`, with no Go source changes, produced identical Go ModuleGraphs: every metric delta was 0.0000, no packages or cycles were added or removed, and the verdict was `APPROVE` with stable entropy [structural-entropy-20261028T015650-jay-flowers]. The same expectation applies to docs-only and config-only changes; state explicitly that zero structural impact is the expected result, then review the design on its merits [structural-entropy-20261028T015650-jay-flowers]. Even for untracked OpenSpec Markdown with HEAD equal to the base, analyze both trees and run the diff so that the zero-delta approval is auditable rather than assumed [structural-entropy-20261030T200512-jay-flowers].

An existing package can grow substantially without moving the metrics: keep the package-wide import set unchanged, use unexported data types without methods and standalone functions, and split files within the package as needed [structural-entropy-20261029T155410-jay-flowers]. In the scaffold example, three new files grew `internal/scaffold` from 206 to 740 lines while Ce stayed at 9, Instability at 0.9, LCOM at 0, and the other measured metrics stayed flat; zero delta means the measured structure held, not that the code did not change [structural-entropy-20261029T155410-jay-flowers].

New packages can also leave the existing graph unchanged when they do not introduce dependencies on existing packages and no existing package is rewired to use them [structural-entropy-20261030T173314-jay-flowers]. The coverage-ratchet change added `cmd/coverage-ratchet` and `internal/coverratchet`, left all five pre-existing packages at zero delta, and had no cycles on either side; the added packages were reported and the verdict was `APPROVE` with stable entropy [structural-entropy-20261030T173314-jay-flowers].

### Small changes that move the verdict

A single new external import can be enough to move a verdict from `APPROVE` to `COMMENT`: adding `golang.org/x/mod/semver` to `internal/scaffold` moved Ce from 9 to 10, Instability from 0.9 to 0.9091, and Distance from 0.1 to 0.0909, with Ca, Abstractness, and LCOM unchanged [structural-entropy-20261101T015556-jay-flowers]. Ce is measured for the package, not per file: reusing an import already in the package does not add an edge, and imports used only in tests do not enter the non-test package graph [structural-entropy-20261101T015556-jay-flowers].

## Choose the comparison scope before measuring

- **Uncommitted local review:** Pin HEAD as the baseline, analyze that commit in a detached worktree, and analyze the working tree as the change side with the same binary; comparing directly against a newer upstream tip can attribute out-of-scope upstream changes to the local patch [structural-entropy-20261031T020458-jay-flowers].
- **Dispatched PR review:** Use the dispatch context’s `base_sha` and `head_sha`, not `git merge-base HEAD origin/main`, because the dispatch checkout can already be on main [structural-entropy-20261031T193053-jay-flowers]. Validate the supplied base ref with a regex and `git check-ref-format`, verify it with `rev-parse --verify --end-of-options`, ensure both SHAs resolve locally, and confirm that the PR head’s merge base with main equals the supplied base SHA [structural-entropy-20261031T193053-jay-flowers]. Materialize both refs as detached worktrees outside the repository and analyze them with the same binary; on PR #75 this reproduced CI’s passing structural gate with a `COMMENT` verdict, stable entropy, and `unreliable` false [structural-entropy-20261031T193053-jay-flowers].
- **Fix rounds:** Keep the PR merge base as the baseline for the cumulative verdict, and use the fix diff to scope new findings [structural-entropy-20261031T234620-jay-flowers]. A structurally neutral fix can inherit `COMMENT` from the original PR; explain the inherited drift in prose rather than filing a new structured finding against lines outside the fix [structural-entropy-20261031T234620-jay-flowers].

When `input_context` reports `head_sha == base_sha` and `uncommitted: true`, never use a worktree of `head_sha` as the change side: it would compare two identical committed graphs, miss all uncommitted changes, and return a false `APPROVE` for a code-carrying diff [entropy-divisor-20261101T002549-jay-flowers]. Validate the base ref in order: match `^[A-Za-z0-9._/-]+$`, run `git check-ref-format`, then resolve the commit with `git rev-parse --verify --end-of-options "<ref>^{commit}"` [entropy-divisor-20261101T002549-jay-flowers]. Use `git worktree add --detach` to check out the resolved base SHA in the pre-approved temporary directory outside the repository [entropy-divisor-20261101T002549-jay-flowers]. Run `vibe-check analyze --timeout 5m --output <file>` with target `.` in both the base worktree and the repository working tree, compare the snapshots with `vibe-check diff` (optionally with `--json`), then clean up the base worktree with `git worktree remove --force` [entropy-divisor-20261101T002549-jay-flowers]. On `opsx/init-scaffolds-structural-gate-caller` at base `9ccb82d`, nested modules in gitignored `.uf/sibling-clones` did not pollute the working-tree module graph: it matched the clean base with 7 packages, all deltas zero, verdict `APPROVE`, and `unreliable=false` [entropy-divisor-20261101T002549-jay-flowers].

If only `totalLines` moves in untouched packages, check `git merge-base` before calling it a regression [structural-entropy-20261030T173317-jay-flowers]. In the coverage-ratchet review, comparing a lagging working tree with newer upstream made `internal/scaffold` appear to shrink from 740 to 206 lines and `cmd/vibe-check` from 1345 to 1325, even though all gated metrics, cycles, and duplication blocks were unchanged; the missing lines were upstream changes in disjoint files that merge would restore [structural-entropy-20261030T173317-jay-flowers].

## Produce an auditable report

Save both snapshots with `vibe-check analyze --output`; neither the default diff table nor `vibe-check diff --json` includes the base and head absolute values, so read those values from the changed modules’ entries in the two snapshot JSON files and pair them with the diff output for a base → head (Δ) table [structural-entropy-20261101T143242-jay-flowers]. Use the diff JSON’s `unreliable` field as the authoritative completeness check: false means both graphs are complete, so there is no need for a separate status lookup in the snapshots [structural-entropy-20261101T143242-jay-flowers].

On PR #75, follow-up edits to docs, tests, and test data, plus same-package refactors that added no cross-package imports or exported or method-bearing types, reproduced the prior cumulative deltas and verdict [structural-entropy-20261031T234620-jay-flowers, structural-entropy-20261101T001909-jay-flowers, structural-entropy-20261101T143242-jay-flowers]. Moving unexported, method-less production helpers into a same-package `_test.go` file was also structurally invisible [structural-entropy-20261101T001909-jay-flowers]. Even when gate deltas carry forward, review the absolute values and zone labels: a sub-threshold shift can still cross a qualitative boundary [structural-entropy-20261101T001909-jay-flowers].

Compare the zone and absolute Distance fields in both analysis snapshots side by side; the diff output alone cannot show whether a sub-threshold Distance increase crossed a standing zone boundary [structural-entropy-20261101T172949-jay-flowers].

## Review what delta gates miss

### Slow drift in shared packages

Wiring the Ripwire adapter into the CLI on PR #75 changed two existing packages: the CLI gained one outgoing edge but stayed at Instability 1.0, while the shared model gained one incoming edge, lowering Instability by 0.0395 but increasing Distance by 0.0395, from 0.1772 to 0.2167 [structural-entropy-20261031T200949-jay-flowers]. The model’s zone label changed from main-sequence to normal: added dependents made the concrete model more stable but moved it farther from the main sequence [structural-entropy-20261031T200949-jay-flowers, structural-entropy-20261101T001909-jay-flowers]. For repeated adapter introductions, track the shared model’s cumulative Distance and zone label rather than relying on each PR’s verdict to catch gradual drift toward the zone of pain [structural-entropy-20261031T200949-jay-flowers].

The PR #75 snapshots (`f2a46dce` → `6a5e15e`) show Ca rising from 4 to 5 via `internal/ripwireadapter` and absolute Distance crossing 0.20, even though the Distance increase was well below the 0.20 delta threshold for `REQUEST CHANGES` and the verdict remained `COMMENT` [structural-entropy-20261101T172949-jay-flowers]. Per-PR gates also miss compounding across PRs: each new dependent of a concrete core package can add about 0.03 to its Distance [structural-entropy-20261101T172949-jay-flowers].

### New packages are measured, not ceiling-gated

The current CI policy is delta-only: `structural-gate.yml` and `reusable_structural_gate.yml` take whole-module snapshots without `--max-*` thresholds, and enforcement belongs to `diff --gate` [structural-entropy-20261031T223734-jay-flowers, structural-entropy-20261031T223746-jay-flowers]. Dewey drift tracking also covers new packages, and coverage-ratchet floors are a separate CI check; neither makes an absolute entropy ceiling apply to new packages or to existing ones [structural-entropy-20261031T223734-jay-flowers, structural-entropy-20261031T223746-jay-flowers]. When feedback calls a new package “unmeasured,” check the workflow files and the provenance of the cited figures, then verify disputed metrics with a fresh analysis in a pinned worktree [structural-entropy-20261031T223734-jay-flowers, structural-entropy-20261031T223746-jay-flowers].

When a spec introduces a package, review its absolute metrics explicitly rather than relying on the delta gate; targeted checks can use `vibe-check analyze --max-lcom` or `--max-instability`, with AD-009’s LCOM4 ≤ 3 and AD-003’s Instability < 0.7 as criteria to evaluate [structural-entropy-20261030T200512-jay-flowers]. Treat automatic ceiling enforcement as a separate policy proposal, not a PR feedback fix: it would change the documented delta-only design and requires a decision on leaf exemptions [structural-entropy-20261031T223734-jay-flowers, structural-entropy-20261031T223746-jay-flowers]. A blanket Instability ceiling of 0.7 would already reject both `internal/goadapter` at 0.9333 and `internal/ripwireadapter` at 0.9412 [structural-entropy-20261031T223746-jay-flowers].

Record a new package’s absolute metrics in the review of the PR that introduces it: the delta gate has no prior values for that package, and the recorded metrics give later reviews a baseline [structural-entropy-20261101T172949-jay-flowers].

### Within-package quality still needs code review

Review newly added packages for duplicated security primitives such as output bounding, quoting, sanitization, and path validation, and single-source equivalent behavior at introduction [structural-entropy-20261031T210655-jay-flowers]. In `ripwireadapter`, `previewVersionOutput` capped output at 120 and trimmed whitespace, while `previewBytes` capped it at 512 and did not trim; neither the added-package rules nor the Martin metrics exposed that drift [structural-entropy-20261031T210655-jay-flowers]. Ca and Ce count import edges, and LCOM4 counts method–field connected components, so consolidating unexported free functions within the package can fix duplication without moving these metrics [structural-entropy-20261031T210655-jay-flowers, structural-entropy-20261029T155410-jay-flowers]. Stale wiring documentation and dead helpers likewise need direct review rather than an entropy finding [structural-entropy-20261031T200949-jay-flowers].
