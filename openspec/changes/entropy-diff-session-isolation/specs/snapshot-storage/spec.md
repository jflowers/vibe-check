# Spec Delta

## MODIFIED Requirements

### Requirement: Snapshot format is Dewey-compatible ModuleGraph

The `--store` output SHALL be valid ModuleGraph JSON per schema v1.4 — the
schema version current after this change's provenance-metadata bump — so the
`mx-f-architecture-trend.md` agent can store it in Dewey via
`dewey_store_learning` using `modulePath` and `generatedAt` as the storage
key. Snapshots written by older schema versions remain valid inputs to every
consumer that validates against the schema's accepted-version enum.

Previously: The requirement pinned the `--store` output to schema v1.2, the
version current when the architectural-drift-tracking change shipped; the
live schema has since advanced, and this change's bump to v1.4 supersedes
the stale pin so the capability stops contradicting the provenance-metadata
capability.

#### Scenario: --store output validates against ModuleGraph schema

- **GIVEN** the `vibe-check` binary is installed
- **WHEN** user invokes `vibe-check analyze --store -o snap.json ./...`
- **THEN** the output `snap.json` validates against `metrics/modulegraph.schema.json` v1.4

### Requirement: analyze --store enriches output with snapshot metadata

When invoked with the `--store` flag, `vibe-check analyze` SHALL include
snapshot-specific metadata in the `provenance` envelope of the ModuleGraph
JSON output: `branch` (the `--store`-gated field this flag exists to add)
and `commitSHA` (populated whenever git metadata resolves, with or without
`--store`, per the provenance-metadata capability's Commit SHA population
requirement). The standard `producer`, `version`, `generatedAt`, and
`input.modulePath` fields remain present. Fields whose values cannot be
resolved follow the provenance-metadata capability's omitted-when-unknown
contract: outside a git repository, `commitSHA` and `branch` are omitted
from the `provenance.input` object entirely — their keys are absent, never
present with empty-string values. `modulePath` is a required string per
provenance validation and stays present-and-empty when the Go module path
cannot be resolved, alongside the existing resolution warning.

Previously: The requirement asserted that outside a git repository the
`--store` output carries `commitSHA` and `branch` set to empty strings —
wording that predates and contradicts the provenance-metadata capability's
omitted-when-unknown contract for those fields (the Go model's `omitempty`
tags already omit them). The scenarios below supersede the empty-string
expectations so both capabilities state one convention for the same
degenerate state; the in-repo, missing-go.mod, and flag-additivity
scenarios carry over unchanged.

#### Scenario: analyze --store includes commit and branch

- **GIVEN** the `vibe-check` binary is installed
- **AND** the current directory is a git repository on branch `main` with HEAD at `abc123`
- **WHEN** user invokes `vibe-check analyze --store -o snap.json ./...`
- **THEN** the output `snap.json` contains a `provenance` object with `commitSHA` equal to `abc123`, `branch` equal to `main`, and `modulePath` equal to the Go module path

#### Scenario: analyze --store outside a git repo

- **GIVEN** the `vibe-check` binary is installed
- **AND** the current directory is not a git repository
- **WHEN** user invokes `vibe-check analyze --store -o snap.json ./...`
- **THEN** the output `snap.json` contains a `provenance` object whose
  `input` omits `commitSHA` and `branch` entirely — the keys are absent,
  never present with empty-string values — and whose `modulePath` equals
  the Go module path

#### Scenario: analyze --store with missing go.mod

- **GIVEN** the `vibe-check` binary is installed
- **AND** the current directory is a git repository but contains no `go.mod` file
- **WHEN** user invokes `vibe-check analyze --store -o snap.json ./...`
- **THEN** the output `snap.json` contains a `provenance` object with `modulePath` set to an empty string
- **AND** a warning is emitted indicating that the Go module path could not be resolved

#### Scenario: --store flag is additive

- **GIVEN** the `vibe-check` binary is installed
- **WHEN** user invokes `vibe-check analyze --no-provenance --store ./...`
- **THEN** the `--no-provenance` flag takes precedence; no provenance object is included (matching existing behavior)

## REMOVED Requirements

None — the requirements above are modified in place; nothing is removed
from the capability.
