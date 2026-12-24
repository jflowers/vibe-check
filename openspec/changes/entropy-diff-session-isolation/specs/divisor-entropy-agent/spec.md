# Spec Delta

## ADDED Requirements

### Requirement: Per-Run Workspace Isolation

The agent SHALL create a fresh, uniquely-named scratch directory via
`mktemp -d /tmp/vibe-entropy.XXXXXXXXXX` at the start of every review run,
place the base worktree and both analyze output files inside it, and remove
the whole directory at the end of every run. Analyze outputs MUST NOT use
fixed, shared, or predictable paths; outputs from two reviews on the same
machine MUST NEVER collide or be read as another review's inputs.

#### Scenario: Fresh workspace per run

- **WHEN** the agent begins a review
- **THEN** it creates a new uniquely-named directory under `/tmp` via
  `mktemp -d /tmp/vibe-entropy.XXXXXXXXXX`, validates the captured path
  (see Workspace Path Validation), and writes both analyze output files
  inside that directory

#### Scenario: Two reviews never share output files

- **WHEN** two reviews run on the same machine, concurrently or sequentially
- **THEN** each review's analyze outputs live in separate uniquely-named
  workspaces, so neither review can read the other's files as its own inputs

#### Scenario: Workspace removed at end of run

- **WHEN** a review run ends — with a verdict, a degraded report, or a failure
- **THEN** the temporary workspace directory and the worktree inside it are
  removed before the run's report is complete

### Requirement: Workspace Path Validation

Before using the captured workspace path, the agent SHALL validate it
against `^/tmp/vibe-entropy\.[A-Za-z0-9]{10}$` — string validation of its
own captured output, requiring no file-read primitive. An empty, denied,
or non-conforming capture SHALL degrade the run (see Graceful Degradation);
the agent MUST NOT synthesize, substitute, or reuse a fixed or shared path
as a fallback, which would reintroduce the collision Per-Run Workspace
Isolation exists to prevent.

#### Scenario: Conforming capture is used

- **WHEN** `mktemp -d /tmp/vibe-entropy.XXXXXXXXXX` outputs a path matching
  `^/tmp/vibe-entropy\.[A-Za-z0-9]{10}$`
- **THEN** the agent uses exactly that path as the workspace for the
  worktree and both analyze output files

#### Scenario: Unusable capture degrades without fallback

- **WHEN** the `mktemp` capture is empty, denied, or does not match
  `^/tmp/vibe-entropy\.[A-Za-z0-9]{10}$`
- **THEN** the agent reports the limitation and returns COMMENT without
  synthesizing or reusing a fixed or shared path for any output file

## MODIFIED Requirements

### Requirement: Structural Delta Computation

The agent SHALL compute the structural quality delta between the base ref and
the PR ref by running `vibe-check analyze --output <file>` on both refs to produce two
`ModuleGraph` JSON documents, then running `vibe-check diff <base.json> <pr.json>`
to compute the delta in a pure, deterministic Go function (`metrics.ComputeDelta`).
Both analyze output files MUST be created inside the current run's isolated
workspace (see Per-Run Workspace Isolation) — never at fixed or shared paths —
and the `vibe-check diff` invocation MUST pass the resolved base and PR SHAs
via the `--expect-base-sha` and `--expect-pr-sha` flags so the tool itself
refuses graphs that were not produced from those commits. The agent MUST use
`vibe-check` — not `gaze` or `goda` — as the metric source,
and MUST use the same binary for both analyses so the delta reflects source changes
rather than tool-version changes. The per-package deltas (Ca, Ce, Instability,
Abstractness, Distance from main sequence, LCOM, and circular dependencies) and the
verdict are Go-computed outputs reported by `vibe-check diff`, not computed in-prompt
by the agent.

#### Scenario: Analyzing base and PR refs

