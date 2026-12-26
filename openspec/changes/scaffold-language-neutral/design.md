# Design: language-neutral scaffold assets

## D1: One neutral set, not per-language templates

`init` copies the assets byte for byte, and the repository's `.opencode/` copies must match them. Per-language rendering would break that mirror invariant and multiply the files to review. Where the languages differ, the assets name each one inline.

## D2: Project identity comes from the analysis output

The ripwire adapter already sets `provenance.input.modulePath`: the Python distribution name, the TypeScript package name, or the directory name. The Go adapter sets it to the module path. The agents read it from the analysis JSON, or follow the same rules when no JSON is at hand, instead of parsing `go.mod` themselves.

## D3: The security model splits by analyzer

- **Go:** `go/packages` runs the target's build tooling, so the existing rule stays: trusted refs only, and no fork-PR CI.
- **Python and TypeScript:** vibe-check runs the pinned ripwire binary and its own light parse with a sanitized environment, and never runs the target's interpreter or build tooling. The rule there is an unprivileged context: a read-only token, no secrets, and checkout without persisted credentials, which is what the reusable gate provides.

## D4: Retention is report-only

The agent's Dewey tools cannot delete a learning, so `retention-enforce` lists the pruned snapshots instead of claiming to remove them.
