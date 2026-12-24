package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/zero-dot-force/vibe-check/internal/goadapter"
	"github.com/zero-dot-force/vibe-check/internal/ripwireadapter"
	"github.com/zero-dot-force/vibe-check/metrics"
)

// AnalyzeOptions contains the configuration for the analyze command.
// It follows the AP-001 Options struct pattern for testable CLI commands.
type AnalyzeOptions struct {
	// Stdout is the writer for JSON output. Required.
	Stdout io.Writer
	// Stderr is the writer for violation reports and errors. Required.
	Stderr io.Writer
	// Path is the project directory to analyze.
	Path string
	// OutputPath, when non-empty, names a file to which the ModuleGraph JSON is
	// written (mode 0o644) instead of Stdout. Empty (the default) writes to Stdout.
	OutputPath string

	// MaxInstability is the threshold for instability violations.
	// nil means not set (no threshold check). Must be in [0.0, 1.0].
	MaxInstability *float64
	// MaxDistance is the threshold for distance-from-main-sequence violations.
	// nil means not set (no threshold check). Must be in [0.0, 1.0].
	MaxDistance *float64
	// NoCircularDeps when true treats any detected cycle as a violation.
	NoCircularDeps bool
	// MaxLCOM is the threshold for LCOM violations.
	// nil means not set (no threshold check). Must be >= 1.
	MaxLCOM *int
	// MaxDuplication is the threshold for duplication percentage violations.
	// nil means not set (no threshold check). Must be in [0.0, 100.0].
	MaxDuplication *float64

	// Timeout is the analysis timeout duration. Zero means no timeout.
	Timeout time.Duration

	// NoProvenance when true omits the provenance object from the output JSON,
	// yielding byte-reproducible output across runs. Provenance is emitted by
	// default.
	NoProvenance bool

	// Store when true adds the branch field to the provenance input, enabling
	// architectural drift tracking when snapshots are archived in Dewey.
	// commitSHA is populated whenever provenance is emitted and git metadata
	// resolves, independent of this flag. --no-provenance takes precedence:
	// when both are set, no provenance is emitted.
	Store bool
}

// AnalyzeResult contains the analysis outcome.
// It follows the AP-001 Result struct pattern.
type AnalyzeResult struct {
	// Graph is the computed module graph. May be nil if analysis failed.
	Graph *metrics.ModuleGraph
	// Violations is the list of threshold violation messages.
	Violations []string
	// ExitCode is the process exit code: 0 success, 1 policy failure, 2 tool failure.
	ExitCode int
}

