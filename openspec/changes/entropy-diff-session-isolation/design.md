# Design

## Context

See proposal.md — Why for the incident. Current state that shapes this design:

- The `divisor-entropy` asset (`internal/scaffold/assets/agents/divisor-entropy.md`,
  deployed byte-identically to `.opencode/agents/divisor-entropy.md` and enforced by
  the scaffold drift test) already isolates the base worktree in a unique temp
  directory, but its step 4 says `vibe-check analyze --output <base.json>` /
  `--output <pr.json>` **without saying where** — so the model picks predictable
  paths. Step 6 removes the worktree but not any analyze outputs.
- `vibe-check analyze` writes its output file atomically-late: on any tool
  failure it exits **2 and writes nothing** (context checks and error returns
  precede the write), while threshold violations exit **1 with the graph still
  written**. A failed analyze therefore leaves a previous file untouched, and
  `vibe-check diff` — which reads whatever paths it is given and performs no
  identity checks — happily diffs stale files from another session.
- Provenance already carries identity: `metrics.ProvenanceInput` has `Path`,
  `ModulePath`, and a `CommitSHA` that today is populated **only under
  `--store`** (`analyze.go` gates `resolveGitMetadata` on `opts.Store`).
- `metrics/modulegraph.schema.json` (v1.3) declares
  `provenance.input.additionalProperties: false` with only `path` and
  `modulePath` — even though the Go model also emits `commitSHA`, `branch`
  (under `--store`) and `sourceTool`/`sourceToolVersion`/`sourceToolCommit`
  (ripwire, `assembly.go`). The hand-rolled `metrics.Validate` never enforced
  `additionalProperties`, which is why this drift went unnoticed. A strict
  JSON-Schema consumer rejects real `--store`/ripwire output today.
- The agent's `bash` allowlist is deny-by-default with nine entries; it has no
  `cat`/`jq` — **the agent cannot read the graph files it produces**, only the
  stdout of allowlisted commands.

## Goals / Non-Goals

**Goals:**

- Two reviews on the same machine never share analyze output files, regardless
  of concurrency or of either analyze failing: every run creates a fresh
  `mktemp` workspace (62^10 suffix space), and no fixed or predictable output
  path appears anywhere in the agent's workflow.
- A failed analyze (an exit code other than 0 or 1 on either side) is reported
  as a degraded (COMMENT) review, and `diff` is never invoked over missing or
  stale files.
- The temp workspace (worktree + outputs) is fully removed at the end of every
  run — success, degraded, or failure alike.
- `diff` itself refuses provably mismatched inputs (different modules; commits
  that do not match caller expectations), keeping the check in tested Go code
  per this divisor's established "no in-prompt verification" philosophy.

**Non-Goals:**

- No change to verdict thresholds, `ComputeDelta`, or `DecideVerdict` semantics.
- No change to `--store`'s observable output (it still adds `branch`;
  `commitSHA` becomes a superset present without it).
- No payload/format change to `diff` output beyond the new refusal paths
  (existing goldens for valid pairs must keep passing).
- No new top-level CLI commands and no change to the ripwire adapter's
  provenance population.
- Not hardening `diff` against a user who deliberately diffs two snapshots of
  the same module from arbitrary commits — only against *unintentional*
  mismatch via the opt-in expectation flags.

## Decisions

### D1: Template-based workspace via `mktemp -d /tmp/vibe-entropy.XXXXXXXXXX`

The agent creates its workspace with an explicit template
`mktemp -d /tmp/vibe-entropy.XXXXXXXXXX` rather than bare `mktemp -d`.

- Bare `mktemp -d` honors `$TMPDIR`, which varies by environment (the incident
  environment rooted temp files under `/tmp/opencode`). A fixed template makes
  the workspace path prefix **deterministic** (`/tmp/vibe-entropy.`) and
  environment-independent, so the cleanup allowlist entry can be scoped to that
  prefix instead of a broad `/tmp` wildcard.
