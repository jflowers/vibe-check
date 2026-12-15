---
topic: content-pipeline
tier: draft
compiled_at: 2026-12-15T12:24:13Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - content-pipeline-20261028T015614-jay-flowers
  - content-pipeline-20261028T121445-jay-flowers
  - content-pipeline-20261101T001903-jay-flowers
  - content-pipeline-20261101T002544-jay-flowers
---

# content-pipeline

## What proposal tasks do not cover

Proposal-authored `tasks.md` files capture the constitution’s website docs-sync requirement and the repo-local docs gate in `AGENTS.md`, but no MUST rule requires blog or tutorial tracking issues, so Curator code review is the only checkpoint that surfaces those gaps [content-pipeline-20261028T015614-jay-flowers, content-pipeline-20261028T121445-jay-flowers]. For a flagship capability such as a reusable workflow, a new consumer surface, or an adoption mechanism, check the issue tracker directly with `gh issue list --state all --search "<capability keywords>"`; a task list that accounts for both documentation gates does not establish that an announcement is tracked [content-pipeline-20261028T015614-jay-flowers]. Search by keyword rather than by label, because a repository that tracks issues by title prefix may not have the corresponding labels [content-pipeline-20261028T121445-jay-flowers].

## Account for docs, blog, and tutorial separately

Write content-pipeline verification tasks to enumerate all three Curator classes—docs, blog, and tutorial—and give each either a filed issue or a one-line note identifying where the need is already met [content-pipeline-20261101T002544-jay-flowers]. In `opsx/init-scaffolds-structural-gate-caller`, task 5.5 checked for a blog or announcement issue but did not account for a tutorial on scaffolding and committing the caller, marking the check required in branch protection, and uncommenting tighten-only thresholds [content-pipeline-20261101T002544-jay-flowers]. The README’s `## CI integration` section and the command’s CI next-steps output already covered the tutorial need, but the task did not record that coverage [content-pipeline-20261101T002544-jay-flowers].

## Escalate unresolved findings on re-review

A deferred MEDIUM advisory is not a filed issue: on re-review, search the tracker again and, if a missing content issue still rates MEDIUM or higher, issue REQUEST CHANGES rather than repeating the advisory [content-pipeline-20261028T121445-jay-flowers]. In a label-less repository, file with the `blog:`, `tutorial:`, or `docs:` title prefix, omit `--label` because nonexistent labels cause creation to fail, and write the body in a temporary file passed with `--body-file` [content-pipeline-20261028T121445-jay-flowers]. If the review context prohibits filing, include the complete `gh issue create` command in the recommendation so the author can file it [content-pipeline-20261028T121445-jay-flowers].

In the initial review of vibe-check’s `opsx/reusable-structural-gate` on 2026-10-28, Curator flagged the missing announcement for the flagship reusable gate as a MEDIUM advisory, and it remained an unfiled post-merge follow-up candidate [content-pipeline-20261028T015614-jay-flowers]. The same-day re-review found that open blog issue #27 covered the divisor-entropy agent and that closed announcement #19 predated the gate, so it escalated to REQUEST CHANGES and supplied the filing command [content-pipeline-20261028T121445-jay-flowers].

## Verify claimed remediation in the tracker

Treat an address-feedback claim that issues were filed as unverified: the diff does not establish tracker state [content-pipeline-20261101T001903-jay-flowers]. Inspect each claimed filing with `gh issue view <n> --repo <owner>/<repo> --json number,title,state,body` and require an OPEN issue with a substantive, on-topic body; an empty labels array is not a defect in a repository that tracks issues by title prefix [content-pipeline-20261101T001903-jay-flowers].

In vibe-check PR #75, the first review requested changes for three missing tracking issues: website-sync (HIGH), blog (MEDIUM), and tutorial (MEDIUM) [content-pipeline-20261101T001903-jay-flowers]. On 2026-10-31, the second review confirmed that the three reported filings—unbound-force/website#353, vibe-check#80, and vibe-check#81—were OPEN with on-topic bodies, and that the pre-existing repo-local docs issue #70 satisfied the other docs gate [content-pipeline-20261101T001903-jay-flowers]. The verified filings resolved the findings and unblocked the push gate [content-pipeline-20261101T001903-jay-flowers].
