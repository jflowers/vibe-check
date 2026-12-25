# Spec Delta: init-ci-scaffolding

## MODIFIED Requirements

### Requirement: Language-neutral manifest notice

The emitted caller SHALL be language-neutral (passing no `go-version-file` input, so the reusable workflow's default applies), and when none of `go.mod`, `pyproject.toml`, `setup.py`, `setup.cfg` or `tsconfig.json` is at the target root, the command SHALL emit a non-blocking notice that the gate falls back to counting `.py` and `.ts`/`.tsx` files and treats a tree with neither as Go — and still emit the caller workflow.

#### Scenario: No manifest at target root

- **WHEN** `vibe-check init --ci` runs against a directory containing none of the known manifests
- **THEN** the notice is emitted, and the caller workflow is still emitted

#### Scenario: Python or TypeScript manifest at target root

- **WHEN** `vibe-check init --ci` runs against a directory whose root has a `pyproject.toml`, `setup.py`, `setup.cfg` or `tsconfig.json`
- **THEN** no notice is emitted

#### Scenario: Language-neutral caller

- **WHEN** the emitted workflow is inspected
- **THEN** it passes no `go-version-file` input to the reusable workflow
