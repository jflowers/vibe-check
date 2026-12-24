package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/zero-dot-force/vibe-check/metrics"
)

// fixtureDir returns the absolute path to a named test fixture under
// internal/goadapter/testdata/. Uses runtime.Caller to locate the source
// tree, then navigates to the goadapter testdata directory.
func fixtureDir(t *testing.T, name string) string {
	t.Helper()
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("unable to determine test file location")
	}
	// Navigate from cmd/vibe-check/ up to repo root, then into internal/goadapter/testdata/<name>.
	repoRoot := filepath.Join(filepath.Dir(filename), "..", "..")
	return filepath.Join(repoRoot, "internal", "goadapter", "testdata", name)
}

// couplingFixtureDir returns the absolute path to the coupling test fixture.
func couplingFixtureDir(t *testing.T) string {
	t.Helper()
	return fixtureDir(t, "coupling")
}

// float64Ptr returns a pointer to the given float64 value.
func float64Ptr(v float64) *float64 {
	t := v
	return &t
}

// intPtr returns a pointer to the given int value.
func intPtr(v int) *int {
	t := v
	return &t
}

// --- Task 7.5: Flag parsing and help ---

func TestAnalyzeHelp(t *testing.T) {
	t.Parallel()

	cmd := rootCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{"analyze", "--help"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := out.String()
	if !strings.Contains(output, "analyze") {
		t.Error("help output does not mention 'analyze'")
	}
	if !strings.Contains(output, "--max-instability") {
		t.Error("help output does not mention '--max-instability'")
	}
	if !strings.Contains(output, "--max-distance") {
		t.Error("help output does not mention '--max-distance'")
	}
	if !strings.Contains(output, "--max-lcom") {
		t.Error("help output does not mention '--max-lcom'")
	}
	if !strings.Contains(output, "--no-circular-deps") {
		t.Error("help output does not mention '--no-circular-deps'")
	}
	if !strings.Contains(output, "--timeout") {
		t.Error("help output does not mention '--timeout'")
	}
}

func TestVersion(t *testing.T) {
	t.Parallel()

	cmd := rootCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"--version"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := out.String()
	// Version format: "vibe-check version dev (commit none, built unknown)"
	if !strings.Contains(output, "vibe-check") {
		t.Errorf("version output missing 'vibe-check': %q", output)
	}
	if !strings.Contains(output, "dev") {
		t.Errorf("version output missing default version 'dev': %q", output)
	}
}

func TestSemanticVersion(t *testing.T) {
	// semanticVersion returns the ldflags-injected version verbatim. This test
	// mutates the package-level version var, so it must not run in parallel.
	orig := version
	defer func() { version = orig }()

	version = "1.2.3"
	if got, want := semanticVersion(), "1.2.3"; got != want {
		t.Errorf("semanticVersion() = %q, want %q", got, want)
	}
}

func TestAnalyzeFlagParsing(t *testing.T) {
	t.Parallel()

	// Verify the command structure accepts all expected flags without error.
	cmd := analyzeCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)

	// Parse flags without executing (just verify they're registered).
	err := cmd.Flags().Parse([]string{
		"--max-instability", "0.5",
		"--max-distance", "0.3",
		"--max-lcom", "3",
		"--no-circular-deps",
		"--no-provenance",
		"--timeout", "30s",
	})
	if err != nil {
		t.Fatalf("flag parsing failed: %v", err)
	}

	// Verify parsed values.
	instability, err := cmd.Flags().GetFloat64("max-instability")
	if err != nil {
		t.Fatalf("GetFloat64 max-instability: %v", err)
	}
	if instability != 0.5 {
		t.Errorf("max-instability: got %f, want 0.5", instability)
	}

	distance, err := cmd.Flags().GetFloat64("max-distance")
	if err != nil {
		t.Fatalf("GetFloat64 max-distance: %v", err)
	}
	if distance != 0.3 {
		t.Errorf("max-distance: got %f, want 0.3", distance)
	}

	lcom, err := cmd.Flags().GetInt("max-lcom")
	if err != nil {
		t.Fatalf("GetInt max-lcom: %v", err)
	}
	if lcom != 3 {
		t.Errorf("max-lcom: got %d, want 3", lcom)
	}

	noCycles, err := cmd.Flags().GetBool("no-circular-deps")
	if err != nil {
		t.Fatalf("GetBool no-circular-deps: %v", err)
	}
	if !noCycles {
		t.Error("no-circular-deps: got false, want true")
	}

	noProvenance, err := cmd.Flags().GetBool("no-provenance")
	if err != nil {
		t.Fatalf("GetBool no-provenance: %v", err)
	}
	if !noProvenance {
		t.Error("no-provenance: got false, want true")
	}

	timeout, err := cmd.Flags().GetDuration("timeout")
	if err != nil {
		t.Fatalf("GetDuration timeout: %v", err)
	}
	if timeout != 30*time.Second {
		t.Errorf("timeout: got %v, want 30s", timeout)
	}
}

// --- Task 7.6: Threshold violations ---

func TestRunAnalyze_ThresholdViolations(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	fixtureDir := couplingFixtureDir(t)

	tests := []struct {
		name           string
		opts           AnalyzeOptions
		wantExitCode   int
		wantViolations int
		wantContains   string
	}{
		{
			name: "instability_violation",
			opts: AnalyzeOptions{
				Path:           fixtureDir,
				MaxInstability: float64Ptr(0.0), // pkga and pkgc have I=1.0, exceeds 0.0
			},
			wantExitCode:   1,
			wantViolations: 2, // pkga (I=1.0) and pkgc (I=1.0)
			wantContains:   "instability",
		},
		{
			name: "instability_passes",
			opts: AnalyzeOptions{
				Path:           fixtureDir,
				MaxInstability: float64Ptr(1.0), // all modules have I <= 1.0
			},
			wantExitCode:   0,
			wantViolations: 0,
		},
		{
			name: "distance_violation",
			opts: AnalyzeOptions{
				Path:        fixtureDir,
				MaxDistance: float64Ptr(0.0), // most modules will exceed 0.0
			},
			wantExitCode: 1,
			wantContains: "distance",
		},
		{
			name: "distance_passes",
			opts: AnalyzeOptions{
				Path:        fixtureDir,
				MaxDistance: float64Ptr(1.0), // all distances are <= 1.0
			},
			wantExitCode:   0,
			wantViolations: 0,
		},
		{
			name: "lcom_passes",
			opts: AnalyzeOptions{
				Path:    fixtureDir,
				MaxLCOM: intPtr(100), // generous threshold
			},
			wantExitCode:   0,
			wantViolations: 0,
		},
		{
			name: "no_circular_deps_passes",
			opts: AnalyzeOptions{
				Path:           fixtureDir,
				NoCircularDeps: true, // coupling fixture has no cycles
			},
			wantExitCode:   0,
			wantViolations: 0,
		},
		{
			name: "multiple_violations",
			opts: AnalyzeOptions{
				Path:           fixtureDir,
				MaxInstability: float64Ptr(0.0),
				MaxDistance:    float64Ptr(0.0),
			},
			wantExitCode: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var stdout, stderr bytes.Buffer
			tt.opts.Stdout = &stdout
			tt.opts.Stderr = &stderr

			result, err := RunAnalyze(context.Background(), tt.opts)
			if err != nil {
				t.Fatalf("RunAnalyze returned error: %v", err)
			}

			if result.ExitCode != tt.wantExitCode {
				t.Errorf("ExitCode: got %d, want %d\nstderr: %s", result.ExitCode, tt.wantExitCode, stderr.String())
			}

			if tt.wantViolations > 0 && len(result.Violations) != tt.wantViolations {
				t.Errorf("Violations count: got %d, want %d\nviolations: %v", len(result.Violations), tt.wantViolations, result.Violations)
			}

			if tt.wantContains != "" {
				found := false
				for _, v := range result.Violations {
					if strings.Contains(v, tt.wantContains) {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("no violation contains %q\nviolations: %v", tt.wantContains, result.Violations)
				}
			}

			// JSON is always written to stdout, even when violations exist.
			if stdout.Len() == 0 {
				t.Error("stdout is empty, expected JSON output")
			}
		})
	}
}

