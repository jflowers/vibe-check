package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/zero-dot-force/vibe-check/metrics"
	"github.com/zero-dot-force/vibe-check/metrics/report"
)

// DiffOptions contains the configuration for the diff command.
// It follows the AP-001 Options struct pattern for testable CLI commands.
type DiffOptions struct {
	// Stdout is the writer for the delta report (table or JSON). Required.
	Stdout io.Writer
	// Stderr is the writer for diagnostics and errors. Required.
	Stderr io.Writer
	// BasePath is the filesystem path to the base ModuleGraph JSON document.
	BasePath string
	// PRPath is the filesystem path to the PR ModuleGraph JSON document.
	PRPath string
	// Thresholds holds the verdict gates applied by DecideVerdict. Callers build
	// this from metrics.DefaultVerdictThresholds, optionally tightened by the
	// command layer's tighten-only override flags.
	Thresholds metrics.VerdictThresholds
	// JSON selects machine-readable JSON output when true; otherwise the
	// human-readable table or the markdown report (see Markdown) is written.
	JSON bool
	// Markdown selects the byte-stable markdown report — the verdict,
	// triggering reasons, entropy direction, per-module deltas, and
	// new/resolved cycles — instead of the human-readable table. Mutually
	// exclusive with JSON: both set is rejected with exit code 2 before
	// any file is read. Markdown is display-only; it never affects the
	// verdict, the gate, or the exit code.
	Markdown bool
	// NoProvenance when true omits the provenance envelope from the JSON
	// payload, yielding byte-reproducible output across runs. Provenance is
	// emitted by default.
	NoProvenance bool
	// Gate when true maps a REQUEST_CHANGES verdict to exit code 1 so a CI
	// workflow can block the PR on structural regression. The report is still
	// written to opts.Stdout; only the exit code changes. An APPROVE or COMMENT
	// verdict still exits 0, and tool failures (unreadable/schema-invalid input)
	// still exit 2.
	Gate bool
	// ExpectBaseSHA, when non-empty, requires the base input's
	// provenance.input.commitSHA to equal this value: a missing or unequal SHA
	// is an exit-2 refusal with no report output (fail-closed — an explicit
	// expectation is never silently skipped). The value must be a full
	// 40-character lowercase hexadecimal commit SHA; any other non-empty value
	// is rejected at flag validation, before either input file is read. Empty
	// disables the base commit check.
	ExpectBaseSHA string
	// ExpectPRSHA is ExpectBaseSHA's counterpart for the PR input
	// (--expect-pr-sha). Empty disables the PR commit check.
	ExpectPRSHA string
}

// DiffResult contains the outcome of a diff comparison.
// It follows the AP-001 Result struct pattern.
type DiffResult struct {
	// Delta is the computed structural delta between the base and PR graphs.
	Delta metrics.GraphDelta
	// Verdict is the entropy verdict rendered from the delta and thresholds.
	Verdict metrics.Verdict
	// Reasons lists the machine-readable reasons each gate fired. It is empty for
	// an APPROVE verdict.
	Reasons []string
	// ExitCode is the process exit code: 0 when both inputs are valid and a
	// verdict was computed (including a REQUEST_CHANGES verdict without --gate),
	// 1 when --gate is set and the verdict is REQUEST_CHANGES (a gate failure),
	// and 2 on a tool failure (unreadable or schema-invalid input). Without
	// --gate the verdict travels in the payload, not the exit code.
	ExitCode int
}

// diffJSON is the machine-readable diff payload emitted under --json. Field
// declaration order determines JSON key order and every key uses camelCase. The
// added/removed fields use omitempty so they are absent when there is nothing to
// report; because ComputeDelta suppresses them (leaves them empty) whenever the
// measurement is unreliable, an unreliable payload never carries added/removed
// signal.
type diffJSON struct {
	Provenance       *provenanceEnvelope      `json:"provenance,omitempty"`
	Verdict          metrics.Verdict          `json:"verdict"`
	Reasons          []string                 `json:"reasons"`
	EntropyDirection metrics.EntropyDirection `json:"entropyDirection"`
	Unreliable       bool                     `json:"unreliable"`
	Modules          []metrics.Delta          `json:"modules"`
	Added            []string                 `json:"added,omitempty"`
	Removed          []string                 `json:"removed,omitempty"`
	NewCycles        []metrics.Cycle          `json:"newCycles"`
	ResolvedCycles   []metrics.Cycle          `json:"resolvedCycles"`
}