- **WHEN** the agent reviews a PR branch
- **THEN** it runs `vibe-check analyze --output <workspace>/base.json` on the
  base ref and `vibe-check analyze --output <workspace>/pr.json` on the PR ref,
  passes the two files together with the resolved `--expect-base-sha` and
  `--expect-pr-sha` values to `vibe-check diff`, and reports
  the per-package deltas for Ca, Ce, Instability, Abstractness, Distance, and LCOM
  sourced from the `vibe-check diff` output

#### Scenario: Base ref derived from merge-base

- **WHEN** the agent determines the base ref
- **THEN** it uses the merge-base of `HEAD` and the default branch (matching the
  council's three-dot `git diff main...HEAD` scope) unless an explicit base ref
  is provided

#### Scenario: Delta threshold correctness guaranteed by diff-command capability

- **WHEN** the agent invokes `vibe-check diff`
- **THEN** the boundary correctness and determinism of all threshold gates is
  guaranteed by the `diff-command` capability's table-driven Go tests
  (see `specs/diff-command/spec.md`); threshold scenarios are not duplicated here

#### Scenario: Commit identity mismatch refuses the delta

- **WHEN** either analyze output was not produced from the SHA the agent
  resolved (for example a stale file left by an earlier session)
- **THEN** `vibe-check diff` exits non-zero without emitting a verdict, and the
  agent treats the run as degraded rather than reporting the stale delta

Previously: The requirement directed the agent to run `vibe-check analyze
--output <file>` on both refs and pass the two files to `vibe-check diff`,
without constraining where the output files live or verifying that they were
produced from the resolved commits — so outputs could (and did) land at
fixed, shared, predictable paths.

### Requirement: Base Branch Isolation

The agent SHALL analyze the base ref inside an isolated `git worktree` so that
the PR working tree and index are never mutated, and SHALL remove the temporary
worktree after analysis completes, including when analysis fails. The worktree
MUST be created at a path inside the current run's isolated workspace (see
Per-Run Workspace Isolation), which is outside the repo tree, so worktree state
and analyze outputs share one per-run directory whose removal cleans up both.

#### Scenario: Base analyzed in an isolated worktree

- **WHEN** the agent analyzes the base ref
- **THEN** it creates a temporary git worktree checked out at the resolved base
  SHA at a path inside the run's isolated workspace, outside the repo tree, and
  runs `vibe-check analyze` there without altering the PR checkout

#### Scenario: Worktree removed after analysis

- **WHEN** base analysis finishes or fails
- **THEN** the agent removes the temporary worktree so no residual state remains

Previously: The worktree was created in a unique temp directory outside the
repo tree, but analyze outputs were governed by no isolation requirement
and could be written anywhere, and cleanup removed the worktree only.

### Requirement: Minimal Tool Permissions