func TestRunAnalyze_LCOMViolation(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	// The lcom fixture has noncohesive package with LCOM=2.
	// Setting threshold to 1 should trigger a violation for noncohesive.
	var stdout, stderr bytes.Buffer
	opts := AnalyzeOptions{
		Stdout:  &stdout,
		Stderr:  &stderr,
		Path:    fixtureDir(t, "lcom"),
		MaxLCOM: intPtr(1),
	}

	result, err := RunAnalyze(context.Background(), opts)
	if err != nil {
		t.Fatalf("RunAnalyze returned error: %v", err)
	}

	if result.ExitCode != 1 {
		t.Errorf("ExitCode: got %d, want 1", result.ExitCode)
	}

	if len(result.Violations) == 0 {
		t.Fatal("expected at least one LCOM violation")
	}

	found := false
	for _, v := range result.Violations {
		if strings.Contains(v, "lcom") {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("no violation contains 'lcom'\nviolations: %v", result.Violations)
	}

	// JSON should still be written to stdout.
	if stdout.Len() == 0 {
		t.Error("stdout is empty, expected JSON output")
	}
}

func TestRunAnalyze_JSONWrittenOnViolation(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	var stdout, stderr bytes.Buffer
	opts := AnalyzeOptions{
		Stdout:         &stdout,
		Stderr:         &stderr,
		Path:           couplingFixtureDir(t),
		MaxInstability: float64Ptr(0.0), // Will cause violations
	}

	result, err := RunAnalyze(context.Background(), opts)
	if err != nil {
		t.Fatalf("RunAnalyze returned error: %v", err)
	}

	// Verify exit code 1 (violations detected).
	if result.ExitCode != 1 {
		t.Errorf("ExitCode: got %d, want 1", result.ExitCode)
	}

	// Verify JSON was still written to stdout.
	if stdout.Len() == 0 {
		t.Fatal("stdout is empty, expected JSON output even with violations")
	}

	// Verify the JSON is valid and passes schema validation.
	if err := metrics.Validate(stdout.Bytes()); err != nil {
		t.Errorf("JSON output failed validation: %v", err)
	}

	// Verify violations were written to stderr.
	if stderr.Len() == 0 {
		t.Error("stderr is empty, expected violation messages")
	}
}

// --- Task 7.7: Flag validation and exit codes ---

func TestRunAnalyze_FlagValidation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		opts    AnalyzeOptions
		wantErr string
	}{
		{
			name:    "max_instability_too_high",
			opts:    AnalyzeOptions{MaxInstability: float64Ptr(1.5)},
			wantErr: "--max-instability",
		},
		{
			name:    "max_instability_negative",
			opts:    AnalyzeOptions{MaxInstability: float64Ptr(-0.1)},
			wantErr: "--max-instability",
		},
		{
			name:    "max_distance_too_high",
			opts:    AnalyzeOptions{MaxDistance: float64Ptr(1.5)},
			wantErr: "--max-distance",
		},
		{
			name:    "max_distance_negative",
			opts:    AnalyzeOptions{MaxDistance: float64Ptr(-0.5)},
			wantErr: "--max-distance",
		},
		{
			name:    "max_lcom_zero",
			opts:    AnalyzeOptions{MaxLCOM: intPtr(0)},
			wantErr: "--max-lcom",
		},
		{
			name:    "max_lcom_negative",
			opts:    AnalyzeOptions{MaxLCOM: intPtr(-1)},
			wantErr: "--max-lcom",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var stdout, stderr bytes.Buffer
			tt.opts.Stdout = &stdout
			tt.opts.Stderr = &stderr
			tt.opts.Path = "/nonexistent" // Won't reach adapter

			result, err := RunAnalyze(context.Background(), tt.opts)
			if err == nil {
				t.Fatal("expected error for invalid flag, got nil")
			}
			if result.ExitCode != 2 {
				t.Errorf("ExitCode: got %d, want 2", result.ExitCode)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("error %q does not contain %q", err.Error(), tt.wantErr)
			}
		})
	}
}

func TestRunAnalyze_AdapterError(t *testing.T) {
	t.Parallel()

	var stdout, stderr bytes.Buffer
	opts := AnalyzeOptions{
		Stdout: &stdout,
		Stderr: &stderr,
		Path:   "/nonexistent/path/that/does/not/exist",
	}

	result, err := RunAnalyze(context.Background(), opts)
	if err == nil {
		t.Fatal("expected error for nonexistent path, got nil")
	}
	if result.ExitCode != 2 {
		t.Errorf("ExitCode: got %d, want 2", result.ExitCode)
	}
}

func TestRunAnalyze_ContextCancellation(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately.

	var stdout, stderr bytes.Buffer
	opts := AnalyzeOptions{
		Stdout: &stdout,
		Stderr: &stderr,
		Path:   couplingFixtureDir(t),
	}

	result, err := RunAnalyze(ctx, opts)
	if err == nil {
		t.Fatal("expected error for cancelled context, got nil")
	}
	if result.ExitCode != 2 {
		t.Errorf("ExitCode: got %d, want 2", result.ExitCode)
	}

	// No partial JSON should be written.
	if stdout.Len() > 0 {
		t.Errorf("stdout should be empty on cancellation, got %d bytes", stdout.Len())
	}
}

func TestRunAnalyze_TimeoutCreatesDeadline(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	// Use a generous timeout that should not expire.
	var stdout, stderr bytes.Buffer
	opts := AnalyzeOptions{
		Stdout:  &stdout,
		Stderr:  &stderr,
		Path:    couplingFixtureDir(t),
		Timeout: 60 * time.Second,
	}

	result, err := RunAnalyze(context.Background(), opts)
	if err != nil {
		t.Fatalf("RunAnalyze returned error: %v", err)
	}
	if result.ExitCode != 0 {
		t.Errorf("ExitCode: got %d, want 0", result.ExitCode)
	}

	// Verify JSON was produced.
	if stdout.Len() == 0 {
		t.Error("stdout is empty, expected JSON output")
	}
}

