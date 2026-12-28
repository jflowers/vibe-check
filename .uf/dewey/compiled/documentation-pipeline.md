---
topic: documentation-pipeline
tier: draft
compiled_at: 2026-12-28T00:25:02Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - documentation-pipeline-20261030T200459-jay-flowers
  - documentation-pipeline-20261030T200505-jay-flowers
  - documentation-pipeline-20261031T193051-jay-flowers
  - documentation-pipeline-20261031T222142-jay-flowers
  - documentation-pipeline-20261031T222144-jay-flowers
  - documentation-pipeline-20261031T222146-jay-flowers
  - ci-conventions-20261101T002541-jay-flowers
  - cli-documentation-20261031T222140-jay-flowers
  - cli-documentation-20261031T234615-jay-flowers
  - docs-only-pipeline-20261004T215351-jay-flowers
  - documentation-accuracy-20261031T211436-jay-flowers
  - documentation-accuracy-20261101T001859-jay-flowers
  - documentation-completeness-20261028T015644-jay-flowers
  - documentation-drift-20261101T143236-jay-flowers
  - documentation-pipeline-20261101T172945-jay-flowers
  - documentation-pipeline-20261101T172947-jay-flowers
---

# documentation-pipeline

## Track the two documentation gates separately

For user-facing changes to Vibe-Check, list two separate follow-up obligations in the spec: a current-repo documentation issue for the AGENTS.md documentation gate and a website-sync issue in `unbound-force/website` for the constitution’s Website Documentation Sync gate. [documentation-pipeline-20261030T200459-jay-flowers]

Use repository-qualified references for both issues: a bare issue number cannot verify either obligation, and one listed alongside same-repo issues usually denotes the local issue, leaving website sync untracked. [documentation-pipeline-20261030T200459-jay-flowers] Prior designs such as goreleaser-release-automation and reusable-structural-gate established the convention of explicitly identifying the website issue, for example `unbound-force/website#336`, or requiring in the spec that the issue exist. [documentation-pipeline-20261030T200459-jay-flowers]

## Run the full pipeline for docs-only changes

For docs-only OpenSpec changes, reproduce exactly what CI runs—`go build`, `go vet`, `go test -race`, and `golangci-lint`—even when only Markdown files changed. [docs-only-pipeline-20261004T215351-jay-flowers] A new reference document is user-facing and still needs a `docs:` entry in the unreleased section of the CHANGELOG. [docs-only-pipeline-20261004T215351-jay-flowers] Put the CHANGELOG requirement in the spec and trace it to a task. [docs-only-pipeline-20261004T215351-jay-flowers]

## Inventory documentation before writing the task

When a change affects supported languages, architecture layers, or roadmap phases, use the goreleaser-release-automation design’s “Documentation Impact” section as a model: inventory every section that makes a claim about the changed capability before scoping the `tasks.md` documentation task. [documentation-pipeline-20261030T200505-jay-flowers] For the ripwire adapter, that inventory needed to cover more than the project-structure listing: the AGENTS.md Project Overview, the Layer-2 description naming goadapter as the only adapter, the RFC phasing that still placed Python in P2 and TypeScript/JavaScript in P3, and the README opening and Usage section all made claims that needed review. [documentation-pipeline-20261030T200505-jay-flowers]

For CLI behavior or scope changes, explicitly inventory Cobra command and root `Short` and `Long` descriptions, flag help, and package doc comments alongside AGENTS.md, CHANGELOG.md, and README.md. [documentation-pipeline-20261031T193051-jay-flowers, documentation-pipeline-20261031T222144-jay-flowers] The formal gates do not enumerate embedded CLI help, so the Curator must triage the gap before the Scribe takes ownership of the help content. [documentation-pipeline-20261031T193051-jay-flowers] In PR #75, `vibe-check analyze` gained Python and TypeScript auto-detection and ripwire-backed routing, but the command and root descriptions still presented the tool as Go-only; documentation task 8.5 covered the repository docs but omitted those strings and the package comment in `main.go`. [documentation-pipeline-20261031T193051-jay-flowers, documentation-pipeline-20261031T222144-jay-flowers] Help that contradicts the README violates content.md VB-004 just as a stale narrative section does. [documentation-pipeline-20261031T222144-jay-flowers]

## Verify old claims and new contract fields

Before calling a capability expansion documented, search the entire repository for the old scope claims, check whether tests or golden files assert those strings, and fix the stale documentation and contract surfaces in one commit. [documentation-pipeline-20261031T222142-jay-flowers] Include files outside the original diff when the behavior change makes their text false, as PR #75 did for `root.go` and `main.go`. [documentation-pipeline-20261031T222142-jay-flowers]

Before requesting review on a package that evolved through stub phases, grep its test files for `stub`, `not-implemented`, and `no tests yet`, then rewrite stale comments to describe the current contract and where it is tested, not the implementation schedule. [documentation-accuracy-20261031T211436-jay-flowers] In PR #75, comments still described `Analyze` as an untested stub after production-path coverage landed in `version_test.go`, `assembly_test.go`, and `integration_test.go`. [documentation-accuracy-20261031T211436-jay-flowers]

