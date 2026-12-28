---
topic: content-pipeline
tier: draft
compiled_at: 2026-12-28T00:23:40Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - content-pipeline-20261028T015614-jay-flowers
  - content-pipeline-20261028T121445-jay-flowers
  - content-pipeline-20261101T001903-jay-flowers
  - content-pipeline-20261101T002544-jay-flowers
  - reusable-structural-gate-20261028T012909-jay-flowers
  - reusable-structural-gate-20261028T015655-jay-flowers
  - security-posture-20261101T172941-jay-flowers
---

# content-pipeline

## What proposal tasks do not cover

Proposal-authored `tasks.md` files capture the constitution’s website docs-sync requirement and the repo-local docs gate in `AGENTS.md`, but no MUST rule requires blog or tutorial tracking issues, so Curator code review is the only checkpoint that surfaces those gaps [content-pipeline-20261028T015614-jay-flowers, content-pipeline-20261028T121445-jay-flowers]. For a flagship capability such as a reusable workflow, a new consumer surface, or an adoption mechanism, check the issue tracker directly with `gh issue list --state all --search "<capability keywords>"`; a task list that accounts for both documentation gates does not establish that an announcement is tracked [content-pipeline-20261028T015614-jay-flowers]. Search by keyword rather than by label, because a repository that tracks issues by title prefix may not have the corresponding labels [content-pipeline-20261028T121445-jay-flowers].

Check that both docs gates actually made it into `tasks.md`: the proposal’s “What Changes” list tends to surface the constitution’s website-sync issue, while the `AGENTS.md` requirement to file an issue in the current repo before merging a user-facing change is easy to miss [reusable-structural-gate-20261028T012909-jay-flowers]. Use separate tasks for the two issues, as `ci-regression-gate` did with task 5.3 for repo-local docs and task 5.4 for website sync [reusable-structural-gate-20261028T012909-jay-flowers]. In `openspec/changes/reusable-structural-gate`, task 3.4 specified only the website issue; Curator spec review caught the omission, and the fix filed zero-dot-force/vibe-check#58 for repo-local docs and unbound-force/website#338 for website sync [reusable-structural-gate-20261028T012909-jay-flowers].

Before filing, search each repository across all issue states with `gh issue list --repo <owner>/<repo> --state all --search "<keywords>"`, trying several phrasings such as “structural gate,” “reusable workflow,” and the tool name [reusable-structural-gate-20261028T012909-jay-flowers]. File the website issue first so the repo-local issue can link to it, use `--assignee jflowers`, and confirm with `gh issue view` that each issue is OPEN and assigned before submitting the PR [reusable-structural-gate-20261028T012909-jay-flowers].

## Account for docs, blog, and tutorial separately

Write content-pipeline verification tasks to enumerate all three Curator classes—docs, blog, and tutorial—and give each either a filed issue or a one-line note identifying where the need is already met [content-pipeline-20261101T002544-jay-flowers]. In `opsx/init-scaffolds-structural-gate-caller`, task 5.5 checked for a blog or announcement issue but did not account for a tutorial on scaffolding and committing the caller, marking the check required in branch protection, and uncommenting tighten-only thresholds [content-pipeline-20261101T002544-jay-flowers]. The README’s `## CI integration` section and the command’s CI next-steps output already covered the tutorial need, but the task did not record that coverage [content-pipeline-20261101T002544-jay-flowers].

## Escalate unresolved findings on re-review

A deferred MEDIUM advisory is not a filed issue: on re-review, search the tracker again and, if a missing content issue still rates MEDIUM or higher, issue REQUEST CHANGES rather than repeating the advisory [content-pipeline-20261028T121445-jay-flowers]. In a label-less repository, file with the `blog:`, `tutorial:`, or `docs:` title prefix, omit `--label` because nonexistent labels cause creation to fail, and write the body in a temporary file passed with `--body-file` [content-pipeline-20261028T121445-jay-flowers]. If the review context prohibits filing, include the complete `gh issue create` command in the recommendation so the author can file it [content-pipeline-20261028T121445-jay-flowers].

Using `gh issue create --body-file` also avoids shell-quoting problems when the issue body contains backticks or quotes [reusable-structural-gate-20261028T012909-jay-flowers].