func TestRunAnalyze_BoundaryValues(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	// In the coupling fixture:
	// pkga: I=1.0 (Ce=1, Ca=0), pkgb: I=0.0 (Ce=0, Ca=2), pkgc: I=1.0 (Ce=1, Ca=0)
	// Setting threshold to exactly the metric value should PASS (strict >).

	var stdout, stderr bytes.Buffer
	opts := AnalyzeOptions{
		Stdout:         &stdout,
		Stderr:         &stderr,
		Path:           couplingFixtureDir(t),
		MaxInstability: float64Ptr(1.0), // pkga and pkgc have I=1.0, which equals threshold → passes
	}

	result, err := RunAnalyze(context.Background(), opts)
	if err != nil {
		t.Fatalf("RunAnalyze returned error: %v", err)
	}
	if result.ExitCode != 0 {
		t.Errorf("ExitCode: got %d, want 0 (metric == threshold should pass)\nviolations: %v", result.ExitCode, result.Violations)
	}
}

func TestRunAnalyze_ExitCodeDistinction(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	// Exit 0: no violations.
	t.Run("exit_0_no_violations", func(t *testing.T) {
		t.Parallel()
		var stdout, stderr bytes.Buffer
		opts := AnalyzeOptions{
			Stdout: &stdout,
			Stderr: &stderr,
			Path:   couplingFixtureDir(t),
		}
		result, err := RunAnalyze(context.Background(), opts)
		if err != nil {
			t.Fatalf("RunAnalyze returned error: %v", err)
		}
		if result.ExitCode != 0 {
			t.Errorf("ExitCode: got %d, want 0", result.ExitCode)
		}
	})

	// Exit 1: threshold violations.
	t.Run("exit_1_violations", func(t *testing.T) {
		t.Parallel()
		var stdout, stderr bytes.Buffer
		opts := AnalyzeOptions{
			Stdout:         &stdout,
			Stderr:         &stderr,
			Path:           couplingFixtureDir(t),
			MaxInstability: float64Ptr(0.0),
		}
		result, err := RunAnalyze(context.Background(), opts)
		if err != nil {
			t.Fatalf("RunAnalyze returned error: %v", err)
		}
		if result.ExitCode != 1 {
			t.Errorf("ExitCode: got %d, want 1", result.ExitCode)
		}
	})

	// Exit 2: tool failure (invalid flag).
	t.Run("exit_2_invalid_flag", func(t *testing.T) {
		t.Parallel()
		var stdout, stderr bytes.Buffer
		opts := AnalyzeOptions{
			Stdout:         &stdout,
			Stderr:         &stderr,
			Path:           "/nonexistent",
			MaxInstability: float64Ptr(2.0),
		}
		result, err := RunAnalyze(context.Background(), opts)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if result.ExitCode != 2 {
			t.Errorf("ExitCode: got %d, want 2", result.ExitCode)
		}
	})

	// Exit 2: adapter error.
	t.Run("exit_2_adapter_error", func(t *testing.T) {
		t.Parallel()
		var stdout, stderr bytes.Buffer
		opts := AnalyzeOptions{
			Stdout: &stdout,
			Stderr: &stderr,
			Path:   "/nonexistent/path",
		}
		result, err := RunAnalyze(context.Background(), opts)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if result.ExitCode != 2 {
			t.Errorf("ExitCode: got %d, want 2", result.ExitCode)
		}
	})
}

// --- Task 7.8: JSON output validation ---

func TestRunAnalyze_JSONOutputValidation(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	var stdout, stderr bytes.Buffer
	opts := AnalyzeOptions{
		Stdout: &stdout,
		Stderr: &stderr,
		Path:   couplingFixtureDir(t),
	}

	_, err := RunAnalyze(context.Background(), opts)
	if err != nil {
		t.Fatalf("RunAnalyze returned error: %v", err)
	}

	// Verify JSON passes schema validation.
	data := stdout.Bytes()
	if err := metrics.Validate(data); err != nil {
		t.Errorf("JSON output failed schema validation: %v", err)
	}
}

func TestRunAnalyze_JSONOutputPrettyPrinted(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	var stdout, stderr bytes.Buffer
	opts := AnalyzeOptions{
		Stdout: &stdout,
		Stderr: &stderr,
		Path:   couplingFixtureDir(t),
	}

	_, err := RunAnalyze(context.Background(), opts)
	if err != nil {
		t.Fatalf("RunAnalyze returned error: %v", err)
	}

	output := stdout.String()

	// Pretty-printed JSON should contain newlines and indentation.
	if !strings.Contains(output, "\n") {
		t.Error("JSON output is not pretty-printed: no newlines found")
	}
	if !strings.Contains(output, "  ") {
		t.Error("JSON output is not pretty-printed: no indentation found")
	}

	// Verify it's valid JSON by unmarshaling.
	var graph metrics.ModuleGraph
	if err := json.Unmarshal([]byte(output), &graph); err != nil {
		t.Errorf("JSON output is not valid JSON: %v", err)
	}

	// Verify expected fields are present.
	if graph.SchemaVersion != "1.4" {
		t.Errorf("SchemaVersion: got %q, want %q", graph.SchemaVersion, "1.4")
	}
	if graph.Language != "go" {
		t.Errorf("Language: got %q, want %q", graph.Language, "go")
	}
	if len(graph.Modules) == 0 {
		t.Error("Modules is empty, expected at least one module")
	}
}

func TestRunAnalyze_ProvenancePopulated(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	var stdout, stderr bytes.Buffer
	opts := AnalyzeOptions{
		Stdout: &stdout,
		Stderr: &stderr,
		Path:   couplingFixtureDir(t),
	}

	result, err := RunAnalyze(context.Background(), opts)
	if err != nil {
		t.Fatalf("RunAnalyze returned error: %v", err)
	}
	if result.Graph == nil {
		t.Fatal("Graph is nil")
	}

	p := result.Graph.Provenance
	if p == nil {
		t.Fatal("Provenance is nil, want non-nil")
	}
	if p.Producer != "vibe-check" {
		t.Errorf("Provenance.Producer: got %q, want %q", p.Producer, "vibe-check")
	}
	if p.Version == "" {
		t.Error("Provenance.Version is empty, want non-empty")
	}
	if _, err := time.Parse(time.RFC3339, p.GeneratedAt); err != nil {
		t.Errorf("Provenance.GeneratedAt is not RFC3339: %v", err)
	}
	if p.Input.ModulePath != "example.com/coupling" {
		t.Errorf("Provenance.Input.ModulePath: got %q, want %q", p.Input.ModulePath, "example.com/coupling")
	}
	if p.Input.Path == "" {
		t.Error("Provenance.Input.Path is empty, want non-empty")
	}
}

func TestRunAnalyze_NoProvenance(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	var stdout, stderr bytes.Buffer
	opts := AnalyzeOptions{
		Stdout:       &stdout,
		Stderr:       &stderr,
		Path:         couplingFixtureDir(t),
		NoProvenance: true,
	}

	result, err := RunAnalyze(context.Background(), opts)
	if err != nil {
		t.Fatalf("RunAnalyze returned error: %v", err)
	}
	if result.Graph == nil {
		t.Fatal("Graph is nil")
	}
	if result.Graph.Provenance != nil {
		t.Errorf("Provenance: got %+v, want nil", result.Graph.Provenance)
	}
	if strings.Contains(stdout.String(), `"provenance"`) {
		t.Error("output contains provenance key, want omitted")
	}
}

func TestRunAnalyze_NoProvenanceDeterministic(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	run := func() string {
		var stdout, stderr bytes.Buffer
		opts := AnalyzeOptions{
			Stdout:       &stdout,
			Stderr:       &stderr,
			Path:         couplingFixtureDir(t),
			NoProvenance: true,
		}
		if _, err := RunAnalyze(context.Background(), opts); err != nil {
			t.Fatalf("RunAnalyze returned error: %v", err)
		}
		return stdout.String()
	}

	first := run()
	second := run()
	if first != second {
		t.Error("output is not byte-identical across runs with --no-provenance")
	}
}

