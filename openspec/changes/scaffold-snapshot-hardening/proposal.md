# Proposal: harden the scaffolded trending and review flows

## Why

A review of the `vibe-check init` assets deployed into a Python repository (zero-dot-force/snake-eyes#84) fixed several problems in that repository's copies after the assets became language-neutral (`scaffold-language-neutral`). A later `vibe-check init --force` would undo those fixes, and every other repository still gets the unfixed text:

- The reporter's trending flow ran `analyze` without `--store`, so stored snapshots had no `commitSHA` and its deduplication could never match.
- It stored a compact per-package summary, which the trend agent's reader skips as corrupted, so trending never left "insufficient data". It also stored no Dewey category.
- Both writers deduplicated on a semantic-search hit, which is approximate, and the reporter read snippets instead of whole snapshots.
- The trend agent wrote to timestamped `/tmp` paths, which are predictable (CWE-377).
- The reporter and trend agent told the model to delete their temp files, but neither allowlist permits a removal command.
- The reporter invoked the trend agent with the module path, which the trend agent's mode parser rejects, and the trend agent always analyzed `.`, ignoring the user's directory.
- divisor-entropy's ref regex admits a leading `-`, and its text claimed an option would need `=` or a space.
- The trend agent cited design anchors (`per D4`) that don't ship with the assets, and its description still said it enforces retention.
- No agent said that tool output and stored snapshots are data, not instructions.

## What changes

- Trending runs `analyze --store`, stores the full ModuleGraph JSON under the `context` category, and fetches whole snapshots with `dewey_get_page` both for comparison and for deduplication, which matches on exact `modulePath` and `commitSHA`.
- Temp files have unpredictable names and are left for the OS temp reaper.
- The trend agent takes an optional directory after its mode, validated as the reporter validates it, and the reporter passes its directory through.
- Refs and directories must start with an alphanumeric, `.` or `/`.
- Retention stays report-only and must not call `dewey_delete_page`.
- Each agent gets an untrusted-data clause.
- `TestEmbeddedAssets_SnapshotHardening` keeps these from coming back.

## Out of scope

- Changing any bash allowlist, including adding a removal command (design D2).
