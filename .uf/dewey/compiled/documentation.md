---
topic: documentation
tier: draft
compiled_at: 2026-12-15T12:26:47Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - documentation-20261029T155404-jay-flowers
  - documentation-20261029T181232-jay-flowers
  - documentation-20261030T173310-jay-flowers
  - documentation-20261031T193055-jay-flowers
  - documentation-20261031T234617-jay-flowers
  - documentation-20261031T234624-jay-flowers
  - documentation-20261101T001906-jay-flowers
  - documentation-20261101T002546-jay-flowers
  - documentation-20261101T143240-jay-flowers
---

# documentation

## Describe the behavior that ships

When documenting a scanner’s recognition limit, say what the tool does when it fails to recognize an entry, and use domain terms consistently with the surrounding section [documentation-20261029T155404-jay-flowers]. In vibe-check’s init registration docs, flow-collection entries were outside the presence check’s contract, so init treated the agent as absent and inserted a duplicate block-style entry alongside the flow entry [documentation-20261029T155404-jay-flowers]. The README’s “triggers no registration” phrasing reversed that behavior: registration was the insertion act, not the recognition step [documentation-20261029T155404-jay-flowers].

When a PR lands scaffolding and its consumer in sequence, sweep the scaffolding’s GoDoc before merge and replace task-sequencing comments with descriptions of what the code does at HEAD [documentation-20261031T193055-jay-flowers]. In vibe-check PR #75, `guard.go` still said the guard was uncalled and its wiring was pending, although `assembly.go` already called `zeroCouplingGuard` and forced partial status; trusting the comment could lead a maintainer to wire the guard twice [documentation-20261031T193055-jay-flowers].

## Verify documentation scope and tracking

Before accepting a CI-only or repo-internal documentation exemption for a new binary under `cmd/`, inspect `.goreleaser.yaml` or the release workflow’s build matrix to see what actually ships, and confirm that the README covers the shipped surface [documentation-20261030T173310-jay-flowers]. In vibe-check’s coverage-ratchet change, the only release build was `./cmd/vibe-check` with ID `vibe-check`, so `cmd/coverage-ratchet` stayed out of the installation surface and did not require a README update, a documentation issue, or website sync [documentation-20261030T173310-jay-flowers]. If a glob or multi-build configuration instead ships the new binary, the README and website-sync obligations apply [documentation-20261030T173310-jay-flowers].

Record each PR-declared carry-forward documentation inaccuracy as a normal review finding at the severity warranted by its impact, then verify that the cited tracking issues both exist and explicitly list the deferred fix [documentation-20261029T181232-jay-flowers]. In vibe-check PR #65, issue #63 and unbound-force/website#344 were open and cross-linked, but #63 did not name the inverted README sentence about flow collections, so the finding needed to recommend adding the fix to #63 rather than claim it was already tracked [documentation-20261029T181232-jay-flowers]. A declared, tracked MEDIUM inaccuracy in an existing user-facing sentence warrants **APPROVE WITH ADVISORIES** when the learning is captured and the issue trail exists; the Curator gate blocks on missing documentation or missing tracking issues [documentation-20261029T181232-jay-flowers].

## Turn design promises into tasks

Search `design.md` for documentation commitments such as “noted in the README” or “documented in,” and verify that each has a task [documentation-20261101T002546-jay-flowers]. Check Non-Goals, risk mitigations, and rejected alternatives as well as Decisions and What Changes: the task list is derived from the latter two, so a promise elsewhere can be missed [documentation-20261101T002546-jay-flowers]. In vibe-check’s init scaffolding change, a Non-Goals bullet promised to document the root-only manifest assumption as a README limitation, but the proposal’s documentation list and the tasks omitted it, and the README never gained the entry [documentation-20261101T002546-jay-flowers].

Derive `AGENTS.md` task scope from the documentation gate’s named surfaces—project structure, conventions, and build commands—not just from a rename-reference list [documentation-20261101T002546-jay-flowers]. The init scaffolding task covered the structure listing but left the Build & Test Commands init flag comment and the Layer-3 init description stale; the earlier init registration change had updated all three [documentation-20261101T002546-jay-flowers].

## Sweep related surfaces before closing a fix

When correcting a version, constant, capability description, or flag list, search the entire repository for the old wording before closing the feedback item [documentation-20261031T234617-jay-flowers, documentation-20261031T234624-jay-flowers]. Check README prose, examples and reference tables, `AGENTS.md`, docs, and specs, including files already edited for another reason [documentation-20261031T234617-jay-flowers, documentation-20261031T234624-jay-flowers]. In vibe-check PR #75, the CLI help moved to ModuleGraph schema 1.3, matching the schema constant and committed goldens, but the README’s Output prose and example JSON and three `AGENTS.md` references still said 1.2 [documentation-20261031T234617-jay-flowers]. The same fix layer broadened CLI help to “Go, Python, and TypeScript” while the README still described a “tool for Go,” and listed `--max-duplication` in help but not in the README’s Flags table [documentation-20261031T234617-jay-flowers].

For a load-bearing proper noun, establish the canonical spelling from production code and search separately for each plausible insertion or transposition variant; look-alike forms may not substring-match one another [documentation-20261101T001906-jay-flowers]. In vibe-check PR #75, production resolved `ripwire`, the design and task files carried `riprewire`, and a test helper and its lookup self-test agreed on `ripewire` despite claiming to use the production name [documentation-20261101T001906-jay-flowers]. CI stayed green because production-path tests used a wrapper with the canonical name, so assert the helper’s naming contract against the production constant rather than testing the helper against itself [documentation-20261101T001906-jay-flowers].

When adapter-specific metric semantics change, update five surfaces together: the universal type’s GoDoc, the README metric and flag tables, the CHANGELOG entry, the adapter package’s `doc.go` sourcing matrix, and the testdata golden-notes convention ledger [documentation-20261101T143240-jay-flowers]. Start with the universal type’s GoDoc because fixture notes, test rationales, and adapter docs inherit its definition [documentation-20261101T143240-jay-flowers]. The `TotalLines` correction in vibe-check PR #75 distinguished ripwire’s physical lines from Go’s significant lines and documented zero for config-only modules as a measured count, not a sentinel for “could not be determined” [documentation-20261101T143240-jay-flowers]. The fix aligned all five surfaces with the fixture counts: 95/16/16/1 for Python and 0/60/16/16 for TypeScript [documentation-20261101T143240-jay-flowers].
