# Spec Delta: toolchain-currency

## Purpose

Guarantees that however a vibe-check binary is obtained — module-version `go install`, a prebuilt release download, or a checkout build — its build toolchain is current enough to type-check present-day Go modules, and that the install documentation tells users which sources are current and what to do when a binary is not.

## ADDED Requirements

### Requirement: Module go directive keeps installs toolchain-current

The module's `go` directive in `go.mod` MUST be at least `1.27.0`, so a module-version `go install` cannot silently build vibe-check with a toolchain too old to type-check current Go modules. The `toolchain` directive and the analyze command's forced `GOTOOLCHAIN=local` subprocess behavior MUST be preserved.

#### Scenario: go install switches to a current toolchain

- **GIVEN** the module's `go` directive is `1.27.0` and its `toolchain` directive is `go1.27.5`
- **WHEN** `go install github.com/zero-dot-force/vibe-check/cmd/vibe-check@<tag>` runs on a host whose default toolchain is older than go1.27 with `GOTOOLCHAIN=auto`
- **THEN** the go command builds with a go1.27-or-newer toolchain, and the installed binary type-checks a target module whose `go` directive is `go 1.27`

#### Scenario: GOTOOLCHAIN=local refuses to build a stale binary

- **GIVEN** the module's `go` directive is `1.27.0`
- **WHEN** the same install runs with `GOTOOLCHAIN=local` and a local toolchain older than go1.27
- **THEN** the install fails with a go.mod version error instead of producing a binary

#### Scenario: Installed binary analyzes a Go 1.27 module

- **GIVEN** a vibe-check binary built from a module whose `go` directive is `1.27.0` (via module-version install or a release build)
- **WHEN** `vibe-check analyze` runs against a target module whose `go` directive declares Go 1.27
- **THEN** the analysis type-checks the target module's packages and does not end in a total load failure

#### Scenario: Analyze still forces GOTOOLCHAIN=local

- **WHEN** the `go` directive is raised
- **THEN** the analyze command's `go/packages` subprocess environment still forces `GOTOOLCHAIN=local` (the hermetic-toolchain behavior is unchanged)

### Requirement: Install docs name current binary sources

The README's Install section MUST present both binary sources — `go install` and the prebuilt release binaries — and MUST explain the toolchain requirement and the stale-binary failure mode with its remediation.

#### Scenario: Release binaries mentioned

- **WHEN** a reader consults the README's Install section
- **THEN** it names the prebuilt release binaries and links the releases page

#### Scenario: Toolchain guidance present

- **WHEN** a reader consults the README's Install section
- **THEN** it states that `go install` requires a Go toolchain at least as new as the module's `go` directive, and that a binary built with an older toolchain fails on newer modules with an error advising reinstall or a release binary

#### Scenario: Install example resolves to a fixed release

- **WHEN** a reader follows the `go install` example in the Install section
- **THEN** the example does not pin a release tag older than the raised `go` directive (no example that reproduces the stale-binary failure)
