# Spec Delta

## ADDED Requirements

### Requirement: Commit SHA population

`vibe-check analyze` SHALL populate `provenance.input.commitSHA` with the
full git commit SHA resolved at the analyzed path whenever git metadata
resolves, regardless of whether `--store` is set. `branch` remains
`--store`-gated, and `--no-provenance` continues to omit the entire
`provenance` object. When git resolution fails for any reason, `commitSHA`
MUST be omitted (never an empty string) without aborting the analysis,
matching the `branch` field's "omitted when unknown" convention.

#### Scenario: commitSHA populated without --store

- **WHEN** `vibe-check analyze` runs inside a git repository without `--store`
- **THEN** the emitted graph's `provenance.input.commitSHA` equals
  `git rev-parse HEAD` at the analyzed path

#### Scenario: branch stays --store-gated

- **WHEN** `vibe-check analyze` runs inside a git repository without `--store`
- **THEN** `provenance.input.branch` is omitted while `commitSHA` is present

#### Scenario: Outside a git repository

- **WHEN** the analyzed path is not a git repository
- **THEN** `provenance.input.commitSHA` is omitted and the analysis otherwise
  succeeds

#### Scenario: Unborn HEAD omits commitSHA without failing

- **WHEN** the analyzed path is a git repository whose HEAD is unborn (a
  freshly `git init`-ed directory with no commits)
- **THEN** `provenance.input.commitSHA` is omitted (not emitted as an empty
  string) and the analysis otherwise completes normally

### Requirement: Schema version 1.4

The `ModuleGraph` schema version SHALL be incremented from `"1.3"` to `"1.4"`
as a backward-compatible additive change: `provenance.input` declares its
optional `commitSHA`, `branch`, `sourceTool`, `sourceToolVersion`, and
`sourceToolCommit` string fields. The `schemaVersion` enum SHALL accept
`"1.0"` through `"1.4"`; documents written by older versions remain valid
inputs. This requirement supersedes the capability's stale "Schema version
1.2" requirement (see REMOVED Requirements).

#### Scenario: JSON output carries schema version 1.4

- **WHEN** `vibe-check analyze` emits a graph
- **THEN** the output JSON contains `"schemaVersion": "1.4"`

#### Scenario: Older schema versions remain readable

- **WHEN** a `ModuleGraph` document declaring `"schemaVersion": "1.3"` (or
  `"1.0"` through `"1.2"`) is validated
- **THEN** validation succeeds

#### Scenario: Schema declares provenance shape truthfully

- **WHEN** the 1.4 `modulegraph.schema.json` is inspected
- **THEN** it declares the optional top-level `provenance` object property,
  rejects unknown properties (`additionalProperties: false`), and declares
  the five optional `provenance.input` string fields — so real `--store`
  and ripwire output validates

## MODIFIED Requirements

### Requirement: Provenance field shape

The `provenance` object SHALL contain the following fields:

- `producer` (string): the producing tool name, the constant `"vibe-check"`.
- `version` (string): the tool version from build info / ldflags.
- `generatedAt` (string): an RFC3339 UTC timestamp.
- `input` (object): input identity with `path` (string, the analyzed path),
  `modulePath` (string, the resolved module path), and the optional fields
  `commitSHA` (string, the full git commit SHA at analysis time, populated
  whenever git metadata resolves), `branch` (string, the git branch name,
  populated only with `--store`), `sourceTool` (string),
  `sourceToolVersion` (string), and `sourceToolCommit` (string) — the
  external-analyzer identity fields populated by adapters that source
  metrics externally.

#### Scenario: Producer field is vibe-check
- **WHEN** `vibe-check analyze` emits a `provenance` object
- **THEN** `provenance.producer` MUST equal `"vibe-check"`

#### Scenario: GeneratedAt is RFC3339 UTC
- **WHEN** `vibe-check analyze` emits a `provenance` object
- **THEN** `provenance.generatedAt` MUST parse as an RFC3339 timestamp in UTC

#### Scenario: Input identity is populated
- **WHEN** `vibe-check analyze /path/to/project` is invoked against a Go module
  resolving to module path `example.com/mymod`
- **THEN** `provenance.input.path` MUST be the analyzed path and
  `provenance.input.modulePath` MUST be `example.com/mymod`

#### Scenario: commitSHA is part of input identity

- **WHEN** `vibe-check analyze` runs inside a git repository
- **THEN** `provenance.input.commitSHA` carries the full commit SHA of the
  analyzed revision

Previously: `input` carried only `path` (string, the analyzed path) and
`modulePath` (string, the resolved module path); the `commitSHA`, `branch`,
and `sourceTool*` fields were emitted by the Go model (or by adapters) but
were undeclared in the requirement.

### Requirement: Provenance validation

`metrics.Validate` SHALL accept an optional `provenance` object when present. If
`provenance` is present, the validator SHALL require `producer` and `version` to be
strings and `input` to be an object with string `path` and `modulePath` fields. The
validator SHALL additionally type-check the optional `input` fields `commitSHA`,
`branch`, `sourceTool`, `sourceToolVersion`, and `sourceToolCommit` as strings
when present, and SHALL accept `schemaVersion` values `"1.0"` through `"1.4"`.
A malformed `provenance` value SHALL fail validation.

#### Scenario: Valid provenance accepted
- **WHEN** a `ModuleGraph` with a well-formed `provenance` object is validated
- **THEN** validation MUST succeed

#### Scenario: Malformed provenance rejected
- **WHEN** a `ModuleGraph` whose `provenance` is a string or array is validated
- **THEN** validation MUST fail

#### Scenario: Non-string commitSHA rejected

- **WHEN** a `ModuleGraph` whose `provenance.input.commitSHA` is a number is
  validated
- **THEN** validation MUST fail

Previously: The validator required `producer` and `version` to be strings
and `input` to be an object with string `path` and `modulePath` fields, and
failed on a malformed `provenance` value; the optional
`commitSHA`/`branch`/`sourceTool*` input fields were not type-checked.

## REMOVED Requirements

### Requirement: Schema version 1.2

**Reason**: The main `provenance-metadata` spec still carried this
requirement as current even though the live schema had already advanced to
`1.3` (the add-code-duplication-detection bump never synced this
capability's main spec), and this change supersedes both with schema version
`1.4`. Because requirement identity is by name, leaving the `1.2`
requirement in place alongside the added "Schema version 1.4" requirement
would leave the post-archive main spec self-contradictory; removing it here
lets `openspec archive` sync the capability in the same pass.

**Removed text**: The `ModuleGraph` schema version SHALL be bumped from
`"1.1"` to `"1.2"` as a backward-compatible additive change. The
`schemaVersion` enum SHALL accept `"1.0"`, `"1.1"`, and `"1.2"`. The schema
SHALL declare an optional `provenance` object property and continue to
reject unknown properties (`additionalProperties: false`).