func TestRunAnalyze_JSONOutputContainsModules(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	var stdout, stderr bytes.Buffer
	opts := AnalyzeOptions{
		Stdout: &stdout,
		Stderr: &stderr,
		Path:   couplingFixtureDir(t),
	}

	result, err := RunAnalyze(context.Background(), opts)
	if err != nil {
		t.Fatalf("RunAnalyze returned error: %v", err)
	}

	// Verify the graph contains the expected coupling fixture packages.
	if result.Graph == nil {
		t.Fatal("Graph is nil")
	}

	byName := make(map[string]metrics.ModuleResult)
	for _, m := range result.Graph.Modules {
		byName[m.Name] = m
	}

	expectedPkgs := []string{"pkga", "pkgb", "pkgc"}
	for _, name := range expectedPkgs {
		if _, ok := byName[name]; !ok {
			t.Errorf("expected package %q not found in results", name)
		}
	}
}

// --- Command-level tests: exercise analyzeCmd RunE via Execute() ---

// TestAnalyzeCommand_ExitCodes drives the analyze subcommand through the cobra
// command (RunE), rather than calling RunAnalyze directly, and asserts the
// *exitCodeError code returned by Execute(). This covers the RunE wiring:
// policy violations (exit 1), tool failures (exit 2), and — critically — the
// Flags().Changed()→pointer conversion that distinguishes an unset threshold
// from one explicitly set to zero.
func TestAnalyzeCommand_ExitCodes(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	coupling := couplingFixtureDir(t)

	tests := []struct {
		name     string
		args     []string
		wantErr  bool
		wantCode int // asserted only when wantErr is true
	}{
		{
			// Explicit zero instability threshold: pkga and pkgc have I=1.0 > 0,
			// so this is a policy violation. If the flag were treated as unset,
			// there would be no violation and Execute would return nil.
			name:     "policy_violation_instability_zero",
			args:     []string{"analyze", "--max-instability", "0", coupling},
			wantErr:  true,
			wantCode: 1,
		},
		{
			// Explicit zero distance threshold is honored: pkgb has D=1.0 > 0.
			// Pairs with no_thresholds_success below to prove the
			// Changed()→pointer wiring distinguishes "set to 0" from "not set".
			name:     "explicit_zero_distance_honored",
			args:     []string{"analyze", "--max-distance", "0", coupling},
			wantErr:  true,
			wantCode: 1,
		},
		{
			// No thresholds set: analysis succeeds with no violations (exit 0).
			// Proves the "not set" path does not spuriously violate.
			name:    "no_thresholds_success",
			args:    []string{"analyze", coupling},
			wantErr: false,
		},
		{
			// Tool failure: the target directory does not exist (exit 2).
			name:     "tool_failure_nonexistent_dir",
			args:     []string{"analyze", "/nonexistent/path/that/does/not/exist"},
			wantErr:  true,
			wantCode: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cmd := rootCmd()
			var out, errOut bytes.Buffer
			cmd.SetOut(&out)
			cmd.SetErr(&errOut)
			cmd.SetArgs(tt.args)

			err := cmd.Execute()

			if !tt.wantErr {
				if err != nil {
					t.Fatalf("Execute: unexpected error: %v\nstderr: %s", err, errOut.String())
				}
				return
			}

			if err == nil {
				t.Fatal("Execute: expected error, got nil")
			}

			var ece *exitCodeError
			if !errors.As(err, &ece) {
				t.Fatalf("Execute: error is not *exitCodeError: %T (%v)", err, err)
			}
			if ece.code != tt.wantCode {
				t.Errorf("exit code: got %d, want %d", ece.code, tt.wantCode)
			}
		})
	}
}

// --- validateFlags unit tests (pure function, no integration) ---

