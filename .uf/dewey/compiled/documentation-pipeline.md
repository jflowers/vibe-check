---
topic: documentation-pipeline
tier: draft
compiled_at: 2026-12-15T12:27:14Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - documentation-pipeline-20261030T200459-jay-flowers
  - documentation-pipeline-20261030T200505-jay-flowers
  - documentation-pipeline-20261031T193051-jay-flowers
  - documentation-pipeline-20261031T222142-jay-flowers
  - documentation-pipeline-20261031T222144-jay-flowers
  - documentation-pipeline-20261031T222146-jay-flowers
---

# documentation-pipeline

## Track the two documentation gates separately

For user-facing changes to Vibe-Check, list two separate follow-up obligations in the spec: a current-repo documentation issue for the AGENTS.md documentation gate and a website-sync issue in `unbound-force/website` for the constitution’s Website Documentation Sync gate. [documentation-pipeline-20261030T200459-jay-flowers]

Use repository-qualified references for both issues: a bare issue number cannot verify either obligation, and one listed alongside same-repo issues usually denotes the local issue, leaving website sync untracked. [documentation-pipeline-20261030T200459-jay-flowers] Prior designs such as goreleaser-release-automation and reusable-structural-gate established the convention of explicitly identifying the website issue, for example `unbound-force/website#336`, or requiring in the spec that the issue exist. [documentation-pipeline-20261030T200459-jay-flowers]

## Inventory documentation before writing the task

When a change affects supported languages, architecture layers, or roadmap phases, use the goreleaser-release-automation design’s “Documentation Impact” section as a model: inventory every section that makes a claim about the changed capability before scoping the `tasks.md` documentation task. [documentation-pipeline-20261030T200505-jay-flowers] For the ripwire adapter, that inventory needed to cover more than the project-structure listing: the AGENTS.md Project Overview, the Layer-2 description naming goadapter as the only adapter, the RFC phasing that still placed Python in P2 and TypeScript/JavaScript in P3, and the README opening and Usage section all made claims that needed review. [documentation-pipeline-20261030T200505-jay-flowers]

For CLI behavior or scope changes, explicitly inventory Cobra command and root `Short` and `Long` descriptions, flag help, and package doc comments alongside AGENTS.md, CHANGELOG.md, and README.md. [documentation-pipeline-20261031T193051-jay-flowers, documentation-pipeline-20261031T222144-jay-flowers] The formal gates do not enumerate embedded CLI help, so the Curator must triage the gap before the Scribe takes ownership of the help content. [documentation-pipeline-20261031T193051-jay-flowers] In PR #75, `vibe-check analyze` gained Python and TypeScript auto-detection and ripwire-backed routing, but the command and root descriptions still presented the tool as Go-only; documentation task 8.5 covered the repository docs but omitted those strings and the package comment in `main.go`. [documentation-pipeline-20261031T193051-jay-flowers, documentation-pipeline-20261031T222144-jay-flowers] Help that contradicts the README violates content.md VB-004 just as a stale narrative section does. [documentation-pipeline-20261031T222144-jay-flowers]

## Verify old claims and new contract fields

Before calling a capability expansion documented, search the entire repository for the old scope claims, check whether tests or golden files assert those strings, and fix the stale documentation and contract surfaces in one commit. [documentation-pipeline-20261031T222142-jay-flowers] Include files outside the original diff when the behavior change makes their text false, as PR #75 did for `root.go` and `main.go`. [documentation-pipeline-20261031T222142-jay-flowers]

Search the canonical contract artifact for every newly serialized field rather than relying on green tests from a lenient, hand-written validator. [documentation-pipeline-20261031T222142-jay-flowers] In PR #75, the Go model emitted `provenance.sourceTool*` fields that were not declared in the closed input object in `modulegraph.schema.json`, so the published schema rejected them even though the repository tests passed. [documentation-pipeline-20261031T222142-jay-flowers]

## Keep external-tool pins authoritative

Do not duplicate the exact ripwire version and commit in Cobra help: the authoritative pin lives in `pinnedRipwireVersion` and `pinnedRipwireCommit` in `internal/ripwireadapter/version.go`, and the missing-binary error already interpolates those values and is checked by `cli_ripwire_test.go`. [documentation-pipeline-20261031T222146-jay-flowers] Keep `Short` a one-line summary without the pin, and use `Long` either to say that a pinned, validated build is required and point readers to the error output and README for the exact version, or to interpolate the pin from an adapter accessor when constructing the command. [documentation-pipeline-20261031T222146-jay-flowers]
