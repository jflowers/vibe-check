# Proposal

## Why

`vibe-check analyze` analyzes Python and TypeScript through ripwire, but the
reusable structural gate only provisions Go: it always runs `actions/setup-go`
against the caller's `go.mod` and never installs ripwire. A Python caller has
no `go.mod`, so the gate fails at the Go setup step; past it, `analyze` would
exit 2 because ripwire isn't on `PATH`. So no Python or TypeScript repository
can adopt the gate, though `vibe-check init --ci` already promises that "future
language adapters will reuse the same caller workflow" (issue #209).

## What Changes

- **Language step in the reusable gate**: it works out the caller's language
  under `path` with `analyze`'s own decision order (markers, then a `.py` vs
  `.ts`/`.tsx` count, a tie going to Go), or takes it from a new `language`
  input (`auto`, `go`, `python`, `typescript`; anything else fails the job).
- **Go only for Go**: `actions/setup-go` runs only for a Go module.
- **ripwire for Python and TypeScript**: new steps provide the ripwire
  release named by a new `ripwire-version` input (default `0.7.0`, the version
  every vibe-check release through v0.5.0 accepts): restored from the Actions
  cache, or built from the release tag on a miss, and put on `PATH`. The
  Linux release assets can't be used: they are stamped `X.Y.Z-dev`,
  `built_from=unknown` (redhat-et/ripwire#1110), which `analyze` refuses.
- **`init --ci` notice**: `pyproject.toml`, `setup.py`, `setup.cfg` and
  `tsconfig.json` join `go.mod` as known manifests, and the no-manifest notice
  no longer says the gate only analyzes Go.
- **Python dogfood**: vibe-check's CI calls the gate on
  `internal/ripwireadapter/testdata/python`, end to end.
- README (CI integration) and CHANGELOG updated.

## Impact

Existing Go callers see no change: detection picks Go for any `go.mod`, and
`setup-go` runs exactly as before. The caller workflow `init --ci` emits is
unchanged. No new permissions or secrets.