// RunAnalyze executes the analysis and returns a non-nil *AnalyzeResult with the
// computed graph, any threshold violations, and the exit code. It always returns
// a non-nil *AnalyzeResult even when the returned error is non-nil; on error the
// result contains ExitCode 2 and zero-value fields. This is the testable entry
// point per AP-002/AP-003: all business logic lives here, not in the cobra
// command layer.
//
// When opts.Timeout is positive, RunAnalyze creates a derived context with
// [context.WithTimeout] to bound the analysis. When opts.OutputPath is set, the
// graph JSON is written to the named file via [os.WriteFile]; otherwise it is
// written to opts.Stdout.
//
// Exit code semantics:
//   - 0: success, no violations
//   - 1: analysis succeeded, threshold violations detected (policy failure)
//   - 2: tool failure (invalid args, adapter error, timeout, signal)
func RunAnalyze(ctx context.Context, opts AnalyzeOptions) (*AnalyzeResult, error) {
	// Step 1: Validate flags.
	if err := validateFlags(opts); err != nil {
		return &AnalyzeResult{ExitCode: 2}, err
	}

	// Step 2: Apply timeout if configured.
	if opts.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, opts.Timeout)
		defer cancel()
	}

	// Step 3: Run analysis via the adapter registry. Language detection
	// (task 7.1) selects the adapter: Go targets use the native Go
	// adapter without invoking ripwire; Python and TypeScript targets
	// use the ripwire-backed adapters (task 7.2, go-analyze D10's
	// deferred refactor).
	language, err := detectLanguage(opts.Path)
	if err != nil {
		return &AnalyzeResult{ExitCode: 2}, fmt.Errorf("analyze: %w", err)
	}
	registry := metrics.NewRegistry()
	for _, adapter := range []metrics.Adapter{
		goadapter.New(),
		ripwireadapter.NewPython(),
		ripwireadapter.NewTypeScript(),
	} {
		if err := registry.Register(adapter); err != nil {
			return &AnalyzeResult{ExitCode: 2}, fmt.Errorf("analyze: register %s adapter: %w", adapter.Language(), err)
		}
	}
	adapter, err := registry.Get(language)
	if err != nil {
		return &AnalyzeResult{ExitCode: 2}, fmt.Errorf("analyze: %w", err)
	}
	graph, err := adapter.Analyze(ctx, opts.Path)
	if err != nil {
		return &AnalyzeResult{ExitCode: 2}, fmt.Errorf("analyze: %w", err)
	}

	// Step 3b: Populate provenance metadata. The adapter set Provenance.Input
	// (analyzed path + resolved module path); the CLI fills in the remaining
	// producer/version/generatedAt fields. With --no-provenance, provenance is
	// dropped entirely so output is byte-reproducible across runs.
	// commitSHA is part of input identity (design D5): it is resolved from git
	// whenever provenance is emitted, regardless of --store, so diff consumers
	// can verify snapshot identity without the opt-in drift-tracking flag.
	// Only branch stays --store-gated. Both fields follow the
	// omitted-when-unknown contract: when git resolution fails (no repository,
	// unborn HEAD) the serialized keys are absent, never empty strings.
	if opts.NoProvenance {
		graph.Provenance = nil
	} else {
		if graph.Provenance == nil {
			graph.Provenance = &metrics.Provenance{}
		}
		env := newProvenanceEnvelope()
		graph.Provenance.Producer = env.Producer
		graph.Provenance.Version = env.Version
		graph.Provenance.GeneratedAt = env.GeneratedAt

		commitSHA, branch := resolveGitMetadata(opts.Path)
		graph.Provenance.Input.CommitSHA = commitSHA
		if opts.Store {
			graph.Provenance.Input.Branch = branch
		}
	}

	// Step 4: Check context before writing output.
	// Spec: "no partial JSON MUST be written to stdout" on signal/timeout.
	if ctx.Err() != nil {
		return &AnalyzeResult{ExitCode: 2}, fmt.Errorf("analyze: %w", ctx.Err())
	}

	// Step 5: Marshal and write JSON to stdout (always, even when violations exist).
	data, err := json.MarshalIndent(graph, "", "  ")
	if err != nil {
		return &AnalyzeResult{ExitCode: 2}, fmt.Errorf("analyze: marshal: %w", err)
	}

	// Final context check before writing — prevent partial output.
	if ctx.Err() != nil {
		return &AnalyzeResult{ExitCode: 2}, fmt.Errorf("analyze: %w", ctx.Err())
	}

	// Step 5b: Emit the graph. With --output set, write to the file and NOTHING
	// to stdout (not even a partial write on error); otherwise preserve the
	// stdout default. Threshold checking still runs after a successful write.
	if opts.OutputPath != "" {
		if err := os.WriteFile(opts.OutputPath, data, 0o644); err != nil {
			return &AnalyzeResult{ExitCode: 2}, fmt.Errorf("write output file %s: %w", opts.OutputPath, err)
		}
	} else if _, err := fmt.Fprintln(opts.Stdout, string(data)); err != nil {
		return &AnalyzeResult{ExitCode: 2}, fmt.Errorf("write output: %w", err)
	}

	// Step 6: Check thresholds and collect violations.
	// Uses strict > comparison: metric == threshold passes.
	violations := checkThresholds(graph, opts)

	// Step 7: Report violations to stderr.
	for _, v := range violations {
		_, _ = fmt.Fprintln(opts.Stderr, v)
	}

	exitCode := 0
	if len(violations) > 0 {
		exitCode = 1
	}

	return &AnalyzeResult{
		Graph:      graph,
		Violations: violations,
		ExitCode:   exitCode,
	}, nil
}

// validateFlags checks that all threshold flag values are within valid ranges.
// Returns an error describing the first invalid flag found.
func validateFlags(opts AnalyzeOptions) error {
	if opts.MaxInstability != nil {
		v := *opts.MaxInstability
		if v < 0.0 || v > 1.0 {
			return fmt.Errorf("invalid --max-instability value %.2f: must be in [0.0, 1.0]", v)
		}
	}
	if opts.MaxDistance != nil {
		v := *opts.MaxDistance
		if v < 0.0 || v > 1.0 {
			return fmt.Errorf("invalid --max-distance value %.2f: must be in [0.0, 1.0]", v)
		}
	}
	if opts.MaxLCOM != nil {
		v := *opts.MaxLCOM
		if v < 1 {
			return fmt.Errorf("invalid --max-lcom value %d: must be >= 1", v)
		}
	}
	if opts.MaxDuplication != nil {
		v := *opts.MaxDuplication
		if v < 0.0 || v > 100.0 {
			return fmt.Errorf("invalid --max-duplication value %.2f: must be in [0.0, 100.0]", v)
		}
	}
	return nil
}