func TestValidateFlags(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		opts    AnalyzeOptions
		wantErr bool
	}{
		{
			name: "all_nil_passes",
			opts: AnalyzeOptions{},
		},
		{
			name: "valid_instability",
			opts: AnalyzeOptions{MaxInstability: float64Ptr(0.5)},
		},
		{
			name: "valid_instability_zero",
			opts: AnalyzeOptions{MaxInstability: float64Ptr(0.0)},
		},
		{
			name: "valid_instability_one",
			opts: AnalyzeOptions{MaxInstability: float64Ptr(1.0)},
		},
		{
			name:    "invalid_instability_above",
			opts:    AnalyzeOptions{MaxInstability: float64Ptr(1.1)},
			wantErr: true,
		},
		{
			name:    "invalid_instability_below",
			opts:    AnalyzeOptions{MaxInstability: float64Ptr(-0.1)},
			wantErr: true,
		},
		{
			name: "valid_distance",
			opts: AnalyzeOptions{MaxDistance: float64Ptr(0.5)},
		},
		{
			name:    "invalid_distance_above",
			opts:    AnalyzeOptions{MaxDistance: float64Ptr(1.5)},
			wantErr: true,
		},
		{
			name:    "invalid_distance_below",
			opts:    AnalyzeOptions{MaxDistance: float64Ptr(-0.5)},
			wantErr: true,
		},
		{
			name: "valid_lcom",
			opts: AnalyzeOptions{MaxLCOM: intPtr(1)},
		},
		{
			name: "valid_lcom_large",
			opts: AnalyzeOptions{MaxLCOM: intPtr(100)},
		},
		{
			name:    "invalid_lcom_zero",
			opts:    AnalyzeOptions{MaxLCOM: intPtr(0)},
			wantErr: true,
		},
		{
			name:    "invalid_lcom_negative",
			opts:    AnalyzeOptions{MaxLCOM: intPtr(-1)},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := validateFlags(tt.opts)
			if tt.wantErr && err == nil {
				t.Error("expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

// --- checkThresholds unit tests (pure function, no integration) ---

func TestCheckThresholds(t *testing.T) {
	t.Parallel()

	// Build a synthetic graph for threshold testing.
	graph := &metrics.ModuleGraph{
		Modules: []metrics.ModuleResult{
			{
				Module:       metrics.Module{Path: "example.com/foo", Name: "foo"},
				Instability:  0.75,
				Distance:     0.50,
				LCOM:         3,
				Abstractness: 0.0,
				Zone:         metrics.ZoneNormal,
			},
			{
				Module:       metrics.Module{Path: "example.com/bar", Name: "bar"},
				Instability:  0.25,
				Distance:     0.10,
				LCOM:         1,
				Abstractness: 0.0,
				Zone:         metrics.ZoneNormal,
			},
		},
		Cycles: []metrics.Cycle{
			{"example.com/a", "example.com/b"},
		},
	}

	tests := []struct {
		name       string
		opts       AnalyzeOptions
		wantCount  int
		wantSubstr string
	}{
		{
			name:      "no_thresholds",
			opts:      AnalyzeOptions{},
			wantCount: 0,
		},
		{
			name:       "instability_one_violation",
			opts:       AnalyzeOptions{MaxInstability: float64Ptr(0.50)},
			wantCount:  1, // foo (0.75 > 0.50), bar passes (0.25 <= 0.50)
			wantSubstr: "foo",
		},
		{
			name:      "instability_boundary_passes",
			opts:      AnalyzeOptions{MaxInstability: float64Ptr(0.75)},
			wantCount: 0, // foo (0.75 == 0.75) passes with strict >
		},
		{
			name:       "distance_one_violation",
			opts:       AnalyzeOptions{MaxDistance: float64Ptr(0.30)},
			wantCount:  1, // foo (0.50 > 0.30)
			wantSubstr: "distance",
		},
		{
			name:       "lcom_one_violation",
			opts:       AnalyzeOptions{MaxLCOM: intPtr(2)},
			wantCount:  1, // foo (3 > 2)
			wantSubstr: "lcom",
		},
		{
			name:      "lcom_boundary_passes",
			opts:      AnalyzeOptions{MaxLCOM: intPtr(3)},
			wantCount: 0, // foo (3 == 3) passes with strict >
		},
		{
			name:       "circular_deps_violation",
			opts:       AnalyzeOptions{NoCircularDeps: true},
			wantCount:  1,
			wantSubstr: "circular dependency",
		},
		{
			name:      "circular_deps_not_checked",
			opts:      AnalyzeOptions{NoCircularDeps: false},
			wantCount: 0,
		},
		{
			name: "multiple_thresholds",
			opts: AnalyzeOptions{
				MaxInstability: float64Ptr(0.50),
				MaxDistance:    float64Ptr(0.30),
				MaxLCOM:        intPtr(2),
				NoCircularDeps: true,
			},
			wantCount: 4, // foo: instability + distance + lcom, plus 1 cycle
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			violations := checkThresholds(graph, tt.opts)
			if len(violations) != tt.wantCount {
				t.Errorf("violation count: got %d, want %d\nviolations: %v", len(violations), tt.wantCount, violations)
			}
			if tt.wantSubstr != "" && len(violations) > 0 {
				found := false
				for _, v := range violations {
					if strings.Contains(strings.ToLower(v), tt.wantSubstr) {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("no violation contains %q\nviolations: %v", tt.wantSubstr, violations)
				}
			}
		})
	}
}

// --- Task 2.6: --output / -o flag ---

func TestRunAnalyze_OutputFileWritesGraphNotStdout(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	outPath := filepath.Join(t.TempDir(), "graph.json")
	var stdout, stderr bytes.Buffer
	opts := AnalyzeOptions{
		Stdout:     &stdout,
		Stderr:     &stderr,
		Path:       couplingFixtureDir(t),
		OutputPath: outPath,
	}

	result, err := RunAnalyze(context.Background(), opts)
	if err != nil {
		t.Fatalf("RunAnalyze returned error: %v", err)
	}
	if result.ExitCode != 0 {
		t.Errorf("ExitCode: got %d, want 0", result.ExitCode)
	}

	// Nothing must be echoed to stdout when writing to a file.
	if stdout.Len() != 0 {
		t.Errorf("stdout should be empty when --output is set, got %d bytes", stdout.Len())
	}

	// The file must contain schema-valid ModuleGraph JSON.
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read output file: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("output file is empty, expected JSON")
	}
	if err := metrics.Validate(data); err != nil {
		t.Errorf("output file failed schema validation: %v", err)
	}
}

func TestRunAnalyze_NoOutputFlagWritesStdout(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	var stdout, stderr bytes.Buffer
	opts := AnalyzeOptions{
		Stdout: &stdout,
		Stderr: &stderr,
		Path:   couplingFixtureDir(t),
	}

	result, err := RunAnalyze(context.Background(), opts)
	if err != nil {
		t.Fatalf("RunAnalyze returned error: %v", err)
	}
	if result.ExitCode != 0 {
		t.Errorf("ExitCode: got %d, want 0", result.ExitCode)
	}
	if stdout.Len() == 0 {
		t.Fatal("stdout is empty, expected JSON output when --output is absent")
	}
	if err := metrics.Validate(stdout.Bytes()); err != nil {
		t.Errorf("stdout JSON failed schema validation: %v", err)
	}
}

func TestRunAnalyze_UnwritableOutputPathExitsTwo(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	// A path under a nonexistent subdirectory cannot be created by os.WriteFile,
	// which does not create parent directories.
	outPath := filepath.Join(t.TempDir(), "nonexistent-subdir", "out.json")
	var stdout, stderr bytes.Buffer
	opts := AnalyzeOptions{
		Stdout:     &stdout,
		Stderr:     &stderr,
		Path:       couplingFixtureDir(t),
		OutputPath: outPath,
	}

	result, err := RunAnalyze(context.Background(), opts)
	if err == nil {
		t.Fatal("expected error for unwritable output path, got nil")
	}
	if result.ExitCode != 2 {
		t.Errorf("ExitCode: got %d, want 2", result.ExitCode)
	}
	// No partial graph must be emitted to stdout on output-file failure.
	if stdout.Len() != 0 {
		t.Errorf("stdout should be empty on output-file failure, got %d bytes", stdout.Len())
	}
}

// TestAnalyzeCommand_OutputFlagWiring drives the -o short flag through the cobra
// command (Execute) to cover the StringVarP registration and the OutputPath
// wiring, asserting the file is written and stdout stays empty.
func TestAnalyzeCommand_OutputFlagWiring(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	outPath := filepath.Join(t.TempDir(), "graph.json")
	cmd := rootCmd()
	var out, errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs([]string{"analyze", "-o", outPath, couplingFixtureDir(t)})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute: unexpected error: %v\nstderr: %s", err, errOut.String())
	}
	if out.Len() != 0 {
		t.Errorf("stdout should be empty when -o is set, got %d bytes", out.Len())
	}

	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read output file: %v", err)
	}
	if err := metrics.Validate(data); err != nil {
		t.Errorf("output file failed schema validation: %v", err)
	}
}

// --- Duplication threshold tests ---

// duplicationModule creates a temp directory with a Go module containing
// structurally duplicate functions for integration testing.
func duplicationModule(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	// go.mod
	goMod := "module test\n\ngo 1.25\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(goMod), 0o644); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}

	// main.go with two structurally identical functions.
	src := `package test

func ProcessItems(items []string) []string {
	var result []string
	for _, item := range items {
		if len(item) > 0 {
			result = append(result, item)
		}
	}
	if len(result) == 0 {
		return nil
	}
	return result
}

func FilterValues(values []string) []string {
	var output []string
	for _, val := range values {
		if len(val) > 0 {
			output = append(output, val)
		}
	}
	if len(output) == 0 {
		return nil
	}
	return output
}
`
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(src), 0o644); err != nil {
		t.Fatalf("write main.go: %v", err)
	}

	return dir
}

func TestDuplicationThreshold_Violation(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	dir := duplicationModule(t)

	var stdout, stderr bytes.Buffer
	opts := AnalyzeOptions{
		Stdout:         &stdout,
		Stderr:         &stderr,
		Path:           dir,
		MaxDuplication: float64Ptr(0.0),
	}

	result, err := RunAnalyze(context.Background(), opts)
	if err != nil {
		t.Fatalf("RunAnalyze returned error: %v", err)
	}
	if result.ExitCode != 1 {
		t.Errorf("ExitCode: got %d, want 1\nstderr: %s", result.ExitCode, stderr.String())
	}

	stderrStr := stderr.String()
	if !strings.Contains(stderrStr, "duplication") {
		t.Errorf("stderr does not contain 'duplication': %s", stderrStr)
	}
	if !strings.Contains(stderrStr, "VIOLATION") {
		t.Errorf("stderr does not contain 'VIOLATION': %s", stderrStr)
	}
}

