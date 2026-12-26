# Proposal: language-neutral scaffold assets

## Why

`vibe-check init` deploys the same agent and command files into every repository, but those files were written for Go. In a Python repository, a review of the deployed files found these problems:

- The `/vibe-check` command describes "a Go codebase".
- The trend agent and reporter take the project identity from `go.mod`, which Python and TypeScript projects don't have.
- The trend agent runs `vibe-check analyze … ./...`, a package pattern that `analyze` rejects with exit code 2, so snapshot-store and trend-report modes fail on every run, in Go repositories too.
- The trend agent stores snapshots under the Dewey category `metric-snapshot`, which isn't one of Dewey's categories. It also promises Dewey-side deduplication and a removal tool that don't exist.
- The security sections describe only the Go `go/packages` execution surface. They forbid fork-PR CI for every language, even though Python and TypeScript analysis doesn't run the target's tooling.
- The reporter's directory check accepts a leading `-`.
- The trend agent asset doesn't end in a newline.

## What changes

- The four assets describe Go, Python and TypeScript.
- The project identity is `provenance.input.modulePath`, the field `analyze` already fills from `go.mod`, `pyproject.toml` or `package.json`.
- `analyze` is called on a directory (`.`).
- The Dewey category becomes `reference`, deduplication is the agent's own search, and retention enforcement is report-only.
- The security sections split the Go surface from the ripwire surface. For Python and TypeScript, fork-PR CI is allowed in an unprivileged context.
- The reporter rejects a leading `-` and reports a missing or refused ripwire.
- A new contract test, `TestEmbeddedAssets_LanguageNeutral`, keeps these from coming back.

## Out of scope

- Generating different assets per language. One neutral set keeps the `.opencode/` mirrors byte-identical to the embedded assets.
- Changing the partial-build verdict downgrade, which makes Python and TypeScript verdicts COMMENT.