The agent frontmatter SHALL restrict `bash` to a granular allowlist that denies
all commands by default (via a leading `"*": "deny"` catch-all) and permits only
the exact set of commands needed: `git merge-base *`, `git rev-parse *`,
`git worktree add *`, `git worktree remove *`, `git worktree prune`,
`git fetch origin *`, `git check-ref-format *`, `vibe-check analyze *`,
`vibe-check diff *`, `mktemp -d /tmp/vibe-entropy.XXXXXXXXXX`, and
`rm -rf /tmp/vibe-entropy.??????????`. The `mktemp` entry is an exact
literal — it matches only that precise command — and the `rm` entry carries
exactly ten `?`, one per template `X`. Under the OpenCode permission
matcher's documented whole-value wildcard semantics (`*` matches zero or
more characters including `/` and spaces; `?` matches exactly one
character; the shell scanner extracts and checks each subcommand of a
compound command independently), the ten-`?` pattern matches only a single
path argument whose suffix is exactly ten characters: a second path
argument, or any longer string, fails to match and is denied, so cleanup
authority stays bounded to `/tmp` — the repository tree, the home
directory, and top-level system paths (`/etc` needs an eleven-character
suffix, `/home` twelve) are unreachable within ten. The bound is not
absolute: `?` is not documented to exclude `/`, so a crafted ten-character
suffix containing `..` (for example `../../tmp/`) can resolve cleanup to
`/tmp` itself or to a two-character top-level path that does not exist on
supported platforms. This residual — strictly smaller than the `*` form it
replaces — is enumerated and accepted in the change design, and is
mitigated in workflow by the `mktemp`-output validation in Workspace Path
Validation, which gates the `rm` command on a captured path that
already matches `^/tmp/vibe-entropy\.[A-Za-z0-9]{10}$`. The allowlist
deliberately contains no
file-read or file-stat primitive: the agent cannot read or inspect the graph
files it produces, so every output-identity rule in this capability keys on
the observable exit codes of `vibe-check analyze` and `vibe-check diff` and
on diff's partial-status handling (see Graceful Degradation), never on
in-prompt file inspection. The agent
frontmatter SHALL deny `edit` and `webfetch`. The agent MUST reject any ref that
does not match the pattern `^[A-Za-z0-9._/-]+$` and MUST additionally validate with
`git check-ref-format` as a complementary check (these two controls are not
equivalent — the regex is the primary metacharacter defense, `check-ref-format` adds
ref-semantic validation). The agent MUST resolve refs with
`git rev-parse --verify --end-of-options "<ref>^{commit}"` before use, never
interpolating untrusted branch strings into shell commands. Any ref passed to
`git fetch origin <ref>` MUST likewise be validated by the `^[A-Za-z0-9._/-]+$`
regex before the fetch; because `git fetch` (unlike `git rev-parse`) accepts no
`--end-of-options` terminator, that regex is the load-bearing pre-fetch guard
(dangerous fetch options require `=` or a space, which the regex already
rejects — defense-in-depth). The compound-command
denial by the OpenCode permission matcher is a defense-in-depth measure and is
assumed but not guaranteed; the ref-sanitization regex and `git rev-parse` resolution
are the primary metacharacter defenses.

#### Scenario: Agent declares least-privilege permissions

- **WHEN** the embedded agent asset is inspected
- **THEN** its frontmatter sets `permission` with `edit: deny`, `webfetch: deny`,
  `mode: subagent`, `temperature: 0.1`, and a granular `bash` block whose catch-all
  `"*"` is `deny` and whose allowlist permits exactly (set-equality) `git merge-base *`,
  `git rev-parse *`, `git worktree add *`, `git worktree remove *`,
  `git worktree prune`, `git fetch origin *`, `git check-ref-format *`,
  `vibe-check analyze *`, `vibe-check diff *`,
  `mktemp -d /tmp/vibe-entropy.XXXXXXXXXX`, and
  `rm -rf /tmp/vibe-entropy.??????????` — no more, no fewer

Previously: The allowlist permitted exactly nine entries — `git merge-base *`,
`git rev-parse *`, `git worktree add *`, `git worktree remove *`,
`git worktree prune`, `git fetch origin *`, `git check-ref-format *`,
`vibe-check analyze *`, and `vibe-check diff *` — with no workspace-creation
or cleanup authority.

### Requirement: Graceful Degradation

The agent SHALL degrade gracefully when it cannot measure the delta. When the
`vibe-check` binary is not available on `PATH`, the workspace path cannot be
created or validated (see Workspace Path Validation), the base ref cannot be
resolved, `git worktree` creation fails, or either analyze run exits with a
code other than 0 or 1, the agent SHALL report the limitation and return
COMMENT. Exit 2 is the canonical tool-failure code (nothing was written); a
killed or crashed analyze process yields another non-{0,1} code, which the
same rule catches. When either analyze run fails in this sense the agent MUST
NOT invoke `vibe-check diff`: a delta over missing or stale files is never
computed, let alone reported. This fail-stop predicate keys on the analyze
exit code alone because the agent's allowlist provides no file-read or
file-stat primitive — exit codes are its only observable — and because
`vibe-check analyze` writes its output file in a single atomic write after
every error path, so an exit code of 0 or 1 guarantees a complete output
file at the requested workspace path. An analyze exit code of 1 (threshold
violations reported while a valid graph was still written) is NOT a failed
analysis for this purpose, and the delta workflow proceeds.