Search the canonical contract artifact for every newly serialized field rather than relying on green tests from a lenient, hand-written validator. [documentation-pipeline-20261031T222142-jay-flowers] In PR #75, the Go model emitted source-tool fields under `provenance.input`, but that object in `modulegraph.schema.json` was closed and did not declare them, so the published schema rejected the output even though repository tests passed. [documentation-pipeline-20261031T222142-jay-flowers, documentation-pipeline-20261101T172945-jay-flowers, documentation-pipeline-20261101T172947-jay-flowers]

Derive documented JSON paths from marshaled output or round-trip assertions, not from Go field names. [documentation-pipeline-20261101T172945-jay-flowers] In PR #75, the README placed `sourceTool` directly under `provenance`, but the marshal round-trip in `TestValidate_ProvenanceSourceToolFields` showed `sourceTool`, `sourceToolVersion`, and `sourceToolCommit` under `provenance.input`. [documentation-pipeline-20261101T172945-jay-flowers]

When a field’s zero-value meaning changes, inventory and update every description: struct-field GoDoc, the JSON Schema property description, the adapter’s `doc.go` sourcing matrix, the README capability table, and the CHANGELOG entry. [documentation-drift-20261101T143236-jay-flowers] Goldens check values and schema validation checks constraints, but neither catches stale prose in a schema description. [documentation-drift-20261101T143236-jay-flowers] In PR #75, `ModuleResult.TotalLines` was redefined so zero meant a measured count, but `metrics/modulegraph.schema.json` still said zero meant the count could not be determined. [documentation-drift-20261101T143236-jay-flowers]

If a protected file prevents a published contract from matching the output, file a follow-up issue with an owner at PR time, even when the design explicitly defers the change. [documentation-pipeline-20261101T172947-jay-flowers] In PR #75, #85 tracked the `totalLines` description drift, but no issue tracked the more consequential rejection of the provenance fields deferred by D11/R5. [documentation-pipeline-20261101T172947-jay-flowers] Treat advertising the new fields in the README as sufficient to trigger the schema follow-up rather than waiting for an external validator to fail. [documentation-pipeline-20261101T172947-jay-flowers]

## Check CLI wording against actual behavior

When porting prose from a spec or design into CLI help, verify tool names, flag names, and URLs against their canonical sources in code. [cli-documentation-20261031T234615-jay-flowers] In PR #75, misspellings in `design.md` and `tasks.md` carried `riprewire` into the `analyze` help, even though the `internal/ripwireadapter` package path, the `exec.LookPath` target, and the tool’s recorded `--version` output all used `ripwire`. [cli-documentation-20261031T234615-jay-flowers] Use the binary’s self-reported version output as the authority for its name, and grep the repository for the wording you plan to replace before editing; the help tests in this case checked flags and guidance rather than the long description. [cli-documentation-20261031T234615-jay-flowers, cli-documentation-20261031T222140-jay-flowers]

For threshold flags gated by `Flags().Changed()`, document what the command does with a zero-value `Options` struct, not the registered value displayed in `--help`. [documentation-accuracy-20261101T001859-jay-flowers] In PR #75, the README listed `5.0` for `--max-duplication` because that was the registered value, but no check ran without the flag; the row should say `unset (no check)`, like the other threshold rows. [documentation-accuracy-20261101T001859-jay-flowers]

## Keep external-tool pins authoritative

Do not duplicate the exact ripwire version and commit in Cobra help: the authoritative pin lives in `pinnedRipwireVersion` and `pinnedRipwireCommit` in `internal/ripwireadapter/version.go`, and the missing-binary error already interpolates those values and is checked by `cli_ripwire_test.go`. [documentation-pipeline-20261031T222146-jay-flowers] Keep `Short` a one-line summary without the pin, and use `Long` either to say that a pinned, validated build is required and point readers to the error output and README for the exact version, or to interpolate the pin from an adapter accessor when constructing the command. [documentation-pipeline-20261031T222146-jay-flowers]

If help must show the exact pin, expose the enforced version and commit through the adapter rather than hard-coding a second copy; the unexported constants are not directly available to the CLI. [cli-documentation-20261031T222140-jay-flowers]

## Reconcile generated CI guidance with repository rules

When generated consumer CI configuration departs from a mandatory rule in the generating repository, record the deviation in the design: cite the rule, explain the constraint, and show consumers how to reach full compliance. [ci-conventions-20261101T002541-jay-flowers] For Vibe-Check’s `init --ci`, the starter uses a tag-pinned `uses:` reference despite CI-001 and Constitution Principle V requiring commit-SHA pins: the generator can verify that its release tag exists but cannot verify that an arbitrary SHA corresponds to the release. [ci-conventions-20261101T002541-jay-flowers] Consumers can replace the tag with a commit SHA by editing the user-owned file. [ci-conventions-20261101T002541-jay-flowers] Pair the deviation note with a documentation task that reconciles the tag-pinned starter with any nearby README guidance that requires SHA pinning. [ci-conventions-20261101T002541-jay-flowers]

For every consumer-facing Vibe-Check gate, put the enforcement caveat in the section introduction before the first usage snippet, not in a footnote. [documentation-completeness-20261028T015644-jay-flowers] A `REQUEST_CHANGES` verdict fails the check job, but it blocks merges only after an administrator in the consuming repository enables branch protection and marks the job required. [documentation-completeness-20261028T015644-jay-flowers]