func TestDuplicationThreshold_Pass(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	dir := duplicationModule(t)

	var stdout, stderr bytes.Buffer
	opts := AnalyzeOptions{
		Stdout:         &stdout,
		Stderr:         &stderr,
		Path:           dir,
		MaxDuplication: float64Ptr(100.0),
	}

	result, err := RunAnalyze(context.Background(), opts)
	if err != nil {
		t.Fatalf("RunAnalyze returned error: %v", err)
	}
	if result.ExitCode != 0 {
		t.Errorf("ExitCode: got %d, want 0\nstderr: %s", result.ExitCode, stderr.String())
	}
}

func TestDuplicationFlag_Validation(t *testing.T) {
	t.Parallel()

	t.Run("negative", func(t *testing.T) {
		t.Parallel()
		var stdout, stderr bytes.Buffer
		opts := AnalyzeOptions{
			Stdout:         &stdout,
			Stderr:         &stderr,
			Path:           "/nonexistent",
			MaxDuplication: float64Ptr(-1.0),
		}
		result, err := RunAnalyze(context.Background(), opts)
		if err == nil {
			t.Fatal("expected error for negative --max-duplication, got nil")
		}
		if result.ExitCode != 2 {
			t.Errorf("ExitCode: got %d, want 2", result.ExitCode)
		}
		if !strings.Contains(err.Error(), "--max-duplication") {
			t.Errorf("error %q does not contain '--max-duplication'", err.Error())
		}
	})

	t.Run("above_100", func(t *testing.T) {
		t.Parallel()
		var stdout, stderr bytes.Buffer
		opts := AnalyzeOptions{
			Stdout:         &stdout,
			Stderr:         &stderr,
			Path:           "/nonexistent",
			MaxDuplication: float64Ptr(101.0),
		}
		result, err := RunAnalyze(context.Background(), opts)
		if err == nil {
			t.Fatal("expected error for --max-duplication > 100, got nil")
		}
		if result.ExitCode != 2 {
			t.Errorf("ExitCode: got %d, want 2", result.ExitCode)
		}
		if !strings.Contains(err.Error(), "--max-duplication") {
			t.Errorf("error %q does not contain '--max-duplication'", err.Error())
		}
	})
}

// --- duplicationPercent unit tests (pure function, no integration) ---

func TestDuplicationPercent(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		m    metrics.ModuleResult
		want float64
	}{
		{
			name: "no duplications",
			m:    metrics.ModuleResult{TotalLines: 100},
			want: 0.0,
		},
		{
			name: "zero total lines",
			m: metrics.ModuleResult{
				Duplications: []metrics.Duplication{{
					Blocks: []metrics.DuplicateBlock{{File: "a.go", StartLine: 1, EndLine: 5, LineCount: 5}},
				}},
			},
			want: 0.0,
		},
		{
			name: "counts each unique block once",
			m: metrics.ModuleResult{
				TotalLines: 200,
				Duplications: []metrics.Duplication{
					{Blocks: []metrics.DuplicateBlock{{File: "a.go", StartLine: 1, EndLine: 5, LineCount: 5}}},
					{Blocks: []metrics.DuplicateBlock{{File: "b.go", StartLine: 10, EndLine: 22, LineCount: 10}}},
				},
			},
			want: 7.5,
		},
		{
			name: "identical block in two duplications counted once",
			m: metrics.ModuleResult{
				TotalLines: 100,
				Duplications: []metrics.Duplication{
					{Blocks: []metrics.DuplicateBlock{{File: "a.go", StartLine: 1, EndLine: 5, LineCount: 5}}},
					{Blocks: []metrics.DuplicateBlock{{File: "a.go", StartLine: 1, EndLine: 5, LineCount: 5}}},
				},
			},
			want: 5.0,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := duplicationPercent(tc.m); got != tc.want {
				t.Errorf("duplicationPercent: got %v, want %v", got, tc.want)
			}
		})
	}
}

// lcomDuplicationModule creates a temp Go module whose single package
// combines LCOM4 = 2 (Processor.Collect and Filter.Keep are methods on
// different types touching disjoint fields) with structurally identical
// method bodies, so both --max-lcom and --max-duplication have a real
// violation to report at their strictest settings.
func lcomDuplicationModule(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	goMod := "module test\n\ngo 1.25\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(goMod), 0o644); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}

	src := `package test

type Processor struct {
	items []string
}

func (p *Processor) Collect() []string {
	var result []string
	for _, item := range p.items {
		if len(item) > 0 {
			result = append(result, item)
		}
	}
	if len(result) == 0 {
		return nil
	}
	return result
}

type Filter struct {
	values []string
}

func (f *Filter) Keep() []string {
	var output []string
	for _, val := range f.values {
		if len(val) > 0 {
			output = append(output, val)
		}
	}
	if len(output) == 0 {
		return nil
	}
	return output
}
`
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(src), 0o644); err != nil {
		t.Fatalf("write main.go: %v", err)
	}

	return dir
}

// TestAnalyzeCommand_LcomDuplicationFlagWiring drives the analyze subcommand
// through cobra with --max-lcom and --max-duplication set together, covering
// both Flags().Changed()→pointer conversions. Both thresholds must reach the
// violation check for real: the fixture reports LCOM 2 and duplicated lines,
// so the strictest thresholds produce both violation kinds and exit code 1.
func TestAnalyzeCommand_LcomDuplicationFlagWiring(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	cmd := rootCmd()
	var out, errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs([]string{"analyze", "--max-lcom", "1", "--max-duplication", "0", lcomDuplicationModule(t)})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("Execute: expected error, got nil")
	}
	var ece *exitCodeError
	if !errors.As(err, &ece) {
		t.Fatalf("Execute: error is not *exitCodeError: %T (%v)", err, err)
	}
	if ece.code != 1 {
		t.Errorf("exit code: got %d, want 1", ece.code)
	}
	stderr := errOut.String()
	if !strings.Contains(stderr, "lcom") {
		t.Errorf("stderr does not contain an lcom violation: %s", stderr)
	}
	if !strings.Contains(stderr, "duplication") {
		t.Errorf("stderr does not contain a duplication violation: %s", stderr)
	}
}

// --- Phase 1: --store flag tests ---

func TestResolveGitMetadata_InGitRepo(t *testing.T) {
	t.Parallel()

	// The test runs inside the vibe-check git repo, so resolveGitMetadata(".")
	// should return a valid commit SHA and a branch name.
	commitSHA, branch := resolveGitMetadata(".")

	// commitSHA must be 40 hex characters.
	if len(commitSHA) != 40 {
		t.Errorf("commitSHA length: got %d, want 40 (got %q)", len(commitSHA), commitSHA)
	}
	for _, c := range commitSHA {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			t.Errorf("commitSHA contains non-hex character: %q in %q", c, commitSHA)
			break
		}
	}

	// branch must be non-empty (we're on a named branch in the test repo).
	if branch == "" {
		t.Error("branch is empty, want non-empty (running in a git repo)")
	}
}

