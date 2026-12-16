# Design: Exclude generated code from LCOM

## Context

See `proposal.md` §Why. Concrete consumer evidence: a downstream consumer PR at
`a4436ac1924e6270d0c4062cdc74ba5b635e740e # v0.4.1` regenerating
`internal/api/gen/**`. Structural gate failures:

```
- lcom: module "example.com/consumer/internal/api/gen/consumer/v1" delta 49
- lcom: module "example.com/consumer/internal/api/gen/consumer/v1/consumerv1connect" delta 2
- lcom: module "example.com/consumer/internal/dispatch" delta 3
- lcom: module "example.com/consumer/internal/gh" delta 4
- lcom: module "example.com/consumer/internal/hub/hubtest" delta 2
Verdict: REQUEST_CHANGES
```

51 of 58 LCOM units are generated code carrying
`// Code generated .* DO NOT EDIT.` The remaining 7 are real design shifts in
`dispatch`, `gh`, `hubtest` that the consumer wanted the gate to surface.
With committed generated code there was no configuration that could make the
gate pass — every proto regeneration reintroduces the same singleton-component
inflation (each getter touches its own field).

Current LCOM pipeline (`internal/goadapter/lcom.go`):

* `computeLCOM4` → `collectExportedMethods(pkg)` iterates `pkg.Syntax`
  (`[]*ast.File`) collecting exported methods + field sets, then union-find.
* No file-level filtering; generated and hand-written files are indistinguishable.
* `Adapter.Analyze` in `adapter.go` calls `computeLCOM4` for every package that
  has type-checked (`len(pkg.Errors)==0 && pkg.Types != nil`).

Constraints shaping the approach: the gate is a protected quality value
(§Gatekeeping), so loosening `MaxLCOMDelta` is forbidden; the change is a
planning artifact only (no code), and `gofmt` / deterministic output
(§Technical Guardrails) still apply; metric computations must stay deterministic;
adapters implement `metrics.Adapter` via `go/packages` and must not change the
core analysis engine for new languages.

## Goals / Non-Goals

**Goals:**

- Make the structural gate usable on proto-based Go repos that commit generated
  bindings: a mechanical `buf generate` / `protoc` regeneration does not move
  LCOM.
- Preserve the gate's sensitivity to human-authored cohesion changes in the
  same PR (the 7 units in dispatch/gh/hubtest still fire when real).
- Zero configuration for the common case (`// Code generated` header), which is
  what `protoc-gen-go` and `protoc-gen-connect-go` emit.
- Deterministic, testable, minimal surface — one predicate, one filter point,
  no new CLI or workflow inputs.

**Non-Goals:**

- CLI flag / `reusable_structural_gate.yml` exclude patterns (path/package
  globs). Assessed as the strongest rejected alternative (see D1).
- `diff --gate` per-module allowance policy file.
- Skipping metrics other than LCOM (instability/abstractness/distance are not
  structurally inflated by generated accessors in evidence; defer until shown).
- Emitting a warning or count for skipped files (silent skip matches linter
  precedent; follow-up if observability is requested).
- Changing `metrics/`, thresholds, or the gate's verdict logic.

## Decisions

### D1: Generated-file awareness (header match) over exclude patterns and per-module allowances

*Choice:* skip files whose leading comment contains the canonical Go-generated
header `Code generated .* DO NOT EDIT.` when collecting LCOM methods.

*Why it wins:*