// checkThresholds compares module metrics against configured thresholds and
// returns a slice of violation messages. Uses strict > (greater than) comparison:
// if metric == threshold, it passes. All violations are collected — does not
// short-circuit on first violation. Returns nil when no violations are found.
func checkThresholds(graph *metrics.ModuleGraph, opts AnalyzeOptions) []string {
	var violations []string

	for _, m := range graph.Modules {
		if opts.MaxInstability != nil {
			if float64(m.Instability) > *opts.MaxInstability {
				violations = append(violations, fmt.Sprintf(
					"VIOLATION: module %q instability %.2f exceeds threshold %.2f",
					m.Path, float64(m.Instability), *opts.MaxInstability,
				))
			}
		}
		if opts.MaxDistance != nil {
			if float64(m.Distance) > *opts.MaxDistance {
				violations = append(violations, fmt.Sprintf(
					"VIOLATION: module %q distance %.2f exceeds threshold %.2f",
					m.Path, float64(m.Distance), *opts.MaxDistance,
				))
			}
		}
		if opts.MaxLCOM != nil {
			if int(m.LCOM) > *opts.MaxLCOM {
				violations = append(violations, fmt.Sprintf(
					"VIOLATION: module %q lcom %d exceeds threshold %d",
					m.Path, int(m.LCOM), *opts.MaxLCOM,
				))
			}
		}
		if opts.MaxDuplication != nil {
			dupPct := duplicationPercent(m)
			if dupPct > *opts.MaxDuplication {
				violations = append(violations, fmt.Sprintf(
					"VIOLATION: module %q duplication %.2f%% exceeds threshold %.2f%%",
					m.Path, dupPct, *opts.MaxDuplication,
				))
			}
		}
	}

	if opts.NoCircularDeps && len(graph.Cycles) > 0 {
		for _, cycle := range graph.Cycles {
			violations = append(violations, fmt.Sprintf(
				"VIOLATION: circular dependency detected: %v",
				[]string(cycle),
			))
		}
	}

	return violations
}

// duplicationPercent computes the percentage of duplicated lines within a
// module. It sums the LineCount of each unique DuplicateBlock (deduplicated
// by file + line range) across all Duplications, then divides by the module's
// TotalLines. Returns 0.0 when there are no duplications or when TotalLines
// is zero (to avoid division by zero).
func duplicationPercent(m metrics.ModuleResult) float64 {
	if len(m.Duplications) == 0 || m.TotalLines == 0 {
		return 0.0
	}
	seen := make(map[string]bool)
	dupLines := 0
	for _, d := range m.Duplications {
		for _, b := range d.Blocks {
			key := fmt.Sprintf("%s:%d-%d", b.File, b.StartLine, b.EndLine)
			if seen[key] {
				continue
			}
			seen[key] = true
			dupLines += b.LineCount
		}
	}
	return float64(dupLines) / float64(m.TotalLines) * 100.0
}

