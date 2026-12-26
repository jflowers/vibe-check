# Spec Delta: scaffold-language-neutral-assets

## ADDED Requirements

### Requirement: Language-neutral agent and command assets

The agent and command assets that `vibe-check init` deploys SHALL describe Go, Python and TypeScript projects. They SHALL take the project identity from `provenance.input.modulePath`, SHALL pass `vibe-check analyze` a directory, never a package pattern, and SHALL end in a newline.

#### Scenario: Assets deployed into a Python repository

- **WHEN** `vibe-check init` runs in a repository with a `pyproject.toml` and no `go.mod`
- **THEN** no deployed asset describes the target as a Go codebase or resolves the project from `go.mod` alone

#### Scenario: Trend agent invokes analyze

- **WHEN** the trend agent runs snapshot-store or trend-report mode
- **THEN** it passes `.` to `vibe-check analyze`, not `./...`

### Requirement: Valid Dewey usage in the trend agent

The trend agent SHALL store snapshots under a Dewey category that Dewey accepts (`reference`), SHALL treat its own search as the only duplicate check, and SHALL report pruned snapshots for manual cleanup rather than claim to remove them.

#### Scenario: Retention enforcement

- **WHEN** retention-enforce mode classifies a snapshot as pruned
- **THEN** the agent lists it for manual cleanup and does not report it as removed

### Requirement: Per-analyzer security model

The divisor-entropy and trend agents SHALL state that Go analysis runs the target's build tooling and is limited to trusted refs, and that Python and TypeScript analysis runs only the pinned ripwire binary and vibe-check's own parse. For Python and TypeScript, running on fork pull requests SHALL be permitted only with a read-only token, no secrets, and no persisted checkout credentials.

#### Scenario: Python fork pull request in the reusable gate

- **WHEN** the reusable gate runs on a Python fork pull request with `contents: read`
- **THEN** the agents' security sections permit it, and they still forbid Go fork pull requests

### Requirement: Reporter rejects flag-shaped directories

The reporter SHALL reject a directory argument that begins with `-`.

#### Scenario: Leading dash

- **WHEN** `/vibe-check summary -h` is invoked
- **THEN** the reporter rejects the argument before running any command
