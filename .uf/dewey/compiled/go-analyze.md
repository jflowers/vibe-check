---
topic: go-analyze
tier: draft
compiled_at: 2026-12-28T00:26:34Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - go-analyze-20260829T215310-jay-flowers
  - go-analyze-20260829T215315-jay-flowers
  - go-analyze-20260829T215326-jay-flowers
  - go-analyze-20260829T215336-jay-flowers
  - go-analyze-20260831T152549-jay-flowers
  - go-analyze-20260831T152802-jay-flowers
  - go-analyze-20260831T163216-jay-flowers
  - go-analyze-20260831T163321-jay-flowers
  - envoy-review-20260831T152907-jay-flowers
  - envoy-review-20260831T163518-jay-flowers
  - go-modules-20261101T002540-jay-flowers
  - provenance-20261030T200523-jay-flowers
  - shell-tooling-20261029T155438-jay-flowers
---

# go-analyze

## Coupling metrics

Compute efferent coupling (Ce) as `len(pkg.Imports)`: count standard-library, third-party, and module-internal imports [go-analyze-20260829T215310-jay-flowers]. Afferent coupling (Ca) counts only module-internal dependents because external consumers are not observable [go-analyze-20260829T215310-jay-flowers]. Document this asymmetry in code comments and assert it explicitly in tests [go-analyze-20260829T215310-jay-flowers].

The initial implementation filtered out standard-library imports because those packages had `Module==nil`, and tests encoded the wrong behavior even though spec review had already identified the requirement [go-analyze-20260829T215310-jay-flowers, go-analyze-20260829T215336-jay-flowers]. The code review council should verify the implementation and test expectations against the spec rather than treating passing tests as proof of alignment [go-analyze-20260829T215310-jay-flowers].

## Package loading and LCOM4

Use `NeedTypesInfo` in addition to `NeedName|NeedImports|NeedTypes|NeedSyntax|NeedModule` when loading packages with `go/packages` [go-analyze-20260829T215326-jay-flowers]. The connected-component LCOM4 algorithm depends on knowing which struct fields each method accesses; `types.Info.Selections` supplies the information needed to resolve those accesses reliably [go-analyze-20260829T215326-jay-flowers].

In `internal/goadapter/lcom.go:99`, `resolveReceiverType` assumes that the operand of `*ast.StarExpr` is an `*ast.Ident`, but a receiver such as `*S[T]` has an `*ast.IndexExpr` operand [go-analyze-20260831T152549-jay-flowers]. The failed assertion makes the resolver return an empty string, silently dropping the method from `computeLCOM4` and corrupting the metric [go-analyze-20260831T152549-jay-flowers]. Existing fixtures use only plain pointer receivers, leaving the value-receiver and generic branches untested; Gaze ranked this the branch’s highest-CRAP gap at 27.0 with 33.3% line coverage [go-analyze-20260831T152549-jay-flowers]. Add fixtures or table-driven `go/parser` tests for `T`, `T[P]`, `*T[P]`, and `*T[P1,P2]`, then make the `*ast.StarExpr` branch recurse into `*ast.IndexExpr` and `*ast.IndexListExpr` operands [go-analyze-20260831T152549-jay-flowers]. This is a metric correctness issue under the deterministic, correct computation mandate in `AGENTS.md`, not just a coverage gap [go-analyze-20260831T152549-jay-flowers].

## Cobra exit codes

Keep process termination in `main()` and return an `exitCodeError` from Cobra’s `RunE` instead of calling `os.Exit()` in the handler [go-analyze-20260829T215315-jay-flowers]. Define `exitCodeError struct { code int; err error }` with `Error()` and `Unwrap()`, then extract the exit code with `errors.As` in `main()` [go-analyze-20260829T215315-jay-flowers]. The `RunAnalyze` testable entry point (AP-002) returns the exit code in its result struct, and the Cobra layer wraps it for `main()` [go-analyze-20260829T215315-jay-flowers]. This preserves deferred cleanup for signal handling and context cancellation and makes the full Cobra execution path testable [go-analyze-20260829T215315-jay-flowers].

Envoy verified that exit codes `0/1/2` agree across the spec, design, help, and implementation, and that JSON is written to stdout before threshold checks [envoy-review-20260831T152907-jay-flowers, envoy-review-20260831T163518-jay-flowers].

## Subprocess and adapter boundaries