// RunDiff reads two ModuleGraph JSON documents, computes their structural delta,
// renders an entropy verdict, and writes a report to opts.Stdout — the default
// human-readable table, the byte-stable markdown report for opts.Markdown, or
// the JSON payload for opts.JSON. It returns a non-nil *DiffResult and nil
// error on success. On any failure it returns a non-nil *DiffResult with
// ExitCode 2 and a wrapped error; nothing is written to opts.Stdout on error
// paths. This is the testable entry point per AP-002/AP-003: all business
// logic lives here, not in the cobra command layer.
//
// Exit code semantics (also mirrored in the returned DiffResult.ExitCode):
//   - 0: both inputs were read and validated, the delta and verdict were
//     computed, and the report was written to opts.Stdout. Without --gate a
//     REQUEST_CHANGES verdict still returns 0 — diff conveys the verdict in its
//     payload, not in the process exit code.
//   - 1: only when opts.Gate is set and the verdict is REQUEST_CHANGES (a gate
//     failure). The report — table, markdown, or JSON — is still written to
//     opts.Stdout; the non-zero exit code signals CI to block the PR. An
//     APPROVE or COMMENT verdict exits 0.
//   - 2: the output flags conflict (--json together with --markdown), an
//     expectation flag is malformed (--expect-base-sha or --expect-pr-sha is
//     not a 40-character lowercase hexadecimal commit SHA), either input is
//     missing/unreadable or fails ModuleGraph schema validation, or the
//     inputs fail identity verification (provenance module paths that
//     provably differ, or a commitSHA that does not match its expectation).
//     In that case nothing is written to opts.Stdout and the returned error
//     describes the failure for the command layer to report.
//
// RunDiff never writes a partial payload to opts.Stdout on any error path.
// When an identity check cannot fire — an input omits provenance (for
// example --no-provenance analyze output or a pre-1.2 snapshot), or a side
// carries no expectation — RunDiff writes a warning naming the skipped check
// to opts.Stderr. Warnings are stderr-only: they never enter the report
// bytes and never change the exit code.
func RunDiff(ctx context.Context, opts DiffOptions) (*DiffResult, error) {
	// Step 0: Validate the output flags. Flag validation runs BEFORE any file
	// is read so a conflicting combination is rejected with no filesystem
	// access, mirroring how RunReport validates --json/--mode before reading
	// the snapshot. --json and --markdown are mutually exclusive per the
	// diff-command spec's flag mutual exclusion requirement: --json emits the
	// machine-readable payload, --markdown the CI-publishable report.
	if opts.JSON && opts.Markdown {
		return &DiffResult{ExitCode: 2}, fmt.Errorf(
			"--json and --markdown are mutually exclusive: pass --json for the machine-readable payload or --markdown for the markdown report, not both")
	}

	// Step 0b: Validate the expectation flags' format. Like the output-flag
	// check above, this runs BEFORE any file is read so a malformed
	// expectation is refused with no filesystem access — the diff-command
	// capability's Fail-Closed Ordering requirement. An abbreviated or
	// uppercase SHA never reaches the identity checks: it is rejected here,
	// never canonicalized.
	if err := metrics.ValidateExpectationSHA(opts.ExpectBaseSHA, "--expect-base-sha"); err != nil {
		return &DiffResult{ExitCode: 2}, fmt.Errorf("invalid expectation flag: %w", err)
	}
	if err := metrics.ValidateExpectationSHA(opts.ExpectPRSHA, "--expect-pr-sha"); err != nil {
		return &DiffResult{ExitCode: 2}, fmt.Errorf("invalid expectation flag: %w", err)
	}

	// Step 1: Read both inputs. A missing or unreadable file is a tool failure
	// (exit 2) with no stdout output.
	baseData, err := os.ReadFile(opts.BasePath)
	if err != nil {
		return &DiffResult{ExitCode: 2}, fmt.Errorf("read base file %s: %w", opts.BasePath, err)
	}
	prData, err := os.ReadFile(opts.PRPath)
	if err != nil {
		return &DiffResult{ExitCode: 2}, fmt.Errorf("read pr file %s: %w", opts.PRPath, err)
	}

	// Step 2: Validate both documents against the ModuleGraph schema before
	// computing anything. A schema-invalid input is a tool failure (exit 2).
	if err := metrics.Validate(baseData); err != nil {
		return &DiffResult{ExitCode: 2}, fmt.Errorf("validate base file %s: %w", opts.BasePath, err)
	}
	if err := metrics.Validate(prData); err != nil {
		return &DiffResult{ExitCode: 2}, fmt.Errorf("validate pr file %s: %w", opts.PRPath, err)
	}

	// Step 3: Unmarshal into typed graphs. Validation already parsed the JSON, so
	// a failure here indicates a value that cannot map onto the typed model.
	var base, pr metrics.ModuleGraph
	if err := json.Unmarshal(baseData, &base); err != nil {
		return &DiffResult{ExitCode: 2}, fmt.Errorf("parse base file %s: %w", opts.BasePath, err)
	}
	if err := json.Unmarshal(prData, &pr); err != nil {
		return &DiffResult{ExitCode: 2}, fmt.Errorf("parse pr file %s: %w", opts.PRPath, err)
	}

	// Step 3b: Verify input identity after schema validation and before any
	// delta computation — the diff-command capability's Input Identity
	// Verification requirement. A refusal is a tool failure: exit 2, a
	// wrapped diagnostic, and nothing on stdout. The check is pure
	// (metrics.VerifyInputIdentity); this wiring stays thin.
	if err := metrics.VerifyInputIdentity(&base, &pr, opts.ExpectBaseSHA, opts.ExpectPRSHA); err != nil {
		return &DiffResult{ExitCode: 2}, fmt.Errorf("verify input identity: %w", err)
	}

	// A nil return can still mean a check could not fire (absent provenance,
	// or a side no expectation covers). VerifyInputIdentity reports only
	// error or nil, so the skip detail is derived here to name each unchecked
	// condition on stderr — the Skipped-Check Warning requirement. Warnings
	// never reach the report bytes or the exit code.
	for _, warning := range identitySkipWarnings(&base, &pr, opts.ExpectBaseSHA, opts.ExpectPRSHA) {
		_, _ = fmt.Fprintln(opts.Stderr, warning)
	}

	// Step 4: Compute the delta and verdict. Both are pure and deterministic.
	delta := metrics.ComputeDelta(&base, &pr)
	verdict, reasons := metrics.DecideVerdict(delta, opts.Thresholds)

	// Step 5: Render the report into a buffer so a single write reaches Stdout.
	// Buffering keeps the output atomic (no partial payload on a write error) and
	// deterministic. The markdown render delegates to the pure, byte-stable
	// metrics renderer; it is display-only and cannot affect the verdict or the
	// exit code computed below.
	var buf bytes.Buffer
	switch {
	case opts.JSON:
		if err := writeDiffJSON(&buf, delta, verdict, reasons, opts.NoProvenance); err != nil {
			return &DiffResult{ExitCode: 2}, fmt.Errorf("encode diff json: %w", err)
		}
	case opts.Markdown:
		buf.WriteString(report.RenderDiffMarkdown(delta, verdict, reasons))
	default:
		writeDiffTable(&buf, delta, verdict, reasons)
	}

	// Final context check before writing — prevent partial output on cancellation.
	if err := ctx.Err(); err != nil {
		return &DiffResult{ExitCode: 2}, fmt.Errorf("diff: %w", err)
	}

	if _, err := opts.Stdout.Write(buf.Bytes()); err != nil {
		return &DiffResult{ExitCode: 2}, fmt.Errorf("write diff output: %w", err)
	}

	exitCode := 0
	if opts.Gate && verdict == metrics.VerdictRequestChanges {
		exitCode = 1
	}

	return &DiffResult{
		Delta:    delta,
		Verdict:  verdict,
		Reasons:  reasons,
		ExitCode: exitCode,
	}, nil
}