- mktemp guarantees per-run uniqueness via the `X` run, satisfying the
  isolation acceptance criterion without any agent-invented path.

Alternatives considered: bare `mktemp -d` + `rm -rf /tmp/*` cleanup (rejected:
TMPDIR-dependent, wide blast radius); agent-chosen paths (status quo — the
bug); a `vibe-check`-managed workspace flag (rejected: new CLI surface for no
additional guarantee over mktemp).

The worktree is created *inside* the workspace
(`<workspace>/base-worktree`) — still outside the repo tree, so no tool
scanning the module picks it up — and both outputs live at
`<workspace>/base.json` / `<workspace>/pr.json`. Cleanup order:
`git worktree remove --force <workspace>/base-worktree`, then
`rm -rf <workspace>`, always executed including failure paths.

### D2: Fail-stop keys on the analyze exit code; partial enforcement is diff's job

The agent treats an analyze run as failed **only** when it exits with a code
other than 0 or 1 (exit 2 is the canonical tool-failure code — nothing was
written; a killed or crashed process yields another non-{0,1} code, which the
same rule catches). Exit 1 (threshold violations, graph still written) is a
successful measurement — absolute ceilings are `analyze --max-*` territory and
explicitly not this divisor's lane. This distinction is spec'd in the Graceful
Degradation delta so the stop rule cannot accidentally fire on a perfectly
diffable graph.

The predicate is exit-code-keyed because the agent's allowlist has no
file-read or file-stat primitive — exit codes are its only observable — and
because `analyze` writes its output file in a single `os.WriteFile` after
every error path, so an exit of 0 or 1 guarantees a complete, readable file
at the requested path. A file that is nonetheless empty or corrupt (external
interference) is caught one layer down by `diff`'s schema validation (exit 2,
no payload), which the agent reports as a degraded run.

Partial-build degradation is likewise enforced one layer down: `diff`
already reads each input's `Status` and `Warnings` and forces COMMENT with
the unreliable flag (the `diff-command` capability's Partial-Build Degraded
Verdict requirement). The agent cannot read those fields and does not try;
it passes diff's verdict through unmangled and reports it as degraded. On
failure of either side the agent skips `diff` entirely and returns its
degraded verdict (COMMENT) with the failure attributed to the base or PR
side. `diff` has no way to detect stale inputs by itself; the only correct
control is to never invoke it without fresh outputs.

### D3: Allowlist additions — an exact literal and a ten-`?` pattern

The allowlist grows from nine to eleven entries:
`mktemp -d /tmp/vibe-entropy.XXXXXXXXXX` and `rm -rf /tmp/vibe-entropy.??????????`.

The OpenCode permission matcher's semantics are documented and this design
depends on them:

- Shell patterns are **whole-value wildcards**: `*` matches zero or more
  characters *including* `/` and spaces; `?` matches exactly one character
  (assumed to include `/` — the docs do not exclude it, so the design
  assumes the weaker guarantee).
- The shell scanner extracts each subcommand of a compound command and checks
  it independently, so `;`/`&&`-chained payloads hit the `"*": "deny"`
  catch-all even when one subcommand is allowlisted.

Threat analysis under those semantics:

- `mktemp -d /tmp/vibe-entropy.XXXXXXXXXX` — an exact literal with no
  wildcard: it matches only that precise command string. `mktemp` creates a
  directory (0700, refuses to overwrite). No destructive surface, no
  argument-injection room.
- `rm -rf /tmp/vibe-entropy.??????????` — exactly ten `?`, one per template
  `X`, matching only a single argument whose suffix is exactly ten
  characters. A second path argument (e.g.
  `rm -rf /tmp/vibe-entropy.foo /etc`) makes the whole value longer than
  the pattern and is denied; traversal to real targets is likewise out of
  reach (`/etc` needs an 11-character suffix, `/home` 12). Because `?` is
  assumed to match `/`, the acknowledged residual is a crafted
  ten-character suffix containing `..` sequences — the worst cases resolve
  to `/tmp` itself (`../../tmp/`) or to two-character top-level paths that
  do not exist on supported platforms. That residual requires a
  precisely-crafted injection and is strictly smaller than the `*` form's
  "any path, any number of arguments"; mktemp randomization makes
  accidental collision impossible, so worst case under prompt injection
  remains deleting *another concurrent run's* disposable scratch directory
  — a cleanup nuisance, not data loss.
