# Design: harden the scaffolded trending and review flows

## D1: Both writers store the same thing

The reporter's trending flow and the trend agent's snapshot-store mode both write `vibe-check-snapshot` learnings. They now write the same content (the full `analyze --store` JSON), under the same category (`context`), after the same deduplication: fetch each search hit with `dewey_get_page` and match only on exact `provenance.input.modulePath` and `provenance.input.commitSHA`. Either writer's snapshots are readable by the trend agent, and neither stores a commit the other already stored.

## D2: Leave temp files to the OS

Neither the reporter's nor the trend agent's allowlist permits `rm`, and adding one would widen authority for little gain. The assets stop asking for a cleanup the agent cannot run; files get unpredictable names so leaving them is safe. divisor-entropy keeps its scoped `mktemp`/`rm` workspace.

## D3: The trend agent takes the user's directory

The trend agent accepts `<mode> [<dir>]`, validates `<dir>` with the reporter's rules, and analyzes it in place of `.`. The reporter passes its validated directory, so `/vibe-check trending ./src` scopes the trend report as well as the stored snapshot.

## D4: First-character rule for refs and directories

`git fetch origin <ref>` has no `--end-of-options`, so the regex is the guard there. The regexes now require the first character to be alphanumeric, `.` or `/`.