// identitySkipWarnings derives the skipped-identity-check warnings RunDiff
// writes to standard error after metrics.VerifyInputIdentity returns nil.
// The pure helper reports only error or nil — never which checks could not
// fire — so this function re-derives the skip detail (provenance, modulePath,
// and expectation presence) to name each unchecked condition, per the
// diff-command capability's Skipped-Check Warning requirement: a skipped
// check is never silent, but it is also never a refusal.
//
// The empty-modulePath branch mirrors the pure helper's own skip predicate
// (absent provenance or modulePath) so the two never diverge; through RunDiff
// it is unreachable in practice because metrics.Validate rejects a present
// provenance whose input.modulePath is empty, leaving absent provenance
// (--no-provenance output, pre-1.2 snapshots) as the live skip cause.
//
// Warnings are stderr-only: they never enter the report payload, its
// committed goldens, or the exit code.
func identitySkipWarnings(base, pr *metrics.ModuleGraph, expectBaseSHA, expectPRSHA string) []string {
	sides := []struct {
		name   string               // human-readable side name used in the warning
		g      *metrics.ModuleGraph // the side's graph
		expect string               // the side's commit-SHA expectation ("" = uncovered)
		flag   string               // the flag that would cover the side
	}{
		{name: "base", g: base, expect: expectBaseSHA, flag: "--expect-base-sha"},
		{name: "PR", g: pr, expect: expectPRSHA, flag: "--expect-pr-sha"},
	}
	var warnings []string
	for _, side := range sides {
		switch {
		case side.g == nil || side.g.Provenance == nil:
			warnings = append(warnings, fmt.Sprintf(
				"warning: skipped module identity check: %s input has no provenance; the inputs' module paths could not be compared", side.name))
		case side.g.Provenance.Input.ModulePath == "":
			warnings = append(warnings, fmt.Sprintf(
				"warning: skipped module identity check: %s input has no provenance.input.modulePath; the inputs' module paths could not be compared", side.name))
		}
		if side.expect == "" {
			warnings = append(warnings, fmt.Sprintf(
				"warning: skipped %s commit identity check: no %s expectation given; the %s input's commitSHA was not verified", side.name, side.flag, side.name))
		}
	}
	return warnings
}