func TestResolveGitMetadata_OutsideGitRepo(t *testing.T) {
	t.Parallel()

	// A temp directory is not a git repo.
	dir := t.TempDir()
	commitSHA, branch := resolveGitMetadata(dir)

	if commitSHA != "" {
		t.Errorf("commitSHA: got %q, want empty (not in a git repo)", commitSHA)
	}
	if branch != "" {
		t.Errorf("branch: got %q, want empty (not in a git repo)", branch)
	}
}

func TestResolveGitMetadata_DetachedHead(t *testing.T) {
	// Cannot run in parallel — creates a git repo with git commands.
	dir := t.TempDir()

	run := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}

	run("init")
	run("config", "user.email", "test@example.com")
	run("config", "user.name", "Test")
	// Create a file so we can commit.
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# test"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", "README.md")
	run("commit", "-m", "initial")
	// Detach HEAD by checking out the commit directly.
	run("checkout", "--detach")

	commitSHA, branch := resolveGitMetadata(dir)

	if len(commitSHA) != 40 {
		t.Errorf("commitSHA length: got %d, want 40 (got %q)", len(commitSHA), commitSHA)
	}
	// On detached HEAD, git rev-parse --abbrev-ref HEAD returns "HEAD".
	if branch != "HEAD" {
		t.Errorf("branch: got %q, want %q (detached HEAD)", branch, "HEAD")
	}
}

func TestRunAnalyze_StoreEnrichesProvenance(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	var stdout, stderr bytes.Buffer
	opts := AnalyzeOptions{
		Stdout: &stdout,
		Stderr: &stderr,
		Path:   couplingFixtureDir(t),
		Store:  true,
	}

	result, err := RunAnalyze(context.Background(), opts)
	if err != nil {
		t.Fatalf("RunAnalyze returned error: %v", err)
	}
	if result.Graph == nil {
		t.Fatal("Graph is nil")
	}

	p := result.Graph.Provenance
	if p == nil {
		t.Fatal("Provenance is nil, want non-nil with --store")
	}

	// Verify snapshot fields are populated.
	// commitSHA: the coupling fixture is inside the vibe-check git repo,
	// so it should resolve to a valid SHA.
	if len(p.Input.CommitSHA) != 40 {
		t.Errorf("Provenance.Input.CommitSHA length: got %d, want 40 (got %q)", len(p.Input.CommitSHA), p.Input.CommitSHA)
	}
	for _, c := range p.Input.CommitSHA {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			t.Errorf("Provenance.Input.CommitSHA contains non-hex character: %q in %q", c, p.Input.CommitSHA)
			break
		}
	}

	// branch should be non-empty (we're on a named branch).
	if p.Input.Branch == "" {
		t.Error("Provenance.Input.Branch is empty, want non-empty with --store")
	}

	// modulePath should be resolved by the adapter.
	if p.Input.ModulePath != "example.com/coupling" {
		t.Errorf("Provenance.Input.ModulePath: got %q, want %q", p.Input.ModulePath, "example.com/coupling")
	}

	// Standard provenance fields should still be present.
	if p.Producer != "vibe-check" {
		t.Errorf("Provenance.Producer: got %q, want %q", p.Producer, "vibe-check")
	}
	if p.Version == "" {
		t.Error("Provenance.Version is empty")
	}
	if _, err := time.Parse(time.RFC3339, p.GeneratedAt); err != nil {
		t.Errorf("Provenance.GeneratedAt is not RFC3339: %v", err)
	}
}

// TestRunAnalyze_CommitSHAWithoutStore mirrors TestRunAnalyze_StoreEnrichesProvenance
// without --store: commitSHA is part of input identity, so it is populated
// whenever provenance is emitted and git metadata resolves (design D5), while
// branch stays --store-gated and remains empty.
func TestRunAnalyze_CommitSHAWithoutStore(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	fixture := couplingFixtureDir(t)

	var stdout, stderr bytes.Buffer
	opts := AnalyzeOptions{
		Stdout: &stdout,
		Stderr: &stderr,
		Path:   fixture,
	}

	result, err := RunAnalyze(context.Background(), opts)
	if err != nil {
		t.Fatalf("RunAnalyze returned error: %v", err)
	}
	if result.Graph == nil {
		t.Fatal("Graph is nil")
	}

	p := result.Graph.Provenance
	if p == nil {
		t.Fatal("Provenance is nil, want non-nil without --store")
	}

	// Verify commitSHA is populated even without --store. The coupling
	// fixture is inside the vibe-check git repo, so it must resolve to the
	// full SHA of the analyzed revision, which the spec scenario pins to
	// `git rev-parse HEAD` at the analyzed path.
	if len(p.Input.CommitSHA) != 40 {
		t.Errorf("Provenance.Input.CommitSHA length: got %d, want 40 (got %q)", len(p.Input.CommitSHA), p.Input.CommitSHA)
	}
	for _, c := range p.Input.CommitSHA {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			t.Errorf("Provenance.Input.CommitSHA contains non-hex character: %q in %q", c, p.Input.CommitSHA)
			break
		}
	}
	if want := runGitCmd(fixture, "rev-parse", "HEAD"); p.Input.CommitSHA != want {
		t.Errorf("Provenance.Input.CommitSHA: got %q, want %q (git rev-parse HEAD at the analyzed path)", p.Input.CommitSHA, want)
	}

	// branch stays --store-gated: without --store it remains empty.
	if p.Input.Branch != "" {
		t.Errorf("Provenance.Input.Branch: got %q, want empty (branch is --store-gated)", p.Input.Branch)
	}

	// The serialized contract: commitSHA is present in the JSON input object
	// while the --store-gated branch key is absent (omitted, not empty).
	input := decodeProvenanceInput(t, stdout.Bytes())
	if _, ok := input["commitSHA"]; !ok {
		t.Error("provenance.input.commitSHA key absent from output, want present without --store")
	}
	if _, ok := input["branch"]; ok {
		t.Error("provenance.input.branch key present, want omitted (branch is --store-gated)")
	}

	// modulePath should be resolved by the adapter.
	if p.Input.ModulePath != "example.com/coupling" {
		t.Errorf("Provenance.Input.ModulePath: got %q, want %q", p.Input.ModulePath, "example.com/coupling")
	}

	// Standard provenance fields should still be present.
	if p.Producer != "vibe-check" {
		t.Errorf("Provenance.Producer: got %q, want %q", p.Producer, "vibe-check")
	}
	if p.Version == "" {
		t.Error("Provenance.Version is empty")
	}
	if _, err := time.Parse(time.RFC3339, p.GeneratedAt); err != nil {
		t.Errorf("Provenance.GeneratedAt is not RFC3339: %v", err)
	}
}

func TestRunAnalyze_NoProvenanceTakesPrecedenceOverStore(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	var stdout, stderr bytes.Buffer
	opts := AnalyzeOptions{
		Stdout:       &stdout,
		Stderr:       &stderr,
		Path:         couplingFixtureDir(t),
		NoProvenance: true,
		Store:        true,
	}

	result, err := RunAnalyze(context.Background(), opts)
	if err != nil {
		t.Fatalf("RunAnalyze returned error: %v", err)
	}
	if result.Graph == nil {
		t.Fatal("Graph is nil")
	}

	// --no-provenance takes precedence: provenance must be nil.
	if result.Graph.Provenance != nil {
		t.Errorf("Provenance: got %+v, want nil (--no-provenance takes precedence over --store)", result.Graph.Provenance)
	}
	if strings.Contains(stdout.String(), `"provenance"`) {
		t.Error("output contains provenance key, want omitted")
	}
}

