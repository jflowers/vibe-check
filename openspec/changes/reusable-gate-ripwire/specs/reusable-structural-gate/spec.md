# Spec Delta: reusable-structural-gate

## ADDED Requirements

### Requirement: Caller language selection

The workflow SHALL decide the analyzed language before provisioning anything: from a `language` input naming `go`, `python` or `typescript`, or, for the default `auto`, from the head checkout's `path` in the same order as `analyze` (`go.mod`; `pyproject.toml`, `setup.py` or `setup.cfg`; `tsconfig.json`; then more `.ts`/`.tsx` than `.py` files for TypeScript, more `.py` for Python, a tie for Go). Any other `language` value SHALL fail the job before analysis.

#### Scenario: Python project detected

- **WHEN** the caller's `path` holds a `pyproject.toml` and no `go.mod`
- **THEN** the gate analyzes it as Python

#### Scenario: Unknown language named

- **WHEN** the caller passes `language: rust`
- **THEN** the job fails before any analysis runs

### Requirement: ripwire provisioning for Python and TypeScript

For a Python or TypeScript project the workflow SHALL put on `PATH` a ripwire binary of the release named by a `ripwire-version` input (default `0.7.0`), stamped as that release: restored from the Actions cache, or else built from the release's git tag and cached only once its `--version` line names the release. It SHALL NOT provide ripwire for a Go module.

#### Scenario: Build not stamped as the release

- **WHEN** the build of the tag reports a `--version` line other than `ripwire <version> (…`
- **THEN** the job fails before any analysis runs, and nothing is cached

#### Scenario: Cached build reused

- **WHEN** an earlier run on the same runner OS and arch built the same ripwire version
- **THEN** the gate restores that binary and doesn't build ripwire again

#### Scenario: Python caller analyzed

- **WHEN** a Python project calls the gate with no inputs beyond `version`
- **THEN** ripwire is installed, both revisions are analyzed and `diff --gate` decides the job

## MODIFIED Requirements

### Requirement: Go toolchain provisioning

For a Go module, the workflow SHALL provision a Go toolchain satisfying the caller module's `go.mod` before analysis, via a `go-version-file` input (default `go.mod`), because `analyze` forces `GOTOOLCHAIN=local` and never downloads a toolchain itself. For a Python or TypeScript project it SHALL NOT provision Go.

#### Scenario: Caller go.mod satisfied

- **WHEN** the caller module's `go.mod` declares a Go version
- **THEN** that version is installed before the analysis steps run

#### Scenario: No Go for Python

- **WHEN** the analyzed language is Python or TypeScript
- **THEN** no Go toolchain setup step runs

### Requirement: Dogfood consumer in vibe-check CI

vibe-check's own CI SHALL consume the reusable workflow on pull requests as an end-to-end smoke test, for the repository's Go module and for its Python fixture, additive to the existing build-from-source self-gate, which SHALL remain unchanged and authoritative.

#### Scenario: Dogfood job on pull requests

- **WHEN** a pull request opens against vibe-check
- **THEN** a CI job consumes the reusable workflow end-to-end via a same-repo `uses:` reference

#### Scenario: Python dogfood on pull requests

- **WHEN** a code pull request opens against vibe-check
- **THEN** a CI job consumes the reusable workflow with `path: internal/ripwireadapter/testdata/python`, installing ripwire instead of Go

#### Scenario: Self-gate preserved

- **WHEN** the dogfood jobs are added
- **THEN** the existing `structural-gate.yml` build-from-source gate continues to run with its fork guard, thresholds, and report step unchanged