Partial-build degradation is enforced one layer down, in `vibe-check diff`:
the `diff-command` capability's Partial-Build Degraded Verdict requirement
obligates diff to inspect each input's `Status` and `Warnings` — which the
agent cannot read — and to return COMMENT with the unreliable-measurement
flag whenever either input is partial or carries load-error warnings. The
agent satisfies the degraded-measurement rule by passing diff's verdict
through unmangled: whenever `vibe-check diff` reports the
unreliable/partial-measurement flag, or refuses an input entirely
(schema-validation failure, exit 2, no payload), the agent MUST report the
run as degraded — COMMENT with the failure attributed — and MUST NOT
reclassify a degraded verdict as clean or APPROVE. The agent MUST NOT return
a false APPROVE and MUST NOT crash the review. In every degraded case the
agent MUST still remove the temporary workspace and worktree.

#### Scenario: vibe-check binary not on PATH

- **WHEN** the agent cannot locate the `vibe-check` binary
- **THEN** it reports the missing tool and returns COMMENT rather than APPROVE

#### Scenario: Base ref cannot be resolved or analyzed

- **WHEN** the base ref is unavailable (for example a shallow clone) or fails to
  analyze
- **THEN** the agent reports the limitation and returns COMMENT

#### Scenario: PR ref cannot be analyzed

- **WHEN** the PR ref fails to analyze (for example the PR does not build)
- **THEN** the agent reports the limitation and returns COMMENT (never a false
  APPROVE), distinguishing "PR does not build" from a clean measurement

#### Scenario: Partial-build analysis yields degraded verdict

- **WHEN** `vibe-check analyze` completes for either the base or PR ref with
  `Status: "partial"`, load-error warnings, and zeroed type metrics (the
  `Status` and `Warnings` fields are unobservable to the agent itself)
- **THEN** `vibe-check diff` — which reads each input's `Status` and
  `Warnings` per its capability spec — returns COMMENT with the
  unreliable-measurement flag, and the agent reports the measurement as
  degraded, clearly distinguishing the partial result from a clean
  measurement and never reclassifying it as APPROVE

#### Scenario: Failed analyze stops before diff

- **WHEN** either analyze run exits with a code other than 0 or 1 (exit 2, or
  a killed/crashed process)
- **THEN** the agent does not invoke `vibe-check diff`, returns COMMENT with the
  failure attributed to the base or PR side, and still removes the temporary
  workspace and worktree

#### Scenario: Corrupt output caught by diff's schema validation

- **WHEN** an analyze output file at the workspace path is empty or invalid
  JSON despite an exit code of 0 or 1 (for example external interference with
  the workspace)
- **THEN** `vibe-check diff` refuses the input via schema validation — exit 2,
  no payload — and the agent reports the run as degraded (COMMENT, failure
  attributed) and still removes the temporary workspace and worktree

#### Scenario: Threshold-violation exit is not a failure

- **WHEN** `vibe-check analyze` exits with code 1 reporting threshold
  violations but wrote a valid `ModuleGraph` to its output file
- **THEN** the agent proceeds to `vibe-check diff` on that file — absolute
  ceilings are not this divisor's lane

Previously: The requirement degraded on an unresolvable base ref, a missing
binary, worktree-creation failure, or an analyze failure — including
partial-build scenarios detected by reading `Status` and `Warnings` fields
the agent has no allowlisted primitive to read — imposed no fail-stop before
`diff`, and guaranteed no workspace cleanup in degraded cases.

## REMOVED Requirements

None — this change adds one requirement and modifies four without removing
any requirement from the capability.