// analyzeCmd creates the cobra command for the analyze subcommand.
// It wires flag parsing and signal handling, then delegates to RunAnalyze
// per AP-002 (no business logic in the command layer).
func analyzeCmd() *cobra.Command {
	var (
		maxInstability float64
		maxDistance    float64
		maxLCOM        int
		maxDuplication float64
		noCircularDeps bool
		noProvenance   bool
		store          bool
		timeout        time.Duration
		output         string
	)

	cmd := &cobra.Command{
		Use:   "analyze [path]",
		Short: "Analyze a module and compute coupling metrics (Go natively; Python/TypeScript via ripwire)",
		Long: `Analyze computes package-level coupling metrics: afferent coupling (Ca),
efferent coupling (Ce), instability, abstractness, distance from main
sequence, LCOM4 cohesion, and circular dependency detection.

The module language is auto-detected from the analyzed path. Go modules are
analyzed natively. Python and TypeScript projects are analyzed through the
ripwire adapter, which requires a pinned, validated ripwire binary on
PATH (the error output and README name the exact required version); the
command fails closed with exit code 2 when that binary is absent or is the
wrong build.

Output is JSON conforming to the ModuleGraph schema (version 1.4).
Use --no-provenance to omit provenance metadata for byte-reproducible output.
The provenance input carries the analyzed path, the resolved module path and,
inside a git repository, the full commit SHA at analysis time. Use --store to
additionally record the branch name for architectural drift tracking.
Graphs carrying analysis caveats (for example ripwire error budgets) are
marked with status "partial" rather than "complete".

Use threshold flags (--max-instability, --max-distance, --max-lcom,
--max-duplication, --no-circular-deps) for CI gate enforcement. Violations
cause exit code 1. Tool failures — including an absent or mismatched
ripwire binary — cause exit code 2. JSON output is always written to
stdout, even when violations are detected.`,
		Args: cobra.MaximumNArgs(1),
		// SilenceUsage prevents cobra from printing usage on RunE errors.
		// We handle error reporting ourselves.
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			// Determine project path: argument or current directory.
			path := "."
			if len(args) > 0 {
				path = args[0]
			}

			// Signal handling: intercept SIGINT and SIGTERM.
			ctx, stop := signal.NotifyContext(cmd.Context(), syscall.SIGINT, syscall.SIGTERM)
			defer stop()

			// Build options, converting explicitly-set flags to pointers.
			opts := AnalyzeOptions{
				Stdout:         cmd.OutOrStdout(),
				Stderr:         cmd.ErrOrStderr(),
				Path:           path,
				OutputPath:     output,
				NoCircularDeps: noCircularDeps,
				NoProvenance:   noProvenance,
				Store:          store,
				Timeout:        timeout,
			}

			// Use cobra's Changed() to distinguish "not set" from "set to zero".
			if cmd.Flags().Changed("max-instability") {
				opts.MaxInstability = &maxInstability
			}
			if cmd.Flags().Changed("max-distance") {
				opts.MaxDistance = &maxDistance
			}
			if cmd.Flags().Changed("max-lcom") {
				opts.MaxLCOM = &maxLCOM
			}
			if cmd.Flags().Changed("max-duplication") {
				opts.MaxDuplication = &maxDuplication
			}

			result, err := RunAnalyze(ctx, opts)
			if err != nil {
				// Print error to stderr; cobra will not print usage
				// because SilenceUsage is true.
				_, _ = fmt.Fprintln(cmd.ErrOrStderr(), "Error:", err)
				return &exitCodeError{code: result.ExitCode, err: err}
			}

			if result.ExitCode != 0 {
				// Policy violations — error message already written to stderr
				// by RunAnalyze. Return an exitCodeError so main() can set
				// the correct exit code without bypassing deferred cleanup.
				return &exitCodeError{
					code: result.ExitCode,
					err:  fmt.Errorf("threshold violations detected"),
				}
			}

			return nil
		},
	}

	// Register flags with change-tracking callbacks.
	cmd.Flags().Float64Var(&maxInstability, "max-instability", 0, "Maximum allowed instability [0.0, 1.0]")
	cmd.Flags().Float64Var(&maxDistance, "max-distance", 0, "Maximum allowed distance from main sequence [0.0, 1.0]")
	cmd.Flags().IntVar(&maxLCOM, "max-lcom", 0, "Maximum allowed LCOM value (>= 1)")
	cmd.Flags().Float64VarP(&maxDuplication, "max-duplication", "", 5.0, "Maximum allowed duplication percentage [0.0, 100.0]")
	cmd.Flags().BoolVar(&noCircularDeps, "no-circular-deps", false, "Treat circular dependencies as violations")
	cmd.Flags().BoolVar(&noProvenance, "no-provenance", false, "Omit provenance metadata for byte-reproducible output")
	cmd.Flags().BoolVar(&store, "store", false, "Add the branch name to provenance input for drift tracking (commitSHA is always included inside a git repository)")
	cmd.Flags().DurationVar(&timeout, "timeout", 0, "Analysis timeout (e.g., 30s, 2m)")
	cmd.Flags().StringVarP(&output, "output", "o", "", "Write ModuleGraph JSON to file instead of stdout")

	return cmd
}

// resolveGitMetadata resolves git commit SHA and branch name for the given
// project path. It runs `git rev-parse HEAD` and `git rev-parse --abbrev-ref HEAD`
// with the working directory set to projectPath. If either command fails (e.g.,
// not in a git repository, git not installed), the corresponding field is
// returned as an empty string. On a detached HEAD, branch is returned as "HEAD".
//
// This function is designed to be testable: it shells out to git, so callers
// in tests should ensure the working directory is a git repository or use a
// temporary directory that is not a git repo to test the empty-string fallback.
func resolveGitMetadata(projectPath string) (commitSHA, branch string) {
	commitSHA = runGitCmd(projectPath, "rev-parse", "HEAD")
	branch = runGitCmd(projectPath, "rev-parse", "--abbrev-ref", "HEAD")
	return commitSHA, branch
}

// runGitCmd executes a git command with the given args in the specified
// directory. It returns the trimmed stdout on success, or an empty string
// if the command fails for any reason (git not installed, not a repo, etc.).
func runGitCmd(dir string, args ...string) string {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	// Discard stderr to avoid noise from git when not in a repo.
	cmd.Stderr = io.Discard
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
