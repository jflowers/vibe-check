# Tasks

## 1. Assets

- [x] 1.1 Make the command, reporter, trend agent and divisor-entropy describe Go, Python and TypeScript (design D1–D4), and sync the `.opencode/` mirrors. Verify: every mirror is byte-identical to its embedded asset.
- [x] 1.2 Add `TestEmbeddedAssets_LanguageNeutral`. Verify: it fails on the previous assets (7 errors) and passes on these.

## 2. Docs

- [x] 2.1 Add a CHANGELOG entry.

## 3. Integration verification

- [x] 3.1 CI parity: `go vet ./...`, `go test -race -count=1 ./...`, `golangci-lint run ./...`. Verify: all exit 0.
- [x] 3.2 Run `vibe-check init` from this branch in a Python repository. Verify: the deployed files carry the new text.