// writeDiffJSON renders the diff as a single indented JSON object to w and
// returns nil on success. A nil reasons slice is normalized to an empty slice so
// the reasons key is always a JSON array, never null. Unless noProvenance is
// true, a provenance envelope is attached so consumers can attribute and audit
// the output. Returns a wrapped error if marshaling or writing to w fails.
func writeDiffJSON(w io.Writer, delta metrics.GraphDelta, verdict metrics.Verdict, reasons []string, noProvenance bool) error {
	if reasons == nil {
		reasons = []string{}
	}
	payload := diffJSON{
		Verdict:          verdict,
		Reasons:          reasons,
		EntropyDirection: delta.Direction,
		Unreliable:       delta.Unreliable,
		Modules:          delta.Modules,
		Added:            delta.Added,
		Removed:          delta.Removed,
		NewCycles:        delta.NewCycles,
		ResolvedCycles:   delta.ResolvedCycles,
	}
	if !noProvenance {
		payload.Provenance = newProvenanceEnvelope()
	}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal diff payload: %w", err)
	}
	if _, err := fmt.Fprintln(w, string(data)); err != nil {
		return fmt.Errorf("write diff payload: %w", err)
	}
	return nil
}

// writeDiffTable renders the diff as a human-readable report to w. When the
// measurement is unreliable it leads with a partial-build annotation and omits
// the added/removed sections whose signal ComputeDelta has suppressed. It then
// prints the per-module delta table, the new and resolved cycle lists, the
// entropy direction, the verdict, and the verdict reasons. All collections are
// consumed in the stable, sorted order that ComputeDelta and DecideVerdict
// guarantee, so output is byte-stable across runs. Writes target an in-memory
// buffer that cannot fail, so intermediate write errors are intentionally
// discarded.
func writeDiffTable(w io.Writer, delta metrics.GraphDelta, verdict metrics.Verdict, reasons []string) {
	if delta.Unreliable {
		_, _ = fmt.Fprintln(w, "partial build — measurement unreliable")
		_, _ = fmt.Fprintln(w)
	}

	_, _ = fmt.Fprintln(w, "Per-module deltas (PR minus base):")
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "PATH\tCa\tCe\tInstability\tAbstractness\tDistance\tLCOM")
	if len(delta.Modules) == 0 {
		_, _ = fmt.Fprintln(tw, "(no shared modules)")
	}
	for _, m := range delta.Modules {
		_, _ = fmt.Fprintf(tw, "%s\t%d\t%d\t%.4f\t%.4f\t%.4f\t%d\n",
			m.Path, m.Ca, m.Ce,
			report.NormFloat(m.Instability), report.NormFloat(m.Abstractness), report.NormFloat(m.Distance),
			m.LCOM)
	}
	_ = tw.Flush()

	writeCycleSection(w, "New cycles:", delta.NewCycles)
	writeCycleSection(w, "Resolved cycles:", delta.ResolvedCycles)

	if !delta.Unreliable {
		writeListSection(w, "Added packages:", delta.Added)
		writeListSection(w, "Removed packages:", delta.Removed)
	}

	_, _ = fmt.Fprintf(w, "\nEntropy direction: %s\n", delta.Direction)
	_, _ = fmt.Fprintf(w, "Verdict: %s\n", verdict)
	if len(reasons) == 0 {
		_, _ = fmt.Fprintln(w, "Reasons: (none)")
		return
	}
	_, _ = fmt.Fprintln(w, "Reasons:")
	for _, r := range reasons {
		_, _ = fmt.Fprintf(w, "  - %s\n", r)
	}
}

