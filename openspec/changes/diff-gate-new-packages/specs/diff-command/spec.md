# Spec Delta: diff-command

## MODIFIED Requirements

### Requirement: Structural Delta Computation

The command SHALL compute the exact per-package metric delta between two `ModuleGraph` documents, reading a base graph and a PR graph and reporting the change in every Martin metric per package.

`vibe-check diff <base.json> <pr.json>` reads two `ModuleGraph` JSON documents produced by `vibe-check analyze` and computes, for each package present in either graph, the change in afferent coupling (Ca), efferent coupling (Ce), instability (I), abstractness (A), distance from the main sequence (D), and LCOM. Packages are matched by import path. Packages present only in the PR graph are reported as added; packages present only in the base graph are reported as removed. Because an added package has no base entry to diff, the command MUST additionally record a new-package entry for every added package, carrying the package's import path and its ABSOLUTE LCOM4. Each new-package entry MUST be paired with at most one removed package when the pairing evidence indicates a move or rename; a paired entry MUST record the removed counterpart's import path and LCOM4. Pairing evidence is considered in order — an identical last import-path element, an identical package name, then an identical exported-types/abstract-types/total-lines fingerprint — and a removed package serves as a counterpart to at most one new-package entry. Pairing only widens the move exemption defined in the Deterministic Verdict requirement: it MUST NOT fabricate a metric delta and MUST NOT create a failure. Removed packages MUST NOT produce a spurious metric delta. The added/removed reports remain informational lists; the new-package entries are the gate input. Computation is a pure function of the two inputs and MUST be deterministic.

#### Scenario: Delta computed for a changed package

- **WHEN** `vibe-check diff base.json pr.json` runs and a package's instability rose from 0.40 in the base graph to 0.55 in the PR graph
- **THEN** the reported delta for that package records an instability change of +0.15 alongside its Ca, Ce, abstractness, distance, and LCOM changes

#### Scenario: Added and removed packages are classified without triggering gates

- **WHEN** the PR graph contains a package absent from the base graph and the base graph contains a package absent from the PR graph
- **THEN** the first package is reported as added and the second is reported as removed, without a spurious metric delta being fabricated for either, and neither triggers the instability, distance, or LCOM delta gates
- **THEN** the added package is additionally recorded as a new-package entry carrying its absolute LCOM4, which is judged only by the new-package LCOM gate

#### Scenario: Moved package is paired with its removed counterpart

- **WHEN** a package moves or is renamed between the base and PR graphs so that its import path changes while its identity is preserved
- **THEN** the new-package entry records the removed counterpart's import path and LCOM4 alongside the new package's path and LCOM4

#### Scenario: Delta computation is deterministic

- **WHEN** `vibe-check diff` is run twice on the same pair of input graphs
- **THEN** both runs produce byte-identical output, including the ordering of per-package rows and new-package entries

### Requirement: Deterministic Verdict

The command SHALL render exactly one verdict — APPROVE, COMMENT, or REQUEST_CHANGES — by applying documented threshold gates to the computed delta, and the same inputs MUST always yield the same verdict.

The verdict is the output of a pure function over the computed delta and a `VerdictThresholds` value. The command MUST return REQUEST_CHANGES when the PR introduces any new cycle, when any package's instability increase is greater than or equal to the instability threshold (default 0.15), when any package's distance increase is greater than or equal to the distance threshold (default 0.20), when any package's LCOM increase is greater than or equal to the LCOM threshold (default 2), or when any new package's ABSOLUTE LCOM4 is greater than or equal to the new-package LCOM threshold (default 12) and the move/rename exemption does not apply. The move/rename exemption: a new-package entry paired with a removed counterpart MUST NOT trigger the new-package gate when its LCOM4 grew less than the LCOM threshold (default 2) over the counterpart's LCOM4, because a move or rename must not be re-litigated by the gate. The command MUST return COMMENT when metric shifts are non-zero but remain below every REQUEST_CHANGES threshold. The command MUST return APPROVE when metrics improve or remain stable. The default threshold values are protected quality gates. The verdict MUST be accompanied by machine-readable reasons naming each gate that fired and the package and metric value responsible; a new-package gate reason names the new module's import path, its absolute LCOM4, and the threshold, and a failing paired entry additionally names the removed counterpart and the LCOM delta.

**Float boundary**: Each float delta (ΔInstability, ΔAbstractness, ΔDistance) MUST be rounded to 4 decimal places (precision 1e-4) using round-half-away-from-zero (`math.Round(x*1e4)/1e4`) before the `≥` comparison is applied. A delta of 0.14999 rounds to 0.1500 and therefore triggers REQUEST_CHANGES at the 0.15 threshold; a delta of 0.14994 rounds to 0.1499 and yields COMMENT. This rule is part of the `DecideVerdict` GoDoc contract and MUST be covered by boundary fixture tests (see tasks.md group 2.4).

**Threshold direction**: `vibe-check diff` uses inclusive `≥` for its threshold comparisons whereas `vibe-check analyze` uses strict `>` for its `--max-*` flags. This asymmetry is intentional: a regression of exactly the threshold amount is already too much for entropy enforcement, so it must trigger REQUEST_CHANGES. This distinction MUST be documented in the `DecideVerdict` GoDoc.

**Nil/empty contract**: `ComputeDelta` and `DecideVerdict` MUST handle nil or empty inputs without panicking. If either input graph is nil, `ComputeDelta` returns a `GraphDelta` with the unreliable/partial-measurement flag set — so `DecideVerdict` yields COMMENT, never a false APPROVE — while keeping its error-less signature. Two empty-but-non-nil graphs compare equal, and `DecideVerdict` on a zero-value `GraphDelta` returns APPROVE. These contracts MUST be covered by table tests (nil base → unreliable → COMMENT, nil pr → unreliable → COMMENT, empty-vs-empty → APPROVE, zero `GraphDelta` → APPROVE).