In the initial review of vibe-check’s `opsx/reusable-structural-gate` on 2026-10-28, Curator flagged the missing announcement for the flagship reusable gate as a MEDIUM advisory, and it remained an unfiled post-merge follow-up candidate [content-pipeline-20261028T015614-jay-flowers]. The same-day re-review found that open blog issue #27 covered the divisor-entropy agent and that closed announcement #19 predated the gate, so it escalated to REQUEST CHANGES and supplied the filing command [content-pipeline-20261028T121445-jay-flowers].

## Verify claimed remediation in the tracker

Treat an address-feedback claim that issues were filed as unverified: the diff does not establish tracker state [content-pipeline-20261101T001903-jay-flowers]. Inspect each claimed filing with `gh issue view <n> --repo <owner>/<repo> --json number,title,state,body` and require an OPEN issue with a substantive, on-topic body; an empty labels array is not a defect in a repository that tracks issues by title prefix [content-pipeline-20261101T001903-jay-flowers].

In vibe-check PR #75, the first review requested changes for three missing tracking issues: website-sync (HIGH), blog (MEDIUM), and tutorial (MEDIUM) [content-pipeline-20261101T001903-jay-flowers]. On 2026-10-31, the second review confirmed that the three reported filings—unbound-force/website#353, vibe-check#80, and vibe-check#81—were OPEN with on-topic bodies, and that the pre-existing repo-local docs issue #70 satisfied the other docs gate [content-pipeline-20261101T001903-jay-flowers]. The verified filings resolved the findings and unblocked the push gate [content-pipeline-20261101T001903-jay-flowers].

## Tie constitution-alignment claims to implementation tasks

For every security control claimed in a constitution-alignment table, name the required call site in `tasks.md` and add a test that asserts the control runs; if the control is not planned, remove the claim before implementation [security-posture-20261101T172941-jay-flowers].

In vibe-check’s ripwire-adapter PR #75, the 2026-10-30 spec review flagged that the proposal marked “Security by Default” as passing on path validation even though the plan called only for a `Stat` plus `IsDir` check [security-posture-20261101T172941-jay-flowers]. The spec delta dropped the path-validation requirement, but the proposal table kept the claim, and `checkProjectDir` shipped without calling `metrics.ValidateProjectPath` [security-posture-20261101T172941-jay-flowers]. The gap survived two code-review cycles because no task required the call site and reviewers checked the changed code against the revised spec, not the proposal’s constitution-alignment table [security-posture-20261101T172941-jay-flowers].

## Checklist for reusable workflows

The `workflow_call` pattern used in vibe-check’s `opsx/reusable-structural-gate` passed both council reviews on 2026-10-28, with each item below tracing to a spec-review advisory or code-review finding [reusable-structural-gate-20261028T015655-jay-flowers].

- Declare permissions at both workflow and job level, with at least `contents:read`; a reusable workflow cannot escalate the caller’s permissions [reusable-structural-gate-20261028T015655-jay-flowers].
- Hardcode the release base repository URL in `curl` commands because the `github` context in a `workflow_call` refers to the caller’s repository, not the workflow’s home repository [reusable-structural-gate-20261028T015655-jay-flowers].
- Verify checksums fail-closed: select the exact asset line from `checksums.txt` and pipe it to `sha256sum --check -`, using `shell: bash` and `set -euo pipefail` [reusable-structural-gate-20261028T015655-jay-flowers].
- Install tools and write ephemeral snapshots outside the workspace in `$RUNNER_TEMP`, and expose the tools through `GITHUB_PATH` [reusable-structural-gate-20261028T015655-jay-flowers].
- Check out both caller head and base with `persist-credentials: false`, using `github.event.pull_request.base.sha` and `path: base` for the base checkout [reusable-structural-gate-20261028T015655-jay-flowers].
- Point the `setup-go` action’s `go-version-file` input at the caller’s `go.mod` so the workflow uses the caller’s Go toolchain [reusable-structural-gate-20261028T015655-jay-flowers].
- Pass every input through `env:` and quote `"$VAR"` in `run:` scripts; `workflow_call` inputs can arrive as empty strings, and direct `${{ }}` interpolation into a script can introduce command injection [reusable-structural-gate-20261028T015655-jay-flowers].
- Let the gate step’s exit code determine its result without `if` or `continue-on-error` on that step, and set `if: always()` and `continue-on-error: true` on the Markdown report step [reusable-structural-gate-20261028T015655-jay-flowers].