| Criterion | Header awareness | Exclude patterns (CLI + workflow input) | Per-module allowance policy |
|-----------|-----------------|-----------------------------------------|-----------------------------|
| Consumer evidence | Matches 51/58 payload exactly; every failing generated file carries the header in the consumer | Would also match, but requires caller to know and maintain the path (`internal/api/gen/**`) | Would allowlist the three generated modules but still requires policy authorship |
| Zero-config | Yes — existing consumers get fix without any change | No — every repo must adopt a flag and workflow input | No — policy file must be created and reviewed |
| Bypass surface | Low: header is emitted by the generator, not by the caller; faking it hides your own file from cohesion review only (you still bypass nothing else) | Higher: a pattern like `**/*.go` could silently exclude hand-written code from LCOM, and review is at the caller's discretion | Highest: per-module allowances could be inflated to rubber-stamp any regression |
| Complexity | One predicate, one call site, no new flags, no workflow schema change | New CLI flag + validation + `reusable_structural_gate.yml` inputs + env-sanitization of patterns + docs | New policy file format, path resolution, tighter/looser semantics, versioning |
| Precedent | `golangci-lint`, `go vet`, `staticcheck`, `go fmt` all recognize the same header per Go `generated` convention; `internal/goadapter/lcom.go` aligns with ecosystem | No Go precedent for vibe-check callers to maintain exclude globs | No precedent in vibe-check; `diff --gate` tighten-only threshold overrides (0.15/0.20/2) already exist for intentional gate tuning |
| Extensibility | Does not preclude adding exclude patterns later as an additive, non-breaking follow-up | Could be added later without removing header logic | Could be added later, but header logic makes it less urgent |

Rejected patterns: adding *both* header awareness and exclude patterns now
would violate §Strategic Architecture (every function and dependency must earn
its place) and §Zero-Waste Mandate. A second exclusion mechanism without
evidence of a repo whose generated files lack the header is premature. The
follow-up is safe: header skip remains correct and the flag becomes additive.

Rejected per-module allowances: the gate already has tighten-only threshold
overrides (`max-instability-delta` etc.). A second policy layer for per-module
deltas would duplicate gatekeeping with stricter review requirements and create
policy-file rot (checked-in allowances that outlive the refactor they blessed).
The consumer's real signal (dispatch/gh/hubtest, 7 units) should fire; an
allowance that hid *those* would be wrong, and the 51 generated units should
not be allowed — they should not be measured.

### D2: Header contract = `// Code generated` *and* `DO NOT EDIT` in the package clause