**Tighten-only overrides**: Threshold-override flags (`--max-instability-delta`, `--max-distance-delta`, `--max-lcom-delta`, `--max-new-package-lcom`) are TIGHTEN-ONLY. Any override value looser than the protected default (e.g. a larger max-instability-delta than 0.15, or a `--max-new-package-lcom` value above 12) MUST be rejected with exit 2 and a diagnostic to standard error. This prevents callers from weakening protected quality gates.

**Entropy direction**: The `GraphDelta` payload MUST carry an `EntropyDirection` field computed deterministically as: `degrading` when any REQUEST_CHANGES trigger fired; `improving` when at least one metric delta is negative AND no metric delta is positive above the 1e-4 rounding noise AND no trigger fired; `stable` otherwise (no material change, or offsetting improvements and regressions that fire no gate). Because both `improving` and `stable` map to APPROVE, this field is reporting-only and never affects the verdict; `design.md` documents the identical rule.

**Added/removed packages in thresholds**: Packages present in only one graph MUST NOT produce a spurious metric delta and MUST NOT contribute to the instability, distance, or LCOM delta threshold gates — no base entry exists to diff. A package present only in the PR graph is judged instead by the new-package LCOM gate: its ABSOLUTE LCOM4 MUST be less than the new-package LCOM threshold (default 12), unless the move/rename exemption applies. A package present only in the base graph contributes to no gate.

#### Scenario: Improvement or stability yields APPROVE

- **WHEN** every package's instability, distance, and LCOM are unchanged or reduced and no new cycle is introduced
- **THEN** the verdict is APPROVE

#### Scenario: New cycle forces REQUEST_CHANGES

- **WHEN** the PR introduces a new cycle even though all numeric metrics are otherwise stable
- **THEN** the verdict is REQUEST_CHANGES and the reasons name the new cycle

#### Scenario: Instability increase at the threshold triggers REQUEST_CHANGES

- **WHEN** a package's instability increases by exactly 0.15 (the default threshold, which rounds to 0.1500 at 4 decimal places)
- **THEN** the verdict is REQUEST_CHANGES and the reasons name that package and its instability delta

#### Scenario: Instability increase just below the threshold yields COMMENT

- **WHEN** the largest instability increase after rounding to 4 decimal places is 0.1499, no distance increase reaches 0.20, no LCOM increase reaches 2, and no new cycle is introduced
- **THEN** the verdict is COMMENT

#### Scenario: Distance increase boundary is inclusive

- **WHEN** a package's distance from the main sequence increases by exactly 0.20 while a separate run increases it by only 0.19
- **THEN** the 0.20 case yields REQUEST_CHANGES and the 0.19 case yields COMMENT

#### Scenario: LCOM increase boundary is inclusive

- **WHEN** a package's LCOM increases by exactly 2 while a separate run increases it by only 1
- **THEN** the 2 case yields REQUEST_CHANGES and the 1 case yields COMMENT

#### Scenario: New package at the LCOM threshold triggers REQUEST_CHANGES

- **WHEN** the PR graph introduces a new package whose absolute LCOM4 is exactly 12 (the default threshold) and no removed counterpart is paired with it
- **THEN** the verdict is REQUEST_CHANGES and the reasons carry a new-package reason naming the package, its LCOM4, and the threshold

#### Scenario: New package below the LCOM threshold passes the gate

- **WHEN** the PR graph introduces a new package whose absolute LCOM4 is 11 and no other gate fires
- **THEN** the new package contributes no REQUEST_CHANGES reason

#### Scenario: Renamed package with stable LCOM4 is exempt

- **WHEN** a package is renamed between the graphs and its LCOM4 grows by less than the LCOM threshold (default 2) over its removed counterpart
- **THEN** the move/rename exemption applies and the new-package gate does not fire

#### Scenario: Moved package whose LCOM4 regressed beyond the delta still triggers

- **WHEN** a new package paired with a removed counterpart has an LCOM4 that exceeds the counterpart's by the LCOM threshold (default 2) or more
- **THEN** the move/rename exemption does not apply and the verdict is REQUEST_CHANGES with a new-package reason naming the counterpart and the LCOM delta

#### Scenario: Nil or empty input produces a safe result

- **WHEN** `ComputeDelta` is called with a nil base or nil PR argument, or `DecideVerdict` is called with a zero-value `GraphDelta`
- **THEN** the function returns a documented empty result or APPROVE respectively and does not panic

#### Scenario: Tighten-only override is enforced

- **WHEN** a caller passes a threshold-override flag value that is looser than the protected default (e.g. `--max-instability-delta 0.30`)
- **THEN** the command exits with code 2 and writes a diagnostic to standard error without emitting any verdict payload

#### Scenario: New-package threshold override is tighten-only

- **WHEN** a caller passes `--max-new-package-lcom 13` (looser than the protected default 12) or a negative value
- **THEN** the command exits with code 2 and writes a diagnostic to standard error without emitting any verdict payload

#### Scenario: Entropy direction is degrading when a trigger fires

- **WHEN** the computed delta contains at least one REQUEST_CHANGES-triggering condition
- **THEN** the `EntropyDirection` field in the output payload is `degrading`

#### Scenario: Entropy direction is improving when metrics net-improve

- **WHEN** all deltas are negative or zero and no trigger fires
- **THEN** the `EntropyDirection` field in the output payload is `improving`
