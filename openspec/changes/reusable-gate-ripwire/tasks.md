# Tasks

## 1. Reusable gate

- [x] 1.1 Add the `language` and `ripwire-version` inputs and the Language step (design D1). Verify: `actionlint` passes, and the step's script, run locally, picks go for the repo root, python for the Python fixture and a `pyproject.toml` project, typescript for the TypeScript fixture and a markerless tree with more `.ts`/`.tsx` than `.py`, go for an empty tree, and exits 2 for `language: rust`.
- [x] 1.2 Run `actions/setup-go` only for Go, and provide ripwire for Python and TypeScript (design D2). Verify: `actionlint` passes; the header documents languages and the trust model (D3).
- [x] 1.3 Build ripwire from its tag and cache it, since the Linux release assets are stamped `-dev` (redhat-et/ripwire#1110). Verify: a local build of `v0.7.0` reports `ripwire 0.7.0 … built_from=5a3df049e`; on this PR the Python dogfood builds it, `analyze` accepts it and the gate passes.

## 2. init --ci

- [x] 2.1 Add the Python and TypeScript markers to `manifestAdapters` and reword `noManifestNotice`. Verify: `go test -race -count=1 ./internal/scaffold` passes, including a new table test that each marker suppresses the notice.

## 3. Dogfood and docs

- [x] 3.1 Add `structural-gate-dogfood-python` to `ci.yml` (design D4). Verify: `actionlint` passes; the job runs green on this change's PR.
- [x] 3.2 README CI integration (inputs table, "Python and TypeScript callers") and a CHANGELOG entry. Verify: every new input is in the table.
- [x] 3.3 File the documentation issue for the CI-integration guide (#210).

## 4. Integration verification

- [x] 4.1 CI parity: `go build ./...`, `go vet ./...`, `go test -race -count=1 ./...`, the coverage ratchet, `golangci-lint run ./...`, `actionlint`. Verify: all exit 0.