func TestRunAnalyze_StoreWithoutGitRepo(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	// Create a temp Go module that is NOT inside a git repository.
	dir := tempGoModule(t)

	var stdout, stderr bytes.Buffer
	opts := AnalyzeOptions{
		Stdout: &stdout,
		Stderr: &stderr,
		Path:   dir,
		Store:  true,
	}

	result, err := RunAnalyze(context.Background(), opts)
	if err != nil {
		t.Fatalf("RunAnalyze returned error: %v", err)
	}
	if result.Graph == nil {
		t.Fatal("Graph is nil")
	}

	p := result.Graph.Provenance
	if p == nil {
		t.Fatal("Provenance is nil, want non-nil with --store")
	}

	// Not in a git repo: commitSHA and branch must be empty.
	if p.Input.CommitSHA != "" {
		t.Errorf("Provenance.Input.CommitSHA: got %q, want empty (not in a git repo)", p.Input.CommitSHA)
	}
	if p.Input.Branch != "" {
		t.Errorf("Provenance.Input.Branch: got %q, want empty (not in a git repo)", p.Input.Branch)
	}

	// modulePath should still be resolved from go.mod by the adapter.
	if p.Input.ModulePath != "example.com/nogit" {
		t.Errorf("Provenance.Input.ModulePath: got %q, want %q", p.Input.ModulePath, "example.com/nogit")
	}
}

// tempGoModule creates a t.TempDir containing a minimal Go module (go.mod
// plus one package file) whose module path is example.com/nogit. The
// directory is not a git repository, so git metadata resolution fails while
// Go analysis succeeds; tests that need a repository git-init the returned
// directory afterwards.
func tempGoModule(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	goMod := filepath.Join(dir, "go.mod")
	if err := os.WriteFile(goMod, []byte("module example.com/nogit\n\ngo 1.21\n"), 0o644); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}
	mainGo := filepath.Join(dir, "main.go")
	if err := os.WriteFile(mainGo, []byte("package main\n"), 0o644); err != nil {
		t.Fatalf("write main.go: %v", err)
	}
	return dir
}

// decodeProvenanceInput unmarshals a ModuleGraph JSON payload and returns the
// serialized provenance.input object as a generic map. Assertions on committed
// output use the decoded map (not the Go model) because the
// omitted-when-unknown contract for commitSHA and branch is about serialized
// keys: the keys must be absent, never present with empty-string values.
func decodeProvenanceInput(t *testing.T, data []byte) map[string]any {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("unmarshal output JSON: %v", err)
	}
	provAny, ok := doc["provenance"]
	if !ok {
		t.Fatal("provenance key absent from output, want present")
	}
	prov, ok := provAny.(map[string]any)
	if !ok {
		t.Fatalf("provenance is not a JSON object: %T", provAny)
	}
	inputAny, ok := prov["input"]
	if !ok {
		t.Fatal("provenance.input key absent from output, want present")
	}
	input, ok := inputAny.(map[string]any)
	if !ok {
		t.Fatalf("provenance.input is not a JSON object: %T", inputAny)
	}
	return input
}

// TestRunAnalyze_DegenerateGitStateOmitsCommitSHA covers the
// provenance-metadata capability's omitted-when-unknown contract for
// degenerate git states: a directory that is not a git repository and a
// freshly git init-ed repository whose HEAD is unborn both omit
// provenance.input.commitSHA while the analysis otherwise succeeds. The
// --store variant of the non-repository case supersedes the snapshot-storage
// capability's stale empty-string scenario: branch is --store-gated and
// equally unresolvable, so the serialized provenance.input object contains
// neither the commitSHA key nor the branch key: omitted, never present with
// empty-string values.
func TestRunAnalyze_DegenerateGitStateOmitsCommitSHA(t *testing.T) {
	// Not parallel: the unborn_head case shells out to git init, matching the
	// TestResolveGitMetadata_DetachedHead precedent for git-creating tests.
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	tests := []struct {
		name    string
		store   bool
		gitInit bool
	}{
		{name: "not_a_git_repository", store: false, gitInit: false},
		{name: "unborn_head", store: false, gitInit: true},
		{name: "not_a_git_repository_with_store", store: true, gitInit: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := tempGoModule(t)
			if tt.gitInit {
				// A freshly git init-ed directory has no commits: HEAD points
				// at an unborn branch, so `git rev-parse HEAD` fails and the
				// commitSHA must be omitted. The command runs with cmd.Dir
				// pinned to the temp directory, so it cannot touch or depend
				// on the outer test repository's state.
				cmd := exec.Command("git", "init")
				cmd.Dir = dir
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("git init: %v\n%s", err, out)
				}
			}

			var stdout, stderr bytes.Buffer
			opts := AnalyzeOptions{
				Stdout: &stdout,
				Stderr: &stderr,
				Path:   dir,
				Store:  tt.store,
			}

			result, err := RunAnalyze(context.Background(), opts)
			if err != nil {
				t.Fatalf("RunAnalyze returned error: %v", err)
			}
			if result.Graph == nil {
				t.Fatal("Graph is nil")
			}
			// The analysis otherwise succeeds in every degenerate git state:
			// degraded git identity never aborts the run.
			if result.ExitCode != 0 {
				t.Errorf("ExitCode: got %d, want 0\nstderr: %s", result.ExitCode, stderr.String())
			}

			// The graph must remain schema-valid with the keys omitted.
			if err := metrics.Validate(stdout.Bytes()); err != nil {
				t.Errorf("JSON output failed schema validation: %v", err)
			}

			// Assert on the decoded JSON, not the Go model: commitSHA must be
			// absent from provenance.input (never an empty string). branch is
			// absent in the non-store cases because it is --store-gated, and
			// in the store case because it cannot be resolved outside a git
			// repository.
			input := decodeProvenanceInput(t, stdout.Bytes())
			if _, ok := input["commitSHA"]; ok {
				t.Error("provenance.input.commitSHA key present, want omitted (never an empty string)")
			}
			if _, ok := input["branch"]; ok {
				t.Error("provenance.input.branch key present, want omitted (never an empty string)")
			}
			// modulePath is a required provenance field and stays populated:
			// the degenerate git state degrades identity, not the analysis.
			if got, want := input["modulePath"], "example.com/nogit"; got != want {
				t.Errorf("provenance.input.modulePath: got %v, want %q", got, want)
			}
		})
	}
}

func TestRunAnalyze_MissingGoMod(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	// A directory without go.mod — the adapter should fail.
	dir := t.TempDir()

	var stdout, stderr bytes.Buffer
	opts := AnalyzeOptions{
		Stdout: &stdout,
		Stderr: &stderr,
		Path:   dir,
		Store:  true,
	}

	result, err := RunAnalyze(context.Background(), opts)
	if err == nil {
		t.Fatal("expected error for missing go.mod, got nil")
	}
	if result.ExitCode != 2 {
		t.Errorf("ExitCode: got %d, want 2", result.ExitCode)
	}
	// The error should mention the module path issue.
	if !strings.Contains(err.Error(), "module") && !strings.Contains(err.Error(), "go.mod") {
		t.Errorf("error should mention module/go.mod: %v", err)
	}
}