Allow only `GOPATH`, `GOROOT`, `GOMODCACHE`, `GOPROXY`, `GONOSUMCHECK`, and `GOMOD` through the sanitized `go/packages` environment; exclude `GOFLAGS` because it can inject flags into `go list` subprocesses, including `-toolexec` [go-analyze-20260829T215326-jay-flowers]. The regression test `TestPackageEnvAllowlist_ExcludesInjectionVectors` locks down the exact membership and size of `packageEnvAllowlist` [go-analyze-20260831T163321-jay-flowers].

At the `ExternalAdapter` response boundary, validate first and then decode into Go types with `json.Decoder.DisallowUnknownFields()`; this two-layer check resolved the schema enforcement finding [go-analyze-20260831T163321-jay-flowers]. In `metrics/validate.go`, `moduleNumber` checks numeric types, bounds instability, abstractness, and distance to `[0,1]`, and requires nonnegative values for `ca`, `ce`, `lcom`, `exportedTypes`, and `abstractTypes` [go-analyze-20260831T163321-jay-flowers]. Standalone `metrics.Validate()` still accepts fractional values for integer fields such as `ca`, `ce`, and `lcom`; the adapter’s typed decode rejects them because the destination fields are Go integers [go-analyze-20260831T163321-jay-flowers]. The decoder in `metrics/external.go` rejects unknown fields while recognizing fields promoted from the embedded `Module`, and it leaves the `extensions` map open as the schema intends [go-analyze-20260831T163321-jay-flowers].

Do not treat standalone `metrics.Validate` as JSON Schema enforcement: when provenance is present, `validateProvenance` requires nonempty strings for `provenance.input.path` and `modulePath` but tolerates extra fields inside `input`, where `modulegraph.schema.json` sets `additionalProperties:false` [provenance-20261030T200523-jay-flowers]. New language adapters must define what `modulePath` means outside Go or their provenance-enabled graphs will fail validation [provenance-20261030T200523-jay-flowers]. Optional provenance input fields can pass the Go validator without a schema update, as `CommitSHA` and `Branch` did in architectural-drift-tracking, but external schema validators will reject those fields [provenance-20261030T200523-jay-flowers].

The adversary re-review approved the change with three low, non-blocking caveats: `NewExternalAdapter` does not validate `binaryPath`, which comes from trusted caller configuration and is not wired to the CLI; `go/packages` can execute code during analysis, so the intended use is self-analysis of trusted code; and recursive Tarjan `strongConnect` has no depth guard for pathological graphs [go-analyze-20260831T163321-jay-flowers].

## Go module dependencies

A `go.sum` entry with only a `/go.mod` checksum records the module metadata used for minimal version selection, not the checksum of the module’s source zip [go-modules-20261101T002540-jay-flowers]. Adding a direct import, even a test-only one, can fetch the zip and add its full `h1:` checksum without changing the version in `go.mod` [go-modules-20261101T002540-jay-flowers]. When reviewing a “no new module downloads” claim, check for the full checksum with `grep '^<module> <version> h1:' go.sum`; the presence of the `/go.mod` line alone is not enough [go-modules-20261101T002540-jay-flowers].

## Review practices

The go-analyze council review took two iterations across spec and code review and showed why distinct review roles matter: Guard caught the Ce definition error, Adversary caught the `GOFLAGS` allowlist risk, SRE caught the reproducibility problem with `golangci-lint` set to `version: latest`, and Tester caught missing `errors.Is` checks for wrapped context errors and missing `Warning` field assertions [go-analyze-20260829T215336-jay-flowers].

## Shell tooling

When using `sed` to replace identifiers that share a prefix, match the longest names first or enforce a word boundary, then grep the transformed output for leftover fragments from each identifier family before compiling [shell-tooling-20261029T155438-jay-flowers]. Replacing `capabilitiesFixtureMissing` before `capabilitiesFixtureMissingScopes` produced `fixture(t, "capabilities-missing.yaml")Scopes` and a Go composite-literal syntax error three functions later [shell-tooling-20261029T155438-jay-flowers]. On macOS, use `tail -c 1 | od -c` to check for a trailing newline because `cat -A` is unavailable [shell-tooling-20261029T155438-jay-flowers].

## Documentation and release gates

For `opsx/go-analyze`, which shipped the user-facing `vibe-check analyze` CLI and the first working adapter, content work already had tracking issues: #18 for README and changelog, #19 for the blog, and #22 for the tutorial [go-analyze-20260831T152802-jay-flowers]. All three were tracked by title prefix and had `labels: []`, so `gh issue list --label docs` returned nothing even though the issues existed [go-analyze-20260831T152802-jay-flowers, go-analyze-20260831T163216-jay-flowers]. Before filing a new content issue, search by title as well as label, verify that the labels exist and are applied, and check that the existing issue covers the current user-facing surface [go-analyze-20260831T152802-jay-flowers].

