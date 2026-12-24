# Spec Delta: go-adapter

## MODIFIED Requirements

### Requirement: Adapter handles total load failure

When `packages.Load` returns zero packages, or returns packages where every package has
load/type errors OR nil type information (i.e., none can be type-checked), the adapter
MUST return an appropriate error rather than an empty or all-zeroed `ModuleGraph`.
When the collected package errors contain a go/types too-new signature — a message
matching `requires newer Go version goX (application built with goY)` — the error MUST
instead explain that the analyzed module requires goX while this vibe-check binary was
built with goY, and advise reinstalling the latest version via
`go install github.com/zero-dot-force/vibe-check/cmd/vibe-check@latest` or using a
prebuilt release binary; the generic `go build ./...` / `go mod download` remediation
MUST NOT be used for that signature.
In a partial build — where at least one package type-checks — individual packages that
have nil type information (`pkg.Types == nil`) MUST instead get ExportedTypes=0,
AbstractTypes=0, LCOM=0, and a warning. Note: when a single package with nil type
information is the only package, this yields the total-load-failure error rather than a
single zeroed-module graph.

#### Scenario: No Go files in target directory

- **GIVEN** a directory that exists but contains no Go files
- **WHEN** `Analyze` is called with that directory
- **THEN** the adapter MUST return an error

#### Scenario: Package with nil type information

- **GIVEN** a multi-package module in which one package fails to type-check (e.g., missing dependency) while at least one other package type-checks
- **WHEN** `Analyze` is called
- **THEN** the adapter MUST set ExportedTypes=0, AbstractTypes=0, LCOM=0 for the failing package, and add a warning with the package path

#### Scenario: Stale binary against a newer module

- **GIVEN** a module whose `go` directive declares a Go version newer than the vibe-check binary's build toolchain, so every package fails type-checking with `package requires newer Go version go1.27 (application built with go1.26)`
- **WHEN** `Analyze` is called
- **THEN** the returned error MUST state that the analyzed module requires a newer Go version than this vibe-check binary was built with, naming the module's required version and the binary's build version
- **AND** the error MUST advise reinstalling the latest version via `go install github.com/zero-dot-force/vibe-check/cmd/vibe-check@latest` or using a prebuilt release binary
- **AND** the error MUST NOT instruct the user to run `go build ./...` or `go mod download`

#### Scenario: Ordinary load failure keeps generic remediation

- **GIVEN** a module in which no package type-checks for a reason other than the too-new signature (e.g., missing dependencies, syntax errors)
- **WHEN** `Analyze` is called
- **THEN** the returned error MUST keep the generic remediation advising `go build ./...` and `go mod download`, with the first package error attached
