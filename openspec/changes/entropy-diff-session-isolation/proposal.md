# Proposal

## Why

The `divisor-entropy` agent can report a verdict for the wrong PR. Its prompt
tells it to run `vibe-check analyze --output <base.json>` and
`--output <pr.json>` without saying **where** those files live, so the model
 picks fixed, predictable paths (`/tmp/base.json`, `/tmp/opencode/base.json`).
When `analyze` fails it writes nothing, and `vibe-check diff` then happily reads
whatever an earlier session — a different PR, a different repo — left at those
paths. This happened on 2026-12-23: every `analyze` in a review session failed,
yet `diff` returned `REQUEST_CHANGES` with an `internal/dispatch` LCOM delta
computed from two files dated two days earlier, from work on a different PR.
On another machine a `diff` listed packages from `unbound-force/gaze`. Nothing
in the current prompt prevents a stale-input verdict from reaching a posted
review (issue #194).

## What Changes

- **Per-run workspace isolation (agent asset).** The `divisor-entropy` agent
  prompt creates a fresh, uniquely-named scratch directory via
  `mktemp -d /tmp/vibe-entropy.XXXXXXXXXX` at the start of every run, places
  the base worktree and both analyze outputs inside it, and removes the whole
  directory at the end of the run — success, degraded, or failure — along with
  the worktree. Two reviews on the same machine never share output files.
- **Fail-stop before diff (agent asset).** If either `analyze` run exits with
  a code other than 0 or 1 (exit 2 is the canonical tool failure; a killed
  or crashed process yields another), the agent MUST NOT run `vibe-check
  diff`; it reports the degraded verdict (COMMENT) with the failure
  attributed to the base or PR side. The predicate keys on the exit code
  because the agent's allowlist has no file-read primitive and `analyze`
  writes its output atomically after every error path, so exit 0/1
  guarantees a complete file. An exit code 1 (threshold violations) still
  writes a valid graph and does NOT stop the delta workflow; partial-build
  degradation (`Status`/`Warnings`) is enforced by `diff` itself, which
  reads those fields and forces COMMENT with the unreliable flag — the
  agent passes that verdict through unmangled.
- **Allowlist additions (agent asset).** The `bash` allowlist grows from nine
  to eleven entries, adding exactly `mktemp -d /tmp/vibe-entropy.XXXXXXXXXX`
  (an exact literal — the agent runs precisely this command) and
  `rm -rf /tmp/vibe-entropy.??????????` (exactly ten `?`, one per template
  `X`). Under OpenCode's documented whole-value wildcard matching (`*`
  matches zero or more characters including `/` and spaces; `?` matches
  exactly one character), the ten-`?` pattern matches only a single argument
  of exactly the mktemp suffix length — a second path argument or any longer
  string is denied — so cleanup stays bounded to `/tmp` (the repo, the home
  directory, and system paths need an eleven-plus-character suffix). The
  bounded residual (a crafted `..` suffix reaching `/tmp` itself) is
  enumerated in the design and mitigated in workflow by validating the
  captured `mktemp` output before the `rm` runs.
- **Commit-SHA provenance verification passed by the agent.** The agent passes
  the base and PR SHAs it resolved to `vibe-check diff` via new
  `--expect-base-sha` / `--expect-pr-sha` flags, so the tool itself — not
  prompt logic — refuses graphs that were not produced from those commits.
- **`diff` refuses mismatched inputs.** `vibe-check diff` exits 2 with no
  payload when both inputs carry `provenance.input.modulePath` and the values
  differ (two different modules), and fail-closes on `--expect-*-sha`
  mismatch or absent commit SHA. Checks that cannot fire (missing provenance)
  are skipped for backward compatibility, with a standard-error warning
  naming the skipped check so the bypass is never silent.
- **`analyze` always populates `commitSHA`.** `provenance.input.commitSHA` is
  resolved from git whenever the analyzed path is a git repository,
  independent of `--store` (which continues to add `branch`). This makes the
  commit-identity checks usable by any consumer, not only drift-tracking
  snapshots. **BREAKING** for strict JSON-Schema consumers only:
  `modulegraph.schema.json` did not declare `commitSHA` (or `branch`,
  `sourceTool`, `sourceToolVersion`, `sourceToolCommit`) in
  `provenance.input` even though the Go model emits them; the schema is
  corrected and the schema version bumps `1.3` → `1.4` (additive).
- **Embedded/deployed asset sync.** The embedded source of truth
  (`internal/scaffold/assets/agents/divisor-entropy.md`) and the deployed copy
  (`.opencode/agents/divisor-entropy.md`) are updated together; the committed
  scaffold drift test enforces byte-identity.

## Capabilities

### New Capabilities

<!-- None: every behavior change lands in an existing capability. -->

### Modified Capabilities

- `divisor-entropy-agent`: the delta workflow gains a per-run isolated
  workspace and a workspace-path validation rule (new requirements), the
  base worktree and cleanup are re-scoped to
  that workspace, analyze failure stops the run before `diff`, and the bash
  allowlist requirement's set-equality contract grows to eleven entries.