// writeCycleSection writes a titled list of cycles to w, one member-joined cycle
// per line, or "(none)" when the list is empty.
func writeCycleSection(w io.Writer, title string, cycles []metrics.Cycle) {
	_, _ = fmt.Fprintln(w, title)
	if len(cycles) == 0 {
		_, _ = fmt.Fprintln(w, "  (none)")
		return
	}
	for _, c := range cycles {
		_, _ = fmt.Fprintf(w, "  - %s\n", strings.Join([]string(c), " "))
	}
}

// writeListSection writes a titled list of strings to w, one item per line, or
// "(none)" when the list is empty.
func writeListSection(w io.Writer, title string, items []string) {
	_, _ = fmt.Fprintln(w, title)
	if len(items) == 0 {
		_, _ = fmt.Fprintln(w, "  (none)")
		return
	}
	for _, it := range items {
		_, _ = fmt.Fprintf(w, "  - %s\n", it)
	}
}

// tightenThresholds applies tighten-only overrides to the protected default
// gates. Each override argument is nil when its flag was not set; newLCOM is
// the --max-new-package-lcom override. An override is accepted only when it
// does not exceed the default: a smaller value tightens the gate and an equal
// value is a no-op, so neither weakens it. A looser
// (strictly greater) override returns an error naming the offending flag,
// enforcing the AGENTS.md gatekeeping mandate that protected quality gates may
// be tightened but never weakened.
func tightenThresholds(def metrics.VerdictThresholds, instability, distance *float64, lcom, newLCOM *int) (metrics.VerdictThresholds, error) {
	out := def
	if instability != nil {
		if math.IsNaN(*instability) || math.IsInf(*instability, 0) || *instability < 0 || *instability > 1 {
			return def, fmt.Errorf("--max-instability-delta %v is invalid: must be a finite value in [0.0, 1.0]", *instability)
		}
		if *instability > def.MaxInstabilityDelta {
			return def, fmt.Errorf("--max-instability-delta %.4f is looser than the protected default %.4f: overrides may only tighten (lower) the gate", *instability, def.MaxInstabilityDelta)
		}
		out.MaxInstabilityDelta = *instability
	}
	if distance != nil {
		if math.IsNaN(*distance) || math.IsInf(*distance, 0) || *distance < 0 || *distance > 1 {
			return def, fmt.Errorf("--max-distance-delta %v is invalid: must be a finite value in [0.0, 1.0]", *distance)
		}
		if *distance > def.MaxDistanceDelta {
			return def, fmt.Errorf("--max-distance-delta %.4f is looser than the protected default %.4f: overrides may only tighten (lower) the gate", *distance, def.MaxDistanceDelta)
		}
		out.MaxDistanceDelta = *distance
	}
	if lcom != nil {
		if *lcom < 0 {
			return def, fmt.Errorf("--max-lcom-delta %d is invalid: must be a non-negative integer", *lcom)
		}
		if *lcom > def.MaxLCOMDelta {
			return def, fmt.Errorf("--max-lcom-delta %d is looser than the protected default %d: overrides may only tighten (lower) the gate", *lcom, def.MaxLCOMDelta)
		}
		out.MaxLCOMDelta = *lcom
	}
	if newLCOM != nil {
		if *newLCOM < 0 {
			return def, fmt.Errorf("--max-new-package-lcom %d is invalid: must be a non-negative integer", *newLCOM)
		}
		if *newLCOM > def.MaxNewPackageLCOM {
			return def, fmt.Errorf("--max-new-package-lcom %d is looser than the protected default %d: overrides may only tighten (lower) the gate", *newLCOM, def.MaxNewPackageLCOM)
		}
		out.MaxNewPackageLCOM = *newLCOM
	}
	return out, nil
}

