# Tasks

## 1. Delta computation (landed in PR #244)

- [x] 1.1 Record a new-package entry for every added package carrying its import path and absolute LCOM4, and suppress the list on unreliable input. Verify: `metrics/newpackage_test.go` `TestComputeDelta_NewPackagesPairing` and `TestComputeDelta_UnreliableSuppressesNewPackages`.
- [x] 1.2 Pair each entry with at most one removed package via identical last import-path element, then package name, then the exported/abstract/lines fingerprint. Verify: `TestComputeDelta_NewPackagesPairing` covers all three keys and the 1:1 guarantee.

## 2. Verdict gate (landed in PR #244)

- [x] 2.1 Fail a new package whose absolute LCOM4 is greater than or equal to `MaxNewPackageLCOM` (default 12, inclusive) with a `new-package-lcom` reason naming the module, its LCOM4, and the threshold. Verify: `TestDecideVerdict_NewPackageLCOM` and the `cmd/vibe-check` end-to-end test (`new-package-lcom: new module "example.com/np/sprawl" lcom 30 >= threshold 12`).
- [x] 2.2 Exempt a paired package whose LCOM4 grew less than `MaxLCOMDelta` (default 2) over its removed counterpart; keep the exemption entropy-neutral. Verify: move/rename cases in `TestDecideVerdict_NewPackageLCOMTightened`.
- [x] 2.3 Order new-package reasons after per-module reasons and force entropy direction `degrading` when a new package fails. Verify: `TestDecideVerdict_NewPackageReasonsFollowModuleReasons`.
- [x] 2.4 Accept the tighten-only `--max-new-package-lcom` flag (0–12; values above 12 or negative exit 2 with a stderr diagnostic) and forward it through the reusable structural gate. Verify: CLI flag tests and the `reusable_structural_gate.yml` input forwarding.

## 3. Documentation and spec alignment

- [x] 3.1 Update README, CHANGELOG, AGENTS.md, and the divisor-entropy agent asset (source and embedded copy) for the new gate. Verify: PR #244 diff.
- [x] 3.2 Land this `diff-command` spec delta so the governing spec matches the implemented gate. Verify: `openspec validate diff-gate-new-packages` passes.
- [x] 3.3 CI parity: `go build ./...`, `go vet ./...`, `go test -race -count=1 ./...`, coverage ratchet, `golangci-lint run ./...`. Verify: all exit 0 on the PR branch.