- `diff-command`: new requirements — input identity verification,
  expectation flag validation, a fixed fail-closed gate order, and a
  skipped-check warning. `diff` refuses two graphs from different
  modules, verifies each input's commit SHA against optional
  `--expect-base-sha` / `--expect-pr-sha` expectations (40-character
  hexadecimal values validated at flag parse, before inputs are read),
  exiting 2 with no payload on refusal; when identity verification cannot
  fire (missing provenance), the delta proceeds with a standard-error
  warning naming the skipped check.
- `provenance-metadata`: `provenance.input` gains the CLI-populated
  `commitSHA`/`branch` and adapter-populated `sourceTool*` fields; `analyze`
  populates `commitSHA` unconditionally when git metadata resolves (new
  requirement); the ModuleGraph schema version bumps `1.3` → `1.4` with the
  input fields declared (new requirement), and the capability's stale
  "Schema version 1.2" requirement — left behind when the live schema
  advanced without the main spec being synced — is removed.
- `snapshot-storage`: the snapshot-format requirement's schema pin moves
  from the stale `v1.2` to `v1.4`, and the `--store` enrichment requirement
  is superseded so its outside-a-git-repo scenario states the
  omitted-when-unknown contract (absent `commitSHA`/`branch` keys, never
  empty strings — matching the Go model's `omitempty` tags) instead of the
  contradictory empty-string expectation. Both are modified requirements;
  the code change itself lands in the provenance-metadata work.

## Impact

- `internal/scaffold/assets/agents/divisor-entropy.md` (embedded source of
  truth) and `.opencode/agents/divisor-entropy.md` (deployed copy, kept in
  sync by the scaffold drift test).
- `metrics/graph.go` (`ProvenanceInput` documentation),
  `metrics/modulegraph.schema.json` (schema `1.4`, `provenance.input`
  properties), `metrics/validate.go` (accept `1.4`; type-check new input
  fields), plus a pure input-identity check helper in `metrics/`.
- `cmd/vibe-check/analyze.go` (always populate `commitSHA`; `--store` help
  text) and `cmd/vibe-check/diff.go` (`--expect-base-sha`/`--expect-pr-sha`
  flags, identity refusal before delta computation).
- Tests and fixtures: `cmd/vibe-check/analyze_test.go` (schema `1.4`
  assertion, commitSHA population), `cmd/vibe-check/diff_test.go` +
  `cmd/vibe-check/testdata/diff/` (identity-refusal fixtures),
  `metrics/validate_test.go`, `internal/scaffold/scaffold_test.go` (drift
  test enforces the updated asset).
- Documentation: `README.md` (analyze provenance/`--store` semantics, diff
  flags, schema version), `CHANGELOG.md`, agent asset prose. User-facing
  change: a documentation issue MUST be filed per the AGENTS.md
  documentation gate before PR merge.
- `AGENTS.md`: the Project Structure `modulegraph.schema.json` pin, the
  `validate.go` accepted-version description, and the Architecture Layer 1
  schema reference move from `1.3` to `1.4` — a structural doc update per
  the AGENTS.md documentation gate.
- CI parity: `go build ./...`, `go test -race -count=1 ./...`,
  `go vet ./...`, and the coverage-floor ratchet per `.github/workflows/ci.yml`.
- Compatibility: snapshots written by older versions (schema `1.0`–`1.3`,
  provenance-less fixtures) remain valid `diff` inputs; `--store` output is
  unchanged in content (commitSHA is now a superset present without the
  flag; the snapshot-storage requirement's degenerate scenarios are
  superseded to state the omitted-when-unknown contract).

## Constitution Alignment

- **Security by Default (V)**: the workspace allowlist entries are shaped so
  cleanup authority is bounded to `/tmp` scratch paths; expectation flags
  fail closed; no read primitive is added to the agent's allowlist —
  enforcement lives in exit codes and tested Go code, not prompt logic.
- **Metric Fidelity (VI)**: a verdict computed from another session's files
  is untrustworthy by construction. Per-run isolation, commit-identity
  checks, and always-populated `commitSHA` make every measurement
  attributable to a specific commit.
- **Observable Quality (III)**: input identity is declared in the schema
  (`provenance.input`), validated, and machine-checkable rather than
  folklore.
- **Autonomous Collaboration (I)**: the agent's artifacts are
  self-describing — a consumer can verify what was measured without
  re-deriving it.
- **Testability (IV)**: identity checks are pure functions in `metrics/`
  with table-driven tests, and the agent-side rules key on observable exit
  codes so the contract is testable end-to-end.

## Content Pipeline Assessment

Explicitly dismissed for this change: the incident narrative (a stale-`/tmp`
`diff` producing a wrong-PR verdict) is internal tooling reliability with no
new user-facing capability to announce. The hardening ships as code, not
prose; the postmortem is future blog material once the fix has been in
production, tracked outside this change.