// diffCmd creates the cobra command for the diff subcommand. It wires flag
// parsing, tighten-only threshold validation, and signal handling, then
// delegates to RunDiff per AP-002 (no business logic in the command layer).
func diffCmd() *cobra.Command {
	var (
		jsonOut             bool
		markdownOut         bool
		maxInstabilityDelta float64
		maxDistanceDelta    float64
		maxLCOMDelta        int
		maxNewPackageLCOM   int
		noProvenance        bool
		gate                bool
		expectBaseSHA       string
		expectPRSHA         string
	)

	defaults := metrics.DefaultVerdictThresholds()

	cmd := &cobra.Command{
		Use:   "diff <base.json> <pr.json>",
		Short: "Compare two ModuleGraph JSON files and report an entropy verdict",
		Long: `Diff compares a base ModuleGraph against a PR ModuleGraph, computes the
per-package structural-quality delta (Ca, Ce, instability, abstractness,
distance from main sequence, LCOM), classifies new and resolved circular
dependencies, and renders a deterministic entropy verdict (APPROVE, COMMENT, or
REQUEST_CHANGES).

Both inputs must be JSON documents conforming to the ModuleGraph schema, as
produced by 'vibe-check analyze'. Output is a human-readable table by default,
a byte-stable markdown report with --markdown, or a JSON object with --json;
--markdown and --json are mutually exclusive (passing both exits 2).

The --markdown report renders the verdict, the triggering reasons, the entropy
direction, the per-module deltas, and the new and resolved cycles. It is
byte-identical for identical input files (no timestamps) and is display-only:
it never affects the verdict, the protected thresholds, or the exit codes.

The verdict is reported in the output payload. By default diff exits 0 whenever
both inputs are valid (even for a REQUEST_CHANGES verdict) and exits 2 only when
an input is missing, unreadable, or schema-invalid. With --gate, a
REQUEST_CHANGES verdict instead exits 1 so CI can block the PR on structural
regression.

A package present only in the PR has no base to compare with, so it is judged
on its absolute LCOM4 instead: a new package with LCOM4 >= 12 yields
REQUEST_CHANGES. A new package that looks like a move or rename of a removed
package (same last path element, same package name, or the same exported
types, abstract types and line count) fails only if its LCOM4 also grew by at
least the LCOM delta gate, so it is never charged for cohesion it already had.
Instability and distance are not judged for new packages: a new main package
or leaf is extreme on both by design.

The --max-*-delta and --max-new-package-lcom override flags are TIGHTEN-ONLY:
a value looser than the protected default (instability 0.15, distance 0.20,
LCOM 2, new-package LCOM 12) is rejected with exit code 2.

Identity verification: diff refuses inputs that provably describe different
modules (both inputs carry provenance.input.modulePath and the values differ)
with exit code 2 and no payload. The --expect-base-sha and --expect-pr-sha
flags pin each input's commit identity: a set expectation must equal the
corresponding input's provenance.input.commitSHA exactly, and a missing or
unequal SHA exits 2 with no payload — an explicit expectation is never
silently skipped. Each expectation must be a full 40-character lowercase
hexadecimal git commit SHA, the form 'git rev-parse' produces; abbreviated
SHAs are rejected at flag validation — before either input file is read —
and never canonicalized. An unset flag disables that side's check. When a
check cannot fire (an input omits provenance or provenance.input.modulePath,
or a side carries no expectation), diff computes the delta normally and names
the skipped check in a warning on standard error; warnings never enter the
report.

With --json, a provenance envelope (producer, version, generatedAt) is included
by default so downstream consumers can attribute and audit the output. Use
--no-provenance to omit it for byte-reproducible output.`,
		Args: cobra.ExactArgs(2),
		// SilenceUsage prevents cobra from printing usage on RunE errors; we
		// report errors ourselves.
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			// Resolve tighten-only threshold overrides BEFORE reading any file or
			// computing a verdict, converting only explicitly-set flags to
			// pointers. A looser-than-default override is rejected with exit 2 and
			// no stdout payload.
			var (
				instOverride *float64
				distOverride *float64
				lcomOverride *int
				newOverride  *int
			)
			if cmd.Flags().Changed("max-instability-delta") {
				instOverride = &maxInstabilityDelta
			}
			if cmd.Flags().Changed("max-distance-delta") {
				distOverride = &maxDistanceDelta
			}
			if cmd.Flags().Changed("max-lcom-delta") {
				lcomOverride = &maxLCOMDelta
			}
			if cmd.Flags().Changed("max-new-package-lcom") {
				newOverride = &maxNewPackageLCOM
			}

			thresholds, err := tightenThresholds(defaults, instOverride, distOverride, lcomOverride, newOverride)
			if err != nil {
				_, _ = fmt.Fprintln(cmd.ErrOrStderr(), "Error:", err)
				return &exitCodeError{code: 2, err: err}
			}

			// Signal handling: intercept SIGINT and SIGTERM.
			ctx, stop := signal.NotifyContext(cmd.Context(), syscall.SIGINT, syscall.SIGTERM)
			defer stop()

			opts := DiffOptions{
				Stdout:        cmd.OutOrStdout(),
				Stderr:        cmd.ErrOrStderr(),
				BasePath:      args[0],
				PRPath:        args[1],
				Thresholds:    thresholds,
				JSON:          jsonOut,
				Markdown:      markdownOut,
				NoProvenance:  noProvenance,
				Gate:          gate,
				ExpectBaseSHA: expectBaseSHA,
				ExpectPRSHA:   expectPRSHA,
			}

			result, err := RunDiff(ctx, opts)
			if err != nil {
				// Print error to stderr; cobra will not print usage because
				// SilenceUsage is true.
				_, _ = fmt.Fprintln(cmd.ErrOrStderr(), "Error:", err)
				code := 2
				if result != nil && result.ExitCode != 0 {
					code = result.ExitCode
				}
				return &exitCodeError{code: code, err: err}
			}

			if result.ExitCode != 0 {
				// Gate failure — the verdict and reasons are already written to
				// stdout. Return an exitCodeError with a descriptive message: cobra
				// prints it to stderr (SilenceErrors is not set) and main() then
				// sets the correct exit code (1) without re-printing it.
				return &exitCodeError{
					code: result.ExitCode,
					err:  fmt.Errorf("structural regression detected"),
				}
			}

			return nil
		},
	}

	cmd.Flags().BoolVar(&jsonOut, "json", false, "Emit a machine-readable JSON payload instead of a table")
	cmd.Flags().BoolVar(&markdownOut, "markdown", false, "Render a byte-stable markdown report (verdict, reasons, deltas, cycles) instead of a table; mutually exclusive with --json")
	cmd.Flags().Float64Var(&maxInstabilityDelta, "max-instability-delta", defaults.MaxInstabilityDelta, "Tighten-only instability-increase gate (must be <= 0.15)")
	cmd.Flags().Float64Var(&maxDistanceDelta, "max-distance-delta", defaults.MaxDistanceDelta, "Tighten-only distance-increase gate (must be <= 0.20)")
	cmd.Flags().IntVar(&maxLCOMDelta, "max-lcom-delta", defaults.MaxLCOMDelta, "Tighten-only LCOM-increase gate (must be <= 2)")
	cmd.Flags().IntVar(&maxNewPackageLCOM, "max-new-package-lcom", defaults.MaxNewPackageLCOM, "Tighten-only absolute LCOM4 gate for packages new in the PR (must be <= 12)")
	cmd.Flags().BoolVar(&noProvenance, "no-provenance", false, "Omit provenance metadata for byte-reproducible output")
	cmd.Flags().BoolVar(&gate, "gate", false, "Exit 1 when the verdict is REQUEST_CHANGES (for CI regression gating)")
	cmd.Flags().StringVar(&expectBaseSHA, "expect-base-sha", "",
		"Require the base input's provenance.input.commitSHA to equal this full 40-character lowercase hexadecimal commit SHA (empty disables the check; abbreviated SHAs are rejected, never canonicalized; a missing or unequal SHA exits 2)")
	cmd.Flags().StringVar(&expectPRSHA, "expect-pr-sha", "",
		"Require the PR input's provenance.input.commitSHA to equal this full 40-character lowercase hexadecimal commit SHA (empty disables the check; abbreviated SHAs are rejected, never canonicalized; a missing or unequal SHA exits 2)")

	return cmd
}
