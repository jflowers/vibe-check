---
topic: duplication-detection
tier: draft
compiled_at: 2026-12-28T00:25:39Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - duplication-detection-20261005T132556-jay-flowers
  - duplication-detection-20261005T132600-jay-flowers
  - duplication-detection-20261005T132602-jay-flowers
  - code-duplication-20261030T173331-jay-flowers
  - code-duplication-20261031T210657-jay-flowers
---

# duplication-detection

## Normalize Go ASTs before formatting

For structural duplicate detection, normalize the Go AST in place by replacing `*ast.Ident.Name` and `*ast.BasicLit.Value` before formatting [duplication-detection-20261005T132556-jay-flowers]. Formatting first and then replacing names in the resulting text can corrupt string literals that contain an identifier name as a substring [duplication-detection-20261005T132556-jay-flowers].

Document the destructive mutation in GoDoc and run normalization after all other AST consumers, because later consumers would see the rewritten identifiers rather than the originals [duplication-detection-20261005T132556-jay-flowers]. In vibe-check's goadapter, the safe order is type classification, LCOM, extensions, then duplication detection [duplication-detection-20261005T132556-jay-flowers].

## Count duplicated blocks, not pairs

Pairwise comparison produces O(n²) `Duplication` entries for n identical functions: three identical functions A, B, and C yield A–B, A–C, and B–C [duplication-detection-20261005T132600-jay-flowers]. Summing `LineCount` across those entries overcounts lines from blocks that appear in multiple pairs [duplication-detection-20261005T132600-jay-flowers].

Before summing duplicated lines, use a seen map keyed by file path and line range, such as `file.go:10-20`, and count each block only once [duplication-detection-20261005T132600-jay-flowers]. Apply the same deduplication pattern to other metrics that aggregate items across pairwise comparisons [duplication-detection-20261005T132600-jay-flowers].

## Match the denominator to the specification

Vibe-check defines `totalLines` as significant lines—neither blank nor brace lines—in non-excluded files [duplication-detection-20261005T132602-jay-flowers]. The original `countTotalLines` counted all newlines in all Go files, inflating the denominator and lowering the reported duplication percentage [duplication-detection-20261005T132602-jay-flowers]. It also counted generated files in the denominator even though they were excluded from the numerator [duplication-detection-20261005T132602-jay-flowers].

The corrected `countTotalLines` uses `isExcludedFile` to skip excluded files and counts only non-blank, non-brace lines [duplication-detection-20261005T132602-jay-flowers]. Before marking a spec-defined metric complete, cross-check the implementation of every field against its definition in the spec [duplication-detection-20261005T132602-jay-flowers].

## Extract shared behavior before copies drift

When parallel policies operate on the same inputs and differ only in their per-package classification switch, extract shared result assembly when creating the functions rather than waiting for review [code-duplication-20261030T173331-jay-flowers]. In vibe-check's `internal/coverratchet`, the evaluate and update paths duplicated 13 lines that append entries missing from one side and then sort the result canonically, violating AD-008 (`evaluate.go:100-112` and `update.go:62-74`) [code-duplication-20261030T173331-jay-flowers]. Once the spec was amended to require the stale-floor behavior during the fix, both copies had to preserve that requirement in lockstep [code-duplication-20261030T173331-jay-flowers]. Extracting the shared sweep and sort is low-risk when table-driven tests already cover both paths [code-duplication-20261030T173331-jay-flowers].

Consolidate in-package security controls as soon as a second copy appears: CS-004's two-copy tolerance covers cross-binary operational scaffolding where extraction requires a new internal package, not security controls within one package [code-duplication-20261031T210657-jay-flowers]. In vibe-check's `internal/ripwireadapter`, `previewVersionOutput` in `version.go` and `previewBytes` in `runner.go` both cap hostile subprocess output, append `...` on truncation, use `<empty>` for empty output, and render previews with `%q` [code-duplication-20261031T210657-jay-flowers]. Their caps drifted to 120 and 512 bytes, respectively, and only one copy used `TrimSpace` and only one documented the hostile-binary rationale in GoDoc [code-duplication-20261031T210657-jay-flowers]. Both truncate at byte boundaries, so use one helper parameterized by limit to make changes such as rune-safe truncation or a revised cap policy apply to every caller [code-duplication-20261031T210657-jay-flowers]. Consolidation is unlikely to disrupt tests because they rarely pin preview limits or normalization [code-duplication-20261031T210657-jay-flowers].
