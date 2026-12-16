# Tasks

## 1. Generated-file detection predicate and LCOM filter

- [x] 1.1 Implement `isGenerated(*ast.File) bool` in `internal/goadapter/lcom.go` per `generated-file-filter` header contract: inspect leading comments before `package` for both `Code generated` and `DO NOT EDIT` substrings (case-sensitive, in order), return false for non-leading matches. Verify with unit tests on synthetic `*ast.File` fixtures: canonical `protoc-gen-go` header → true, `protoc-gen-connect-go` header → true, leading `Code generated` without `DO NOT EDIT` → false, token in non-leading doc comment → false, no header → false.
- [x] 1.2 Wire the predicate into `collectExportedMethods` to skip generated files before declaration walk, so they contribute zero nodes/edges to the LCOM graph. Verify: `computeLCOM4` on a synthetic package with one generated file declaring three singleton accessors and one human file declaring two cohesive methods returns 1 (generated ignored); a package whose only file is generated returns 0.
- [x] 1.3 Add GoDoc to `lcom.go` documenting that LCOM excludes generated files per `generated-file-filter`, that the computation remains deterministic, and that filtering is per-file (other metrics unaffected). Verify: `go vet ./...` passes and GoDoc renders.

## 2. Fixtures and adapter-level coverage

- [x] 2.1 Add test fixtures under `internal/goadapter/testdata/` for generated-code cases: (a) `generated-only/` — a module/package whose files all carry the canonical header and each export `Get*` accessors (singleton-component shape similar to `internal/api/gen/consumer/v1` in a downstream consumer), (b) `mixed-gen/` — one human file + one generated file in same package, (c) hand-written baseline without header. Verify: fixtures are committed and `go list ./...` includes them.
- [x] 2.2 Extend `internal/goadapter/lcom_test.go` and `adapter_test.go` to assert spec scenarios: generated-only package LCOM 0, mixed package excludes generated methods, hand-written file still measured, proto regeneration (adding accessors to generated file) yields ΔLCOM 0 when diffed against base, and human cohesion regression in `internal/dispatch`-like package still yields ΔLCOM +1. Verify: `go test -race -count=1 ./internal/goadapter -run Test.*LCOM|Test.*Generated` passes.
- [x] 2.3 Run full CI-equivalent verification and assert no regressions: `go test -race -count=1 ./...`, `go vet ./...`, `golangci-lint run ./...` (if configured), and `go run ./cmd/coverage-ratchet --profile coverage.out --floors coverage-floors.json` floors not lowered. Verify: all checks pass; regenerate coverage via `go test -race -count=1 -coverprofile=coverage.out ./...` before ratchet.

## 3. Consumer-evidence validation and documentation

- [x] 3.1 Reproduce the downstream consumer evidence in-repo: construct a synthetic module mimicking `internal/api/gen/consumer/v1` (generated, delta 49) + `consumerv1connect` (generated, delta 2) and assert that after the change those modules' deltas collapse to 0 while a real `dispatch`-like change still surfaces. Verify: a `TestGeneratedDeltaCollapses` integration case passes and documents the 51/58 → 0 reduction alongside the retained 7-unit real signal.

## Workflow follow-up

- Archive the change after review council approval and CI pass.
- Verify the archived result under `openspec/specs/generated-file-filter/` and `openspec/specs/go-adapter/`.