- A broad `rm -rf *` (and the trailing-`*` `/tmp/vibe-entropy.*` form) was
  rejected outright: under whole-value matching a trailing `*` authorizes
  arbitrary additional arguments (`rm -rf /tmp/vibe-entropy.foo /etc`
  matches), and the asset's own Security section declares the allowlist a
  load-bearing control.
- Fail-closed property: any command variation the patterns do not match is
  denied and surfaces as a permission error — never silent extra authority.

The asset's Security section is updated to document why the two entries exist
and why they must not be widened — including the accepted ten-`?` residual,
which the agent workflow mitigates by validating the captured `mktemp`
output against `^/tmp/vibe-entropy\.[A-Za-z0-9]{10}$` before interpolating
it into the `rm` command (string validation of its own captured stdout; no
file-read primitive) and by degrading without any fixed-path fallback when
the capture is unusable.

### D4: Identity checks live in `diff`, driven by expectation flags

`RunDiff` gains an identity-verification step after unmarshal and before
`ComputeDelta`; the pure comparison logic lives in `metrics/` (Layer 1,
table-testable) and is invoked by the CLI layer — mirroring how
`ComputeDelta`/`DecideVerdict` are structured. Suggested helper shape:
`VerifyInputIdentity(base, pr *ModuleGraph, expectBaseSHA, expectPRSHA string) error`.

- **Module check (unconditional when knowable):** if both graphs carry
  `provenance.input.modulePath` and the values differ → exit 2, no payload.
  When either side lacks provenance (old snapshots, `--no-provenance` output —
  including the committed `metrics/testdata/entropy` fixtures, which carry no
  provenance) the check cannot fire and diff proceeds.
- **Commit check (opt-in, fail-closed):** new flags `--expect-base-sha` and
  `--expect-pr-sha`. When set, the corresponding graph's
  `provenance.input.commitSHA` must equal the expectation; mismatch or absent
  SHA → exit 2, no payload. An explicit expectation is never silently skipped.

The agent passes the SHAs it already resolves (`git rev-parse --verify
--end-of-options`) to these flags. This is the mechanism that "catches a diff
of the right module with wrong commits": even if a stale file somehow survived
the fail-stop rule, its provenance SHA would not match the resolved SHA and
`diff` itself would refuse.

Alternatives considered: echoing input provenance in the `diff` payload for
the agent to eyeball (rejected: the agent cannot read files, and matching in
prompt is exactly the fragile pattern this divisor avoids); refusing when both
sides carry the *same* SHA (rejected: legitimate same-commit sanity diffs
exist, and the stale-pair case carries two *different* stale SHAs anyway —
only expectation flags catch it).

### D5: `commitSHA` always populated; `branch` stays `--store`-gated

`RunAnalyze` moves the `commitSHA` resolution out of the `opts.Store` gate;
`branch` resolution stays gated. Rationale: identity verification (D4) must
not depend on an opt-in drift-tracking flag, or the agent flow would have to
pass `--store` and any non-store consumer would be unverifiable. Outside a git
repository, `resolveGitMetadata` returns empty and the field is omitted
(`omitempty`) — analysis succeeds with no commit identity. `--no-provenance`
behavior is untouched (provenance dropped entirely).

