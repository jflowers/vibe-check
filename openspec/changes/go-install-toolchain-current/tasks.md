# Tasks

## 1. Toolchain floor

- [x] 1.1 Raise the `go` directive in `go.mod` from `1.26.0` to `1.27.0`, keeping `toolchain go1.27.5` and everything else in the file untouched. Verify: `grep -E '^(go|toolchain) ' go.mod` shows both lines, `go build ./...` succeeds on the local toolchain, and the hermetic-toolchain guard stays green — `go test -count=1 -run 'TestPackageEnv_ForcesLocalToolchain|TestPackageEnv_HostValueDoesNotLeak' ./internal/goadapter` (design D1; `packageEnv()` itself MUST NOT change)

## 2. Stale-binary error in the Go adapter

- [x] 2.1 Add the TooNew signature detector, the `errToolchainTooOld` sentinel, and the remediation-message builder to `internal/goadapter` (pure functions; the message builder takes the module's and binary's Go versions as parameters, and the adapter supplies `runtime.Version()`, per design D2). Extract the total-load-failure error construction so the dedicated-vs-generic remediation decision is one pure function over the loaded packages, and wire `Adapter.Analyze` to it, wrapping BOTH `errTotalLoadFailure` and `errToolchainTooOld` on the mismatch path. Verify: `gofmt` clean and `go vet ./...` passes.
- [x] 2.2 Add table-driven unit tests (synthetic `packages.Package` values, `TestFirstLoadError` style, TC-006): signature match captures both versions; no-match returns found=false; the TooNew message is found even when it is not the first error; the per-file `file requires newer Go version` variant matches; the mismatch error message names the module version, the binary version, the `go install ...@latest` command, and the releases URL, and does NOT contain `go build ./...` or `go mod download`. Verify: `go test -race -count=1 -run 'TestToolchain' ./internal/goadapter` (name the new tests accordingly) passes.
- [x] 2.3 Keep the existing contracts green: the allbad fixture still yields an error wrapping `errTotalLoadFailure` with the generic remediation and first package error attached (`TestAdapter_TotalLoadFailure`), and the go127 fixture still type-checks under a current toolchain (`TestAdapter_Go127Module`, guarded by `testing.Short`). Add GoDoc on the new sentinel and helpers per CS-004/DR-001. Verify: `go test -race -count=1 ./internal/goadapter` passes.

## 3. Install documentation

- [x] 3.1 Update the README Install section per design D3 and the `toolchain-currency` spec: add the toolchain guidance to the `go install` paragraph (Go 1.27+ toolchain requirement; auto-switch under `GOTOOLCHAIN=auto`, loud failure under `GOTOOLCHAIN=local`; a binary built with an older toolchain fails on newer modules with the dedicated reinstall-or-release-binary error); replace the `@v0.2.0` example pin with `@latest` plus a one-line reproducible-install note; leave the "Pre-built binaries" subsection intact; add one sentence to the Usage section's GOTOOLCHAIN note pointing at the new error. Verify: the `go install` example line parses as a valid command and the three `Install docs name current binary sources` scenarios in the delta spec are individually checkable against the rendered section.
- [x] 3.2 Add a `CHANGELOG.md` entry for the fix (user-facing; AGENTS.md documentation gate). Verify: entry names the raised `go` directive, the new error, and the README change.

## 4. Integration verification

- [x] 4.1 Run the CI-equivalent check set derived from `.github/workflows/ci.yml` (CI parity gate): `go build ./...`, `go vet ./...`, `go test -race -count=1 -coverprofile=coverage.out ./...`, `go run ./cmd/coverage-ratchet --profile coverage.out --floors coverage-floors.json`, `golangci-lint run ./...` (if configured locally), and the Go 1.27 guard rerun — `go test -count=1 -run '^TestAdapter_Go127Module$' -v ./internal/goadapter` reporting `--- PASS`. Verify: all commands exit 0.
- [x] 4.2 Prove the install path end-to-end (acceptance criterion 1): `GOBIN="$(mktemp -d)"; go install ./cmd/vibe-check && go version "$GOBIN"/vibe-check` — the module install path builds a binary whose reported build toolchain is go1.27 or newer; combined with the 2.3 go127 fixture proof, a binary built ≥ go1.27 type-checks a `go 1.27` module. Then, when the local default toolchain is older than go1.27 (as with a mise-managed go1.26.5), also confirm the loud-failure scenario: `GOTOOLCHAIN=local GOBIN="$(mktemp -d)" go install ./cmd/vibe-check` fails with a `go.mod requires go >= 1.27.0` error instead of producing a binary. (The stale-binary message itself is covered by the 2.2 unit tests; no older toolchain is available to fabricate one.) Verify: `go version` on the installed binary reports go1.27+, and the local-mode install refuses.

## Workflow follow-up

- Run `/uf.review-council` before PR submission and resolve any REQUEST CHANGES findings (AGENTS.md council governance); no code changes between APPROVE and PR.
- File a documentation tracker issue per the AGENTS.md documentation gate if any user-facing doc impact is left uncovered by task 3.1 (this change updates the README itself; assess, don't skip).
- Submit the PR from `opsx/go-install-toolchain-current` closing #193 (recorded as `originating_issue` in this change's `.openspec.yaml`); no direct commits to `main`.
- Archive the change after the review requirements are satisfied.
