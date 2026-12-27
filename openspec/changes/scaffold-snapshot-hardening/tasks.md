# Tasks

## 1. Assets

- [x] 1.1 Port the snake-eyes#84 fixes into the reporter, trend agent and divisor-entropy (design D1–D4), keeping them language-neutral, and sync the `.opencode/` mirrors. Verify: every mirror is byte-identical to its embedded asset.
- [x] 1.2 Add `TestEmbeddedAssets_SnapshotHardening`. Verify: it fails on the previous assets (29 errors) and passes on these.

## 2. Docs

- [x] 2.1 Add a CHANGELOG entry.

## 3. Integration verification

- [x] 3.1 CI parity: `go vet ./...`, `go test -race -count=1 ./...`, `golangci-lint run ./...`. Verify: all exit 0.
- [x] 3.2 Run `vibe-check init` from this branch in snake-eyes. Verify: the deployed files differ from snake-eyes' hardened copies only in snake-eyes-specific details.