The Go `generated` convention (used by `go vet`'s generated check and
`golangci-lint`'s `exclude-generated` preset) is: file is generated if it
contains the token sequence `Code generated` and `DO NOT EDIT` in a case-sensitive
search of the leading comment before the `package` clause, typically line 1
`// Code generated ... DO NOT EDIT.` (the `protoc-gen-go` form is
`// Code generated by protoc-gen-go. DO NOT EDIT.`).

*Decision:* match any file whose leading comment block (the comments in
`ast.File` preceding the package declaration — `ast.File.Comments` filtered
by position before `Package` keyword, or pragmatically the first 2048 bytes of
source containing both tokens in that order) contains both substrings
`Code generated` and `DO NOT EDIT`. This is intentionally narrower than
`strings.Contains(content, "Code generated")` (would misclassify a hand-written
file that merely mentions code generation in a doc comment) and broader than
requiring exactly line 1 to equal a specific string (protoc variants carry
`by <generator>` between them).

Rejected: `//go:generate`-like build-tag parsing — different signal.
Rejected: file-path heuristics (`*_generated.go`, `*.pb.go`) — fragile and Go
has no standard.

### D3: Filter at `collectExportedMethods`, not by mutating `pkg.Syntax`

*Choice:* `collectExportedMethods(pkg)` (and thus `computeLCOM4`) skips any
`*ast.File` in `pkg.Syntax` that satisfies the generated predicate before
examining declarations. Alternative — filtering `pkg.Syntax` higher up in
`adapter.go` — would also hide generated types from `countTypes` (abstractness)
and duplication, which is *not* desired in this change.

*Why:* narrow blast radius. Only the LCOM graph is affected; `ExportedTypes`/
`AbstractTypes` still count interfaces declared in generated files (they are
real abstractness). If a follow-up wants to exclude generated code from
duplication, it can explicitly extend the filter there. Keeping `pkg.Syntax`
intact upstream preserves the adapter's invariant that every analyzed file
contributes to warnings/status.

Implementation sketch (non-normative — specs are authoritative):

```go
func isGenerated(f *ast.File) bool { /* D2 contract */ }

func collectExportedMethods(pkg *packages.Package) []methodInfo {
    for _, file := range pkg.Syntax {
        if isGenerated(file) { continue }
        // existing decl walk
    }
}
```

`isGenerated` is pure, deterministic, and unit-testable on `*ast.File` fixtures.

### D4: LCOM = 0 when the only remaining methods were generated

After filtering, a package that had exported methods only in generated files
will yield `len(methods)==0` → `computeLCOM4` returns 0. This is the intended
semantics: cohesion of zero human-authored exported methods is trivially
cohesive, matching the existing `Returns 0 if no exported methods exist`
contract. It also means a proto-only package (common: `gen/consumer/v1` has no
hand-written methods) will have stable LCOM=0 across regenerations.

A package with mixed files (e.g., `dispatch`: 3 LCOM from real code + 0 from
generated) keeps only the real 3. The diff gate continues to see real 3.

### D5: No observability change

No new `metrics.Warning` for skipped files; `Status` stays `StatusComplete`.
Rationale: linters skip generated files silently by default, and emitting a
warning would turn into inbox noise on every proto regen. The consumer can
verify the fix by comparing `analyze` snapshots before/after: generated-only
modules drop to LCOM 0.

A follow-up could add an info-level `Warning{Code:"generated-excluded"}`
counting skipped files if operators request it; design does not preclude it.

### D6: Spec shape — new `generated-file-filter` capability + modified `go-adapter`

*New:* `generated-file-filter` owns the header-matching contract and its
interaction with LCOM output (header content, search scope, deterministic
behavior, silence).

*Modified:* `go-adapter`'s `Adapter computes LCOM4` requirement gains a clause:
exported methods declared in generated files SHALL be excluded; mixed and
generated-only scenarios added. This avoids fragmenting LCOM behavior across
capabilities.

`analyze-command` and `diff-command` specs are intentionally not modified in
this change: no flag, no threshold change, no behavior delta. Their existing
scenarios already cover the tighten-only threshold contract that the gate
preserves.

## Risks / Trade-offs

- **[Header spoofing] → Low risk, accepted.** A hand-written file could carry
  the magic comment to hide low cohesion from review. Mitigation: the comment
  is visible in review; only LCOM is affected; the file still contributes to
  `Ca/Ce` and types. The bypass is far narrower than an exclude-pattern flag.

- **[Generated file without header] → Follow-up flag.** Custom generators that
  omit the header remain measured. Mitigation: document as deferred YAGNI;
  evidence shows `protoc-gen-go`/`protoc-gen-connect-go` always emit it.
  Exclude patterns can be added additively if a consumer demonstrates need.

- **[Hand-written file that legitimately contains the token sequence] → Negligible.**
  A doc comment containing `Code generated ... DO NOT EDIT` in the leading
  block is extraordinarily rare; the token sequence is intentionally specific.
  Mitigation: header check is scoped to leading comments before `package`,
  not whole file.

- **[Proto-only package LCOM drops to 0 may surprise reporters] → Documented.**
  Previously such packages inflated LCOM; corrected LCOM 0 is honest. No
  action; snapshots from before/after remain comparable for trending.

- **[Mixed package with generated helper methods] → Correct.** Those methods
  were always noise in cohesion; removing them yields the cohesion of the
  human API, which is the intended signal.

## Migration Plan

1. Implement `isGenerated` + filtered `collectExportedMethods`; add fixtures:
   proto-like generated file with canonical header, mixed package, generated-only.
2. Add GoDoc clarifying LCOM excludes generated files per this design.
3. No CLI/workflow, no schema, no `metrics/` change; snapshot `SchemaVersion`
   stays `1.3`. Existing snapshots remain valid; newer snapshots simply show
   lower LCOM for previously-inflated modules.
4. Rollback: revert the predicate (one call site) — LCOM returns to prior
   values, gate re-breaks for proto repos.
5. Verification: `go test -race -count=1 ./...` and `go vet ./...`; manual
   repro using the consumer evidence (or a synthetic module with a `*.pb.go`
   fixture) asserting `gen` module delta 49 → 0.

## Open Questions

- None that would change specs or tasks. Any header-contract nuance (byte limit,
  leading-comment vs file-content search) is bounded by D2 and can be refined
  in code review without altering the spec deltas.
