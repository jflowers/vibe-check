---
topic: duplication-detection
tier: draft
compiled_at: 2026-12-15T12:27:38Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - duplication-detection-20261005T132556-jay-flowers
  - duplication-detection-20261005T132600-jay-flowers
  - duplication-detection-20261005T132602-jay-flowers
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
