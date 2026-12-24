# Spec Delta

## ADDED Requirements

### Requirement: Input Identity Verification

The command SHALL refuse the delta when both inputs provably describe
different modules, and SHALL fail closed when a caller-supplied
`--expect-base-sha` or `--expect-pr-sha` value does not match the
corresponding input's `provenance.input.commitSHA`. An identity refusal
exits 2 with a diagnostic on standard error and no payload on standard
output, after schema validation and before any delta computation (full
gate order: Fail-Closed Ordering).

#### Scenario: Mismatched module paths refused

- **WHEN** both inputs carry `provenance` with a non-empty
  `provenance.input.modulePath` and the two values differ
- **THEN** the command exits 2, writes a diagnostic naming both module paths
  to standard error, and emits no payload

#### Scenario: Expected commit SHA satisfied

- **WHEN** `--expect-base-sha` and/or `--expect-pr-sha` is set and the
  corresponding input's `provenance.input.commitSHA` equals the expected
  value
- **THEN** the command computes the delta and reports the verdict normally

#### Scenario: Expected commit SHA mismatch refused

- **WHEN** an expectation flag is set and the corresponding input's
  `provenance.input.commitSHA` differs from the expected value
- **THEN** the command exits 2, writes a diagnostic showing the expected and
  found values, and emits no payload

#### Scenario: Expected commit SHA missing refused

- **WHEN** an expectation flag is set and the corresponding input lacks
  `provenance` or `provenance.input.commitSHA`
- **THEN** the command exits 2 with a diagnostic stating the commit identity
  could not be verified, and emits no payload — an explicit expectation is
  never silently skipped

### Requirement: Expectation Flag Validation

An expectation value SHALL be a full 40-character lowercase hexadecimal git
commit SHA — the form `git rev-parse` produces and the agent already
resolves. Abbreviated SHAs MUST NOT be accepted or canonicalized: a
non-empty expectation that is not a 40-character lowercase hexadecimal
string is rejected at flag validation — exit 2 with a diagnostic naming the
flag and the format violation, no payload — before either input file is
read. An unset (empty) flag disables that side's check.

#### Scenario: Invalid expectation format refused

- **WHEN** `--expect-base-sha` or `--expect-pr-sha` is set to a value that is
  not a 40-character lowercase hexadecimal string (for example an
  abbreviated SHA)
- **THEN** the command exits 2 with a diagnostic naming the offending flag and
  the expected 40-character hexadecimal format, reads no input files, and
  emits no payload

### Requirement: Fail-Closed Ordering

The command's refusal gates SHALL run in a fixed order: expectation flags are
format-validated at flag validation, before either input file is read;
each input is then read and schema-validated on unmarshal; the identity
checks of Input Identity Verification run after schema validation and
before any delta computation. No refusal path reorders these gates.

#### Scenario: The format gate is the first refusal path

- **WHEN** a caller passes a non-40-hex expectation flag together with
  inputs that would also fail the identity checks
- **THEN** the expectation-format refusal fires first — before either
  input file is read — and the identity checks are never reached

### Requirement: Skipped-Check Warning

When an identity check cannot fire — either input omits `provenance` or
`provenance.input.modulePath` and no expectation flag covers that side —
the command SHALL compute the delta normally (the backward-compatibility
fallback for `--no-provenance` output and pre-1.2 snapshots) and SHALL
emit a warning on standard error naming the skipped check. A skipped
check is never silent, but it is also never a refusal.

#### Scenario: Absent provenance does not block the delta

- **WHEN** either input omits `provenance` or `provenance.input.modulePath`
  (for example `--no-provenance` output or a pre-1.2 snapshot) and no
  expectation flag is set for that side
- **THEN** the module-identity check cannot fire; the command computes the
  delta normally and emits a warning on standard error naming the skipped
  check

## REMOVED Requirements

None — this change adds requirements without removing or modifying any
existing requirement of the capability.