Compatibility: `--store` output is unchanged in content (commitSHA now present
regardless; branch still store-only — both fields carry `omitempty`, so
outside a git repository the Go model already omits them). The existing
`snapshot-storage` requirement ("analyze --store enriches output with
snapshot metadata") is nevertheless superseded in this change's delta: its
outside-a-git-repo scenario asserted `commitSHA` and `branch` as empty
strings, contradicting the omitted-when-unknown contract, so the delta
restates that requirement's degenerate scenarios to match.

### D6: Schema version 1.4 with a provenance-input drift repair

`SchemaVersionCurrent` bumps `1.3` → `1.4` (additive), following the
duplication-detection precedent for additive wire changes. The schema's
`provenance.input` declares its real optional string fields — `commitSHA`,
`branch`, `sourceTool`, `sourceToolVersion`, `sourceToolCommit` — repairing the
pre-existing model/schema drift (D6 also makes `additionalProperties: false`
truthful again). `metrics.Validate` accepts `1.0`–`1.4` and type-checks the
new input fields when present, keeping the hand-rolled validator and the
embedded JSON Schema in lockstep.

Alternatives considered: declaring the fields without a version bump (rejected:
every prior additive wire change bumped the minor version, and strict
consumers deserve a version signal for the newly-emitted `commitSHA`); a major
bump (rejected: nothing breaking — old documents remain valid, old binaries
ignore unknown keys).

Blast radius (enumerated for tasks): `metrics/graph.go` constant and doc
comments, `metrics/modulegraph.schema.json` enum + input properties,
`metrics/validate.go` version list + input type-checks,
`cmd/vibe-check/analyze_test.go` schema pin (`"1.3"` → `"1.4"`), doc comments
in `internal/goadapter/adapter.go`, `cmd/vibe-check/analyze.go`, and
`cmd/vibe-check/main.go`, plus README references. Existing input fixtures
pinned at `1.3` or earlier remain valid (report/diff testdata are *inputs*,
not outputs).

### D7: Embedded/deployed asset sync stays dogfooded

The embedded asset is the source of truth; the deployed
`.opencode/agents/divisor-entropy.md` is regenerated with
`go run ./cmd/vibe-check init --force .` after editing it. The committed
scaffold drift test (`scaffold_test.go`) fails on any byte divergence, so the
sync is CI-enforced, not manual discipline.

## Risks / Trade-offs

- [Older `vibe-check` binary on the agent's PATH rejects `--expect-*` flags]
  → `diff` exits 2; the agent degrades to COMMENT per Graceful Degradation.
  Version skew becomes visible instead of silently unverified. Accepted.
- [Prefix-scoped `rm` could delete a concurrent run's workspace] → blast
  radius is disposable scratch directories only; mktemp randomization makes
  accidental collision impossible, so only a deliberately injected command
  could, and it gains nothing but a cleanup race. Accepted.
- [Agent skips workspace creation when `mktemp` fails or is denied] → the
  delta names workspace-creation failure as an explicit degradation trigger
  and forbids synthesizing or reusing a fixed/shared path as a fallback;
  the run reports COMMENT with the limitation rather than proceeding on
  shared paths.
- [Schema 1.4 ripple misses a pinned `1.3`] → the task list enumerates every
  known pin; `grep -rn '"1.3"'` over non-testdata Go sources is the CI-parity
  verification step. Input fixtures intentionally stay at older versions to
  prove backward compatibility.
- [Strict external JSON-Schema consumers pinned to the old schema file] →
  they already reject `--store`/ripwire output (pre-existing drift); the 1.4
  declaration is a repair, and the bump tells them exactly what changed.

## Migration Plan

Single additive release. Old snapshots (schema `1.0`–`1.3`, with or without
provenance) remain valid `diff` inputs forever. Deployed agent assets update
via the normal `vibe-check init` flow; until a repo re-runs init, its deployed
agent keeps the old prompt (fixed paths, no fail-stop) — the risk window is
the deploy gap, not the code. Rollback is reverting the release; no data or
format migration exists.

## Open Questions

None. The matcher-semantics question in D3 is resolved against OpenCode's
documented whole-value wildcard matching; the ten-`?` residual is enumerated
and accepted there.