The initial doc review found that #18 still described a library install with `go get` and omitted the CLI and threshold flags; the changelog work was done, but the README work was not [go-analyze-20260831T152802-jay-flowers]. The verification review found the blocking issue resolved: the root `README.md` documents `go install github.com/zero-dot-force/vibe-check/cmd/vibe-check@v0.1.0`, `analyze [path]`, all six analysis flags plus `--version`, and exit codes `0/1/2` [go-analyze-20260831T163216-jay-flowers]. It also documents JSON schema version 1.1, the `go.interfaceWidth` and `go.interfaceProximity` extensions, `metrics/modulegraph.schema.json`, package-versus-module terminology, known limitations, and the Apache 2.0 license [go-analyze-20260831T163216-jay-flowers]. `CHANGELOG.md` has a `0.1.0` entry dated 2026-08-31 with Added and Changed sections, Keep a Changelog and SemVer conventions, and compare links [go-analyze-20260831T163216-jay-flowers]. The review also confirmed identifier-first GoDoc for every exported symbol in the CLI files, satisfying TD-007 [go-analyze-20260831T163216-jay-flowers].

Envoy initially requested changes because first-run errors named the cause without suggesting a fix, despite the requirement in `analyze-command/spec.md:52`, and because the first public release lacked a README and a pointer to its JSON contract [envoy-review-20260831T152907-jay-flowers]. Envoy approved on re-review after the README was added and all four first-run failure paths gave actionable guidance: check for Go source and a `go.mod` when no packages are found; try `go build ./...` and `go mod download` when loading fails entirely; verify that the path is a valid Go module directory; and run `go mod init` if the module file is missing [envoy-review-20260831T163518-jay-flowers].

The proposal was corrected from `analyze [packages...]` to `analyze [path]` to match the shipped single-directory CLI, which uses a fixed `./...` load pattern [envoy-review-20260831T152907-jay-flowers, envoy-review-20260831T163518-jay-flowers]. The README correctly describes that limitation, but the design still advises users to scope analysis to specific packages rather than `./...`, which the CLI cannot do [envoy-review-20260831T163518-jay-flowers]. Use “package” in human-readable Go CLI messages while preserving `ModuleGraph`, `modules[]`, and `warnings[].module` as public schema terms [envoy-review-20260831T152907-jay-flowers]. The README now explains that a JSON module represents a Go package, but its explanation does not cover the remaining stderr messages that say `VIOLATION: module %q` [envoy-review-20260831T163518-jay-flowers].

Cobra’s `--version` output format matches the design, but the README and design overstate what the fallback can report [envoy-review-20260831T163518-jay-flowers]. For a versioned `go install` without linker flags, `runtime/debug` supplies `Main.Version` but not `vcs.revision` or `vcs.time` for a module-cache build, so the output is `vX (commit none, built unknown)` [envoy-review-20260831T163518-jay-flowers]. Follow the changelog’s narrower wording: the reported version stays meaningful, but commit and build date are not guaranteed [envoy-review-20260831T163518-jay-flowers].

The curator approved the in-tree documentation, but the issue labels and stale #18 body remained unresolved, and `tasks.md` Section 9 still had no README task even though the README shipped [go-analyze-20260831T163216-jay-flowers]. Website documentation sync and GoReleaser/release automation had no tracking issues despite being listed as pre-merge TODOs, and the `v0.1.0` tag and release needed verification outside the tree because the install command and changelog link depend on them [go-analyze-20260831T163216-jay-flowers].

The shipped README omits the unsubstantiated claim that no other open-source tool computes the Martin metrics suite for Go [go-analyze-20260831T152802-jay-flowers, go-analyze-20260831T163216-jay-flowers]. Before publishing the blog or reusing claims from `AGENTS.md`, fact-check the competitive wording against tools such as goda and go-arch-lint rather than repeating it from #19 [go-analyze-20260831T163216-jay-flowers].

Envoy confirmed that the absolute “no single OSS tool” claim was removed from all shipping Markdown and that `AGENTS.md` now says “few OSS tools compute for Go” [envoy-review-20260831T163518-jay-flowers]. For a first public release, check that the README covers installation, usage, limitations, the JSON contract, and its stability posture; verify that first-run errors suggest fixes, terminology is consistent, and no public file makes an unverified competitive claim [envoy-review-20260831T152907-jay-flowers].
