package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zero-dot-force/vibe-check/metrics"
)

// --- Fixture helpers ---------------------------------------------------------

// mkModule builds a ModuleResult with the given stored metric values. The raw
// exportedTypes/abstractTypes counts are fixed placeholders: these fixtures set
// the stored instability/abstractness/distance/lcom values directly to exercise
// specific deltas, and ComputeDelta operates on those stored values rather than
// recomputing the Martin formulas, so internal metric-formula consistency is not
// required here.
func mkModule(path string, ca, ce int, inst, abst, dist float64, lcom int) metrics.ModuleResult {
	return metrics.ModuleResult{
		Module: metrics.Module{
			Path:          path,
			Name:          path,
			Ca:            ca,
			Ce:            ce,
			ExportedTypes: 2,
			AbstractTypes: 1,
		},
		Instability:  metrics.Instability(inst),
		Abstractness: metrics.Abstractness(abst),
		Distance:     metrics.Distance(dist),
		LCOM:         metrics.LCOM(lcom),
		Zone:         metrics.ZoneNormal,
	}
}

// mkGraph builds a schema-valid ModuleGraph. Nil slices are normalized to empty
// (non-nil) slices so the marshaled document carries JSON arrays (never null),
// which metrics.Validate requires.
func mkGraph(status metrics.Status, mods []metrics.ModuleResult, cycles []metrics.Cycle, warnings []metrics.Warning) metrics.ModuleGraph {
	if mods == nil {
		mods = []metrics.ModuleResult{}
	}
	if cycles == nil {
		cycles = []metrics.Cycle{}
	}
	if warnings == nil {
		warnings = []metrics.Warning{}
	}
	return metrics.ModuleGraph{
		SchemaVersion: metrics.SchemaVersionCurrent,
		Language:      "go",
		Modules:       mods,
		Cycles:        cycles,
		Warnings:      warnings,
		Status:        status,
	}
}

// improvementFixtures returns a base/PR pair where ex/a improves (ΔCe -1,
// ΔInstability -0.20, ΔDistance -0.20, ΔLCOM -2) and a base cycle is resolved.
// Expected verdict APPROVE, direction improving.
func improvementFixtures() (base, pr metrics.ModuleGraph) {
	base = mkGraph(metrics.StatusComplete,
		[]metrics.ModuleResult{
			mkModule("ex/a", 1, 2, 0.50, 0.10, 0.40, 3),
			mkModule("ex/b", 2, 0, 0.00, 0.20, 0.80, 1),
		},
		[]metrics.Cycle{{"ex/b", "ex/a"}}, // deliberately unsorted; ComputeDelta normalizes
		nil)
	pr = mkGraph(metrics.StatusComplete,
		[]metrics.ModuleResult{
			mkModule("ex/a", 1, 1, 0.30, 0.10, 0.20, 1),
			mkModule("ex/b", 2, 0, 0.00, 0.20, 0.80, 1),
		},
		nil, nil)
	return base, pr
}

// degradeCycleFixtures returns a base/PR pair with identical module metrics but
// a cycle newly introduced in the PR. Expected verdict REQUEST_CHANGES,
// direction degrading, with a new-cycle reason.
func degradeCycleFixtures() (base, pr metrics.ModuleGraph) {
	mods := []metrics.ModuleResult{
		mkModule("ex/a", 1, 1, 0.50, 0.10, 0.40, 1),
		mkModule("ex/b", 2, 0, 0.00, 0.20, 0.80, 1),
	}
	base = mkGraph(metrics.StatusComplete, mods, nil, nil)
	pr = mkGraph(metrics.StatusComplete, mods, []metrics.Cycle{{"ex/a", "ex/b"}}, nil)
	return base, pr
}

// commentBandFixtures returns a base/PR pair where ex/a instability rises by
// 0.05 — a material shift below every REQUEST_CHANGES gate. Expected verdict
// COMMENT, direction stable.
func commentBandFixtures() (base, pr metrics.ModuleGraph) {
	base = mkGraph(metrics.StatusComplete,
		[]metrics.ModuleResult{mkModule("ex/a", 1, 1, 0.50, 0.10, 0.30, 1)}, nil, nil)
	pr = mkGraph(metrics.StatusComplete,
		[]metrics.ModuleResult{mkModule("ex/a", 1, 1, 0.55, 0.10, 0.30, 1)}, nil, nil)
	return base, pr
}

// partialBuildFixtures returns a base/PR pair where the PR is a partial build
// (Status partial plus a load-error warning) and differs structurally (ex/b
// removed, ex/c added). Expected verdict COMMENT, unreliable flag true, with the
// added/removed signal suppressed.
func partialBuildFixtures() (base, pr metrics.ModuleGraph) {
	base = mkGraph(metrics.StatusComplete,
		[]metrics.ModuleResult{
			mkModule("ex/a", 1, 1, 0.50, 0.10, 0.40, 1),
			mkModule("ex/b", 2, 0, 0.00, 0.20, 0.80, 1),
		}, nil, nil)
	pr = mkGraph(metrics.StatusPartial,
		[]metrics.ModuleResult{
			mkModule("ex/a", 1, 1, 0.50, 0.10, 0.40, 1),
			mkModule("ex/c", 0, 1, 1.00, 0.00, 0.00, 1),
		},
		nil,
		[]metrics.Warning{{Code: "load-error", Message: "failed to load ex/c"}})
	return base, pr
}

// structuralOnlyFixtures returns a base/PR pair with no shared modules (ex/a
// removed, ex/b added), no metric regression, and no cycle change. Expected
// verdict APPROVE, direction stable, with non-empty added/removed (reliable
// measurement).
func structuralOnlyFixtures() (base, pr metrics.ModuleGraph) {
	base = mkGraph(metrics.StatusComplete,
		[]metrics.ModuleResult{mkModule("ex/a", 1, 1, 0.50, 0.10, 0.40, 1)}, nil, nil)
	pr = mkGraph(metrics.StatusComplete,
		[]metrics.ModuleResult{mkModule("ex/b", 1, 1, 0.50, 0.10, 0.40, 1)}, nil, nil)
	return base, pr
}

// writeGraphFile marshals g to indented JSON, asserts it is schema-valid via
// metrics.Validate, writes it into dir under name, and returns the path.
func writeGraphFile(t *testing.T, dir, name string, g metrics.ModuleGraph) string {
	t.Helper()
	data, err := json.MarshalIndent(g, "", "  ")
	if err != nil {
		t.Fatalf("marshal fixture %s: %v", name, err)
	}
	if err := metrics.Validate(data); err != nil {
		t.Fatalf("fixture %s is not schema-valid: %v", name, err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("write fixture %s: %v", name, err)
	}
	return path
}

// writeGraphPair writes a base/PR fixture pair into a fresh temp dir and returns
// their paths.
func writeGraphPair(t *testing.T, base, pr metrics.ModuleGraph) (basePath, prPath string) {
	t.Helper()
	dir := t.TempDir()
	return writeGraphFile(t, dir, "base.json", base), writeGraphFile(t, dir, "pr.json", pr)
}

// decodedDiff mirrors the --json diff payload for test assertions.
type decodedDiff struct {
	Verdict          string          `json:"verdict"`
	Reasons          []string        `json:"reasons"`
	EntropyDirection string          `json:"entropyDirection"`
	Unreliable       bool            `json:"unreliable"`
	Modules          []metrics.Delta `json:"modules"`
	Added            []string        `json:"added"`
	Removed          []string        `json:"removed"`
	NewCycles        []metrics.Cycle `json:"newCycles"`
	ResolvedCycles   []metrics.Cycle `json:"resolvedCycles"`
}

// approxEqual reports whether two float64 deltas are equal within 1e-9,
// tolerating IEEE-754 subtraction noise in fixture deltas.
func approxEqual(got, want float64) bool {
	return math.Abs(got-want) <= 1e-9
}

// runDiffJSONViaCommand executes the diff subcommand through rootCmd and decodes
// the emitted JSON payload.
func runDiffJSONViaCommand(t *testing.T, args []string) decodedDiff {
	t.Helper()
	cmd := rootCmd()
	var out, errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs(args)
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute(%v) error: %v\nstderr: %s", args, err, errOut.String())
	}
	var decoded decodedDiff
	if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
		t.Fatalf("unmarshal diff json: %v\npayload: %s", err, out.String())
	}
	return decoded
}

// --- Task 3.5: JSON payload scenarios ---------------------------------------

func TestRunDiff_JSONScenarios(t *testing.T) {
	t.Parallel()

	type want struct {
		verdict        string
		direction      string
		unreliable     bool
		newCycles      int
		resolvedCycles int
		reasonSubstr   string // empty means expect zero reasons
	}
	tests := []struct {
		name  string
		build func() (metrics.ModuleGraph, metrics.ModuleGraph)
		want  want
	}{
		{
			name:  "improvement_approve",
			build: improvementFixtures,
			want: want{
				verdict: "APPROVE", direction: "improving",
				newCycles: 0, resolvedCycles: 1, reasonSubstr: "",
			},
		},
		{
			name:  "degradation_request_changes",
			build: degradeCycleFixtures,
			want: want{
				verdict: "REQUEST_CHANGES", direction: "degrading",
				newCycles: 1, resolvedCycles: 0, reasonSubstr: "new-cycle",
			},
		},
		{
			name:  "comment_band_stable",
			build: commentBandFixtures,
			want: want{
				verdict: "COMMENT", direction: "stable",
				newCycles: 0, resolvedCycles: 0, reasonSubstr: "materiality",
			},
		},
		{
			name:  "partial_build_unreliable",
			build: partialBuildFixtures,
			want: want{
				verdict: "COMMENT", direction: "stable", unreliable: true,
				newCycles: 0, resolvedCycles: 0, reasonSubstr: "partial-build",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			base, pr := tt.build()
			basePath, prPath := writeGraphPair(t, base, pr)

			var stdout, stderr bytes.Buffer
			result, err := RunDiff(context.Background(), DiffOptions{
				Stdout:     &stdout,
				Stderr:     &stderr,
				BasePath:   basePath,
				PRPath:     prPath,
				Thresholds: metrics.DefaultVerdictThresholds(),
				JSON:       true,
			})
			if err != nil {
				t.Fatalf("RunDiff returned error: %v", err)
			}
			if result.ExitCode != 0 {
				t.Errorf("ExitCode: got %d, want 0", result.ExitCode)
			}

			var out decodedDiff
			if err := json.Unmarshal(stdout.Bytes(), &out); err != nil {
				t.Fatalf("unmarshal diff json: %v\npayload: %s", err, stdout.String())
			}

			if out.Verdict != tt.want.verdict {
				t.Errorf("verdict: got %v, want %v", out.Verdict, tt.want.verdict)
			}
			if string(result.Verdict) != tt.want.verdict {
				t.Errorf("result.Verdict: got %v, want %v", result.Verdict, tt.want.verdict)
			}
			if out.EntropyDirection != tt.want.direction {
				t.Errorf("entropyDirection: got %v, want %v", out.EntropyDirection, tt.want.direction)
			}
			if out.Unreliable != tt.want.unreliable {
				t.Errorf("unreliable: got %v, want %v", out.Unreliable, tt.want.unreliable)
			}
			if len(out.NewCycles) != tt.want.newCycles {
				t.Errorf("newCycles count: got %v, want %v", len(out.NewCycles), tt.want.newCycles)
			}
			if len(out.ResolvedCycles) != tt.want.resolvedCycles {
				t.Errorf("resolvedCycles count: got %v, want %v", len(out.ResolvedCycles), tt.want.resolvedCycles)
			}

			if tt.want.reasonSubstr == "" {
				if len(out.Reasons) != 0 {
					t.Errorf("reasons: got %v, want none", out.Reasons)
				}
			} else {
				found := false
				for _, r := range out.Reasons {
					if strings.Contains(r, tt.want.reasonSubstr) {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("reasons %v do not contain %q", out.Reasons, tt.want.reasonSubstr)
				}
			}

			// Per-module rows MUST be sorted ascending by Path.
			for i := 1; i < len(out.Modules); i++ {
				if out.Modules[i-1].Path > out.Modules[i].Path {
					t.Errorf("modules not sorted by path: %q before %q", out.Modules[i-1].Path, out.Modules[i].Path)
				}
			}
		})
	}
}

func TestRunDiff_JSONImprovementDeltaValues(t *testing.T) {
	t.Parallel()
	base, pr := improvementFixtures()
	basePath, prPath := writeGraphPair(t, base, pr)

	var stdout, stderr bytes.Buffer
	if _, err := RunDiff(context.Background(), DiffOptions{
		Stdout: &stdout, Stderr: &stderr,
		BasePath: basePath, PRPath: prPath,
		Thresholds: metrics.DefaultVerdictThresholds(), JSON: true,
	}); err != nil {
		t.Fatalf("RunDiff returned error: %v", err)
	}

	var out decodedDiff
	if err := json.Unmarshal(stdout.Bytes(), &out); err != nil {
		t.Fatalf("unmarshal diff json: %v", err)
	}

	if len(out.Modules) != 2 {
		t.Fatalf("modules count: got %d, want 2", len(out.Modules))
	}
	a := out.Modules[0]
	if a.Path != "ex/a" {
		t.Errorf("modules[0].path: got %q, want %q", a.Path, "ex/a")
	}
	if a.Ca != 0 {
		t.Errorf("ex/a ca delta: got %d, want 0", a.Ca)
	}
	if a.Ce != -1 {
		t.Errorf("ex/a ce delta: got %d, want -1", a.Ce)
	}
	if !approxEqual(a.Instability, -0.20) {
		t.Errorf("ex/a instability delta: got %v, want -0.20", a.Instability)
	}
	if !approxEqual(a.Distance, -0.20) {
		t.Errorf("ex/a distance delta: got %v, want -0.20", a.Distance)
	}
	if a.LCOM != -2 {
		t.Errorf("ex/a lcom delta: got %d, want -2", a.LCOM)
	}

	if len(out.ResolvedCycles) != 1 {
		t.Fatalf("resolvedCycles count: got %d, want 1", len(out.ResolvedCycles))
	}
	if got := strings.Join([]string(out.ResolvedCycles[0]), " "); got != "ex/a ex/b" {
		t.Errorf("resolved cycle members: got %q, want %q", got, "ex/a ex/b")
	}
	if len(out.Reasons) != 0 {
		t.Errorf("reasons: got %v, want none for APPROVE", out.Reasons)
	}
}

func TestRunDiff_JSONDegradationReasons(t *testing.T) {
	t.Parallel()
	base, pr := degradeCycleFixtures()
	basePath, prPath := writeGraphPair(t, base, pr)

	var stdout, stderr bytes.Buffer
	result, err := RunDiff(context.Background(), DiffOptions{
		Stdout: &stdout, Stderr: &stderr,
		BasePath: basePath, PRPath: prPath,
		Thresholds: metrics.DefaultVerdictThresholds(), JSON: true,
	})
	if err != nil {
		t.Fatalf("RunDiff returned error: %v", err)
	}
	if result.Verdict != metrics.VerdictRequestChanges {
		t.Errorf("verdict: got %v, want %v", result.Verdict, metrics.VerdictRequestChanges)
	}

	var out decodedDiff
	if err := json.Unmarshal(stdout.Bytes(), &out); err != nil {
		t.Fatalf("unmarshal diff json: %v", err)
	}
	if len(out.NewCycles) != 1 {
		t.Fatalf("newCycles count: got %d, want 1", len(out.NewCycles))
	}
	if got := strings.Join([]string(out.NewCycles[0]), " "); got != "ex/a ex/b" {
		t.Errorf("new cycle members: got %q, want %q", got, "ex/a ex/b")
	}
	found := false
	for _, r := range out.Reasons {
		if strings.Contains(r, "new-cycle: ex/a ex/b") {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("reasons %v do not contain the new-cycle reason", out.Reasons)
	}
}

func TestRunDiff_PartialBuildSuppressesAddedRemoved(t *testing.T) {
	t.Parallel()
	base, pr := partialBuildFixtures()
	basePath, prPath := writeGraphPair(t, base, pr)

	var stdout, stderr bytes.Buffer
	result, err := RunDiff(context.Background(), DiffOptions{
		Stdout: &stdout, Stderr: &stderr,
		BasePath: basePath, PRPath: prPath,
		Thresholds: metrics.DefaultVerdictThresholds(), JSON: true,
	})
	if err != nil {
		t.Fatalf("RunDiff returned error: %v", err)
	}
	if result.Verdict != metrics.VerdictComment {
		t.Errorf("verdict: got %v, want %v", result.Verdict, metrics.VerdictComment)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(stdout.Bytes(), &raw); err != nil {
		t.Fatalf("unmarshal diff json: %v", err)
	}

	unreliableRaw, ok := raw["unreliable"]
	if !ok {
		t.Fatal("payload missing unreliable key")
	}
	var unreliable bool
	if err := json.Unmarshal(unreliableRaw, &unreliable); err != nil {
		t.Fatalf("unmarshal unreliable: %v", err)
	}
	if !unreliable {
		t.Error("unreliable: got false, want true")
	}
	if _, ok := raw["added"]; ok {
		t.Error("payload must not include added when unreliable")
	}
	if _, ok := raw["removed"]; ok {
		t.Error("payload must not include removed when unreliable")
	}
}

func TestRunDiff_PartialBuildTableAnnotation(t *testing.T) {
	t.Parallel()
	base, pr := partialBuildFixtures()
	basePath, prPath := writeGraphPair(t, base, pr)

	var stdout, stderr bytes.Buffer
	if _, err := RunDiff(context.Background(), DiffOptions{
		Stdout: &stdout, Stderr: &stderr,
		BasePath: basePath, PRPath: prPath,
		Thresholds: metrics.DefaultVerdictThresholds(), JSON: false,
	}); err != nil {
		t.Fatalf("RunDiff returned error: %v", err)
	}
	out := stdout.String()
	if !strings.Contains(out, "partial build") || !strings.Contains(out, "measurement unreliable") {
		t.Errorf("table missing partial-build annotation:\n%s", out)
	}
	if strings.Contains(out, "Added packages:") {
		t.Errorf("table must not include Added section when unreliable:\n%s", out)
	}
	if strings.Contains(out, "Removed packages:") {
		t.Errorf("table must not include Removed section when unreliable:\n%s", out)
	}
	if !strings.Contains(out, "Verdict: COMMENT") {
		t.Errorf("table missing COMMENT verdict:\n%s", out)
	}
}

func TestRunDiff_StructuralAddedRemovedReported(t *testing.T) {
	t.Parallel()
	base, pr := structuralOnlyFixtures()
	basePath, prPath := writeGraphPair(t, base, pr)

	// JSON: added/removed present and correct; verdict APPROVE; empty module set.
	var jsonOut, stderr bytes.Buffer
	if _, err := RunDiff(context.Background(), DiffOptions{
		Stdout: &jsonOut, Stderr: &stderr,
		BasePath: basePath, PRPath: prPath,
		Thresholds: metrics.DefaultVerdictThresholds(), JSON: true,
	}); err != nil {
		t.Fatalf("RunDiff(json) returned error: %v", err)
	}
	var out decodedDiff
	if err := json.Unmarshal(jsonOut.Bytes(), &out); err != nil {
		t.Fatalf("unmarshal diff json: %v", err)
	}
	if out.Verdict != "APPROVE" {
		t.Errorf("verdict: got %v, want APPROVE", out.Verdict)
	}
	if len(out.Modules) != 0 {
		t.Errorf("modules: got %d, want 0 (no shared modules)", len(out.Modules))
	}
	if len(out.Added) != 1 || out.Added[0] != "ex/b" {
		t.Errorf("added: got %v, want [ex/b]", out.Added)
	}
	if len(out.Removed) != 1 || out.Removed[0] != "ex/a" {
		t.Errorf("removed: got %v, want [ex/a]", out.Removed)
	}

	// Table: shows the "(no shared modules)" row and both list sections.
	var tableOut, stderr2 bytes.Buffer
	if _, err := RunDiff(context.Background(), DiffOptions{
		Stdout: &tableOut, Stderr: &stderr2,
		BasePath: basePath, PRPath: prPath,
		Thresholds: metrics.DefaultVerdictThresholds(), JSON: false,
	}); err != nil {
		t.Fatalf("RunDiff(table) returned error: %v", err)
	}
	table := tableOut.String()
	for _, want := range []string{"(no shared modules)", "Added packages:", "ex/b", "Removed packages:", "ex/a"} {
		if !strings.Contains(table, want) {
			t.Errorf("table missing %q:\n%s", want, table)
		}
	}
}

// --- Task 3.5: exit codes ----------------------------------------------------

func TestRunDiff_ExitTwoOnBadInput(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		setup   func(t *testing.T) (basePath, prPath string)
		wantSub string
	}{
		{
			name: "missing_base",
			setup: func(t *testing.T) (string, string) {
				base, pr := improvementFixtures()
				_, prPath := writeGraphPair(t, base, pr)
				return filepath.Join(t.TempDir(), "missing-base.json"), prPath
			},
			wantSub: "read base file",
		},
		{
			name: "missing_pr",
			setup: func(t *testing.T) (string, string) {
				base, pr := improvementFixtures()
				basePath, _ := writeGraphPair(t, base, pr)
				return basePath, filepath.Join(t.TempDir(), "missing-pr.json")
			},
			wantSub: "read pr file",
		},
		{
			name: "invalid_base",
			setup: func(t *testing.T) (string, string) {
				dir := t.TempDir()
				_, pr := improvementFixtures()
				prPath := writeGraphFile(t, dir, "pr.json", pr)
				badPath := filepath.Join(dir, "bad-base.json")
				// Missing required fields (modules/cycles/warnings/status).
				if err := os.WriteFile(badPath, []byte(`{"schemaVersion":"1.1","language":"go"}`), 0o644); err != nil {
					t.Fatalf("write bad base: %v", err)
				}
				return badPath, prPath
			},
			wantSub: "validate base file",
		},
		{
			name: "invalid_pr",
			setup: func(t *testing.T) (string, string) {
				dir := t.TempDir()
				base, _ := improvementFixtures()
				basePath := writeGraphFile(t, dir, "base.json", base)
				badPath := filepath.Join(dir, "bad-pr.json")
				if err := os.WriteFile(badPath, []byte(`not valid json`), 0o644); err != nil {
					t.Fatalf("write bad pr: %v", err)
				}
				return basePath, badPath
			},
			wantSub: "validate pr file",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			basePath, prPath := tt.setup(t)

			var stdout, stderr bytes.Buffer
			result, err := RunDiff(context.Background(), DiffOptions{
				Stdout: &stdout, Stderr: &stderr,
				BasePath: basePath, PRPath: prPath,
				Thresholds: metrics.DefaultVerdictThresholds(), JSON: true,
			})
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if result.ExitCode != 2 {
				t.Errorf("ExitCode: got %d, want 2", result.ExitCode)
			}
			if stdout.Len() != 0 {
				t.Errorf("stdout must be empty on error (no payload), got %d bytes: %s", stdout.Len(), stdout.String())
			}
			if !strings.Contains(err.Error(), tt.wantSub) {
				t.Errorf("error %q does not contain %q", err.Error(), tt.wantSub)
			}
		})
	}
}

// TestRunDiff_ParseErrorAfterValidation covers the defensive unmarshal branch: a
// document that passes schema validation (ca is a non-negative number) but cannot
// be unmarshaled into the typed graph (ca is not an integer).
func TestRunDiff_ParseErrorAfterValidation(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	badModule := `{"schemaVersion":"1.1","language":"go","modules":[{"path":"ex/a","name":"a","ca":1.5,"ce":0,"instability":0.5,"abstractness":0.1,"distance":0.4,"lcom":1,"exportedTypes":2,"abstractTypes":1,"zone":"normal"}],"cycles":[],"warnings":[],"status":"complete"}`
	if err := metrics.Validate([]byte(badModule)); err != nil {
		t.Fatalf("precondition: base must pass Validate, got: %v", err)
	}
	basePath := filepath.Join(dir, "base.json")
	if err := os.WriteFile(basePath, []byte(badModule), 0o644); err != nil {
		t.Fatalf("write base: %v", err)
	}
	_, pr := improvementFixtures()
	prPath := writeGraphFile(t, dir, "pr.json", pr)

	var stdout, stderr bytes.Buffer
	result, err := RunDiff(context.Background(), DiffOptions{
		Stdout: &stdout, Stderr: &stderr,
		BasePath: basePath, PRPath: prPath,
		Thresholds: metrics.DefaultVerdictThresholds(), JSON: true,
	})
	if err == nil {
		t.Fatal("expected parse error, got nil")
	}
	if result.ExitCode != 2 {
		t.Errorf("ExitCode: got %d, want 2", result.ExitCode)
	}
	if stdout.Len() != 0 {
		t.Errorf("stdout must be empty on parse error, got: %s", stdout.String())
	}
	if !strings.Contains(err.Error(), "parse base file") {
		t.Errorf("error %q does not contain 'parse base file'", err.Error())
	}
}

func TestRunDiff_ContextCancelled(t *testing.T) {
	t.Parallel()
	base, pr := improvementFixtures()
	basePath, prPath := writeGraphPair(t, base, pr)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately

	var stdout, stderr bytes.Buffer
	result, err := RunDiff(ctx, DiffOptions{
		Stdout: &stdout, Stderr: &stderr,
		BasePath: basePath, PRPath: prPath,
		Thresholds: metrics.DefaultVerdictThresholds(), JSON: true,
	})
	if err == nil {
		t.Fatal("expected error for cancelled context, got nil")
	}
	if result.ExitCode != 2 {
		t.Errorf("ExitCode: got %d, want 2", result.ExitCode)
	}
	if stdout.Len() != 0 {
		t.Errorf("stdout must be empty on cancellation, got %d bytes", stdout.Len())
	}
}

// --- Task 3.5: default human table -------------------------------------------

func TestRunDiff_HumanTableDefault(t *testing.T) {
	t.Parallel()
	base, pr := improvementFixtures()
	basePath, prPath := writeGraphPair(t, base, pr)

	var stdout, stderr bytes.Buffer
	result, err := RunDiff(context.Background(), DiffOptions{
		Stdout: &stdout, Stderr: &stderr,
		BasePath: basePath, PRPath: prPath,
		Thresholds: metrics.DefaultVerdictThresholds(), JSON: false,
	})
	if err != nil {
		t.Fatalf("RunDiff returned error: %v", err)
	}
	if result.ExitCode != 0 {
		t.Errorf("ExitCode: got %d, want 0", result.ExitCode)
	}
	out := stdout.String()
	if strings.HasPrefix(strings.TrimSpace(out), "{") {
		t.Errorf("default output looks like JSON, want a table:\n%s", out)
	}
	for _, want := range []string{
		"Per-module deltas", "Instability", "Distance", "LCOM",
		"ex/a", "Verdict: APPROVE", "Entropy direction: improving",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("table missing %q:\n%s", want, out)
		}
	}
}

// --- Task 3.5: determinism ---------------------------------------------------

func TestRunDiff_Deterministic(t *testing.T) {
	t.Parallel()

	for _, jsonMode := range []bool{true, false} {
		name := "table"
		if jsonMode {
			name = "json"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			base, pr := degradeCycleFixtures()
			basePath, prPath := writeGraphPair(t, base, pr)

			run := func() string {
				var stdout, stderr bytes.Buffer
				if _, err := RunDiff(context.Background(), DiffOptions{
					Stdout: &stdout, Stderr: &stderr,
					BasePath: basePath, PRPath: prPath,
					Thresholds: metrics.DefaultVerdictThresholds(), JSON: jsonMode,
				}); err != nil {
					t.Fatalf("RunDiff returned error: %v", err)
				}
				return stdout.String()
			}
			first := run()
			second := run()
			if first != second {
				t.Errorf("output not deterministic:\nfirst:\n%s\nsecond:\n%s", first, second)
			}
		})
	}
}

// --- Task 3.4: tighten-only override enforcement -----------------------------

func TestTightenThresholds(t *testing.T) {
	t.Parallel()
	def := metrics.DefaultVerdictThresholds()

	tests := []struct {
		name        string
		instability *float64
		distance    *float64
		lcom        *int
		newLCOM     *int
		wantErr     bool
		want        metrics.VerdictThresholds
	}{
		{name: "no_overrides", want: def},
		{name: "tighter_instability", instability: float64Ptr(0.05), want: metrics.VerdictThresholds{MaxInstabilityDelta: 0.05, MaxDistanceDelta: 0.20, MaxLCOMDelta: 2, MaxNewPackageLCOM: 12}},
		{name: "equal_instability_noop", instability: float64Ptr(0.15), want: def},
		{name: "looser_instability", instability: float64Ptr(0.16), wantErr: true},
		{name: "tighter_distance", distance: float64Ptr(0.10), want: metrics.VerdictThresholds{MaxInstabilityDelta: 0.15, MaxDistanceDelta: 0.10, MaxLCOMDelta: 2, MaxNewPackageLCOM: 12}},
		{name: "equal_distance_noop", distance: float64Ptr(0.20), want: def},
		{name: "looser_distance", distance: float64Ptr(0.21), wantErr: true},
		{name: "tighter_lcom", lcom: intPtr(1), want: metrics.VerdictThresholds{MaxInstabilityDelta: 0.15, MaxDistanceDelta: 0.20, MaxLCOMDelta: 1, MaxNewPackageLCOM: 12}},
		{name: "equal_lcom_noop", lcom: intPtr(2), want: def},
		{name: "looser_lcom", lcom: intPtr(3), wantErr: true},
		{name: "nan_instability", instability: float64Ptr(math.NaN()), wantErr: true},
		{name: "positive_inf_instability", instability: float64Ptr(math.Inf(1)), wantErr: true},
		{name: "negative_inf_instability", instability: float64Ptr(math.Inf(-1)), wantErr: true},
		{name: "negative_instability", instability: float64Ptr(-0.05), wantErr: true},
		{name: "nan_distance", distance: float64Ptr(math.NaN()), wantErr: true},
		{name: "negative_distance", distance: float64Ptr(-0.10), wantErr: true},
		{name: "negative_lcom", lcom: intPtr(-1), wantErr: true},
		{name: "tighter_new_package_lcom", newLCOM: intPtr(5), want: metrics.VerdictThresholds{MaxInstabilityDelta: 0.15, MaxDistanceDelta: 0.20, MaxLCOMDelta: 2, MaxNewPackageLCOM: 5}},
		{name: "equal_new_package_lcom_noop", newLCOM: intPtr(12), want: def},
		{name: "looser_new_package_lcom", newLCOM: intPtr(13), wantErr: true},
		{name: "negative_new_package_lcom", newLCOM: intPtr(-1), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := tightenThresholds(def, tt.instability, tt.distance, tt.lcom, tt.newLCOM)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error for looser override, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("thresholds: got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestDiffCommand_TightenOnlyRejectsLooser(t *testing.T) {
	t.Parallel()
	base, pr := improvementFixtures()
	basePath, prPath := writeGraphPair(t, base, pr)

	tests := []struct {
		name string
		flag string
		val  string
	}{
		{"instability", "--max-instability-delta", "0.30"},
		{"distance", "--max-distance-delta", "0.50"},
		{"lcom", "--max-lcom-delta", "5"},
		{"new_package_lcom", "--max-new-package-lcom", "13"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cmd := rootCmd()
			var out, errOut bytes.Buffer
			cmd.SetOut(&out)
			cmd.SetErr(&errOut)
			cmd.SetArgs([]string{"diff", tt.flag, tt.val, basePath, prPath})

			err := cmd.Execute()
			if err == nil {
				t.Fatal("expected error for looser override, got nil")
			}
			var ece *exitCodeError
			if !errors.As(err, &ece) {
				t.Fatalf("error is not *exitCodeError: %T (%v)", err, err)
			}
			if ece.code != 2 {
				t.Errorf("exit code: got %d, want 2", ece.code)
			}
			// No verdict payload may be emitted when a looser override is rejected;
			// because the inputs are valid, an empty stdout proves the tighten check
			// ran BEFORE any file read or verdict computation.
			if out.Len() != 0 {
				t.Errorf("stdout must be empty (no payload), got %d bytes: %s", out.Len(), out.String())
			}
			if !strings.Contains(errOut.String(), "looser than the protected default") {
				t.Errorf("stderr missing tighten diagnostic: %s", errOut.String())
			}
		})
	}
}

func TestDiffCommand_TightenAppliesStricter(t *testing.T) {
	t.Parallel()
	base, pr := commentBandFixtures()
	basePath, prPath := writeGraphPair(t, base, pr)

	// Baseline: default thresholds yield COMMENT for the 0.05 instability shift.
	baseline := runDiffJSONViaCommand(t, []string{"diff", "--json", basePath, prPath})
	if baseline.Verdict != "COMMENT" {
		t.Fatalf("baseline verdict: got %v, want COMMENT", baseline.Verdict)
	}

	// Tightened: --max-instability-delta 0.05 (< 0.15) makes the 0.05 shift fire
	// the inclusive gate, flipping the verdict to REQUEST_CHANGES.
	tightened := runDiffJSONViaCommand(t, []string{"diff", "--json", "--max-instability-delta", "0.05", basePath, prPath})
	if tightened.Verdict != "REQUEST_CHANGES" {
		t.Errorf("tightened verdict: got %v, want REQUEST_CHANGES", tightened.Verdict)
	}
}

func TestRunDiff_GateExitCodes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		build    func() (metrics.ModuleGraph, metrics.ModuleGraph)
		gate     bool
		wantExit int
		wantVerb metrics.Verdict
	}{
		{name: "gate_request_changes_exits_one", build: degradeCycleFixtures, gate: true, wantExit: 1, wantVerb: metrics.VerdictRequestChanges},
		{name: "gate_approve_exits_zero", build: improvementFixtures, gate: true, wantExit: 0, wantVerb: metrics.VerdictApprove},
		{name: "gate_comment_exits_zero", build: commentBandFixtures, gate: true, wantExit: 0, wantVerb: metrics.VerdictComment},
		{name: "no_gate_request_changes_exits_zero", build: degradeCycleFixtures, gate: false, wantExit: 0, wantVerb: metrics.VerdictRequestChanges},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			base, pr := tt.build()
			basePath, prPath := writeGraphPair(t, base, pr)

			var stdout, stderr bytes.Buffer
			result, err := RunDiff(context.Background(), DiffOptions{
				Stdout:     &stdout,
				Stderr:     &stderr,
				BasePath:   basePath,
				PRPath:     prPath,
				Thresholds: metrics.DefaultVerdictThresholds(),
				JSON:       true,
				Gate:       tt.gate,
			})
			if err != nil {
				t.Fatalf("RunDiff returned error: %v", err)
			}
			if result.ExitCode != tt.wantExit {
				t.Errorf("ExitCode: got %d, want %d", result.ExitCode, tt.wantExit)
			}
			if result.Verdict != tt.wantVerb {
				t.Errorf("verdict: got %v, want %v", result.Verdict, tt.wantVerb)
			}
			if stdout.Len() == 0 {
				t.Error("stdout must carry the diff payload even on a gate failure")
			}
		})
	}
}

func TestDiffCommand_GateFlagWiring(t *testing.T) {
	t.Parallel()

	t.Run("gate_request_changes_exits_one", func(t *testing.T) {
		t.Parallel()
		base, pr := degradeCycleFixtures()
		basePath, prPath := writeGraphPair(t, base, pr)

		cmd := rootCmd()
		var out, errOut bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&errOut)
		cmd.SetArgs([]string{"diff", "--gate", "--json", basePath, prPath})

		err := cmd.Execute()
		if err == nil {
			t.Fatal("expected exit-1 error for --gate REQUEST_CHANGES, got nil")
		}
		var ece *exitCodeError
		if !errors.As(err, &ece) {
			t.Fatalf("error is not *exitCodeError: %T (%v)", err, err)
		}
		if ece.code != 1 {
			t.Errorf("exit code: got %d, want 1", ece.code)
		}
		var decoded decodedDiff
		if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
			t.Fatalf("unmarshal gate payload: %v\npayload: %s", err, out.String())
		}
		if decoded.Verdict != "REQUEST_CHANGES" {
			t.Errorf("verdict: got %v, want REQUEST_CHANGES", decoded.Verdict)
		}
	})

	t.Run("gate_approve_exits_zero", func(t *testing.T) {
		t.Parallel()
		base, pr := improvementFixtures()
		basePath, prPath := writeGraphPair(t, base, pr)

		cmd := rootCmd()
		var out, errOut bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&errOut)
		cmd.SetArgs([]string{"diff", "--gate", "--json", basePath, prPath})

		if err := cmd.Execute(); err != nil {
			t.Fatalf("expected exit 0 for --gate APPROVE, got: %v\nstderr: %s", err, errOut.String())
		}
		var decoded decodedDiff
		if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
			t.Fatalf("unmarshal gate payload: %v", err)
		}
		if decoded.Verdict != "APPROVE" {
			t.Errorf("verdict: got %v, want APPROVE", decoded.Verdict)
		}
	})
}

// --- Task 3.3/3.4: command-level exit codes ----------------------------------

func TestDiffCommand_ExitCodes(t *testing.T) {
	t.Parallel()
	base, pr := degradeCycleFixtures() // valid inputs; verdict REQUEST_CHANGES
	basePath, prPath := writeGraphPair(t, base, pr)

	t.Run("valid_inputs_exit_zero_even_for_request_changes", func(t *testing.T) {
		t.Parallel()
		cmd := rootCmd()
		var out, errOut bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&errOut)
		cmd.SetArgs([]string{"diff", "--json", basePath, prPath})
		if err := cmd.Execute(); err != nil {
			t.Fatalf("Execute: unexpected error: %v\nstderr: %s", err, errOut.String())
		}
		var decoded decodedDiff
		if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if decoded.Verdict != "REQUEST_CHANGES" {
			t.Errorf("verdict: got %v, want REQUEST_CHANGES (exit still 0)", decoded.Verdict)
		}
	})

	t.Run("missing_file_exit_two", func(t *testing.T) {
		t.Parallel()
		cmd := rootCmd()
		var out, errOut bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&errOut)
		cmd.SetArgs([]string{"diff", filepath.Join(t.TempDir(), "nope.json"), prPath})
		err := cmd.Execute()
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		var ece *exitCodeError
		if !errors.As(err, &ece) {
			t.Fatalf("error is not *exitCodeError: %T", err)
		}
		if ece.code != 2 {
			t.Errorf("exit code: got %d, want 2", ece.code)
		}
		if out.Len() != 0 {
			t.Errorf("stdout must be empty on tool failure, got: %s", out.String())
		}
	})
}

// TestDiffCommand_GatePreservesExitTwo locks down design.md D3: under --gate,
// tool failures and tighten-only rejections still exit 2 with no payload.
func TestDiffCommand_GatePreservesExitTwo(t *testing.T) {
	t.Parallel()

	base, pr := improvementFixtures()
	basePath, prPath := writeGraphPair(t, base, pr)

	tests := []struct {
		name       string
		args       func() []string
		wantSubstr string
	}{
		{
			name: "bad_input_exits_two",
			args: func() []string {
				return []string{"diff", "--gate", filepath.Join(t.TempDir(), "nope.json"), prPath}
			},
			wantSubstr: "read base file",
		},
		{
			name: "looser_override_exits_two",
			args: func() []string {
				return []string{"diff", "--gate", "--max-instability-delta", "0.30", basePath, prPath}
			},
			wantSubstr: "looser than the protected default",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cmd := rootCmd()
			var out, errOut bytes.Buffer
			cmd.SetOut(&out)
			cmd.SetErr(&errOut)
			cmd.SetArgs(tt.args())

			err := cmd.Execute()
			if err == nil {
				t.Fatal("expected exit-2 error under --gate, got nil")
			}
			var ece *exitCodeError
			if !errors.As(err, &ece) {
				t.Fatalf("error is not *exitCodeError: %T (%v)", err, err)
			}
			if ece.code != 2 {
				t.Errorf("exit code: got %d, want 2", ece.code)
			}
			if out.Len() != 0 {
				t.Errorf("stdout must be empty under --gate, got %d bytes: %s", out.Len(), out.String())
			}
			if !strings.Contains(errOut.String(), tt.wantSubstr) {
				t.Errorf("stderr missing %q: %s", tt.wantSubstr, errOut.String())
			}
		})
	}
}

func TestDiffCommand_Help(t *testing.T) {
	t.Parallel()
	cmd := rootCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{"diff", "--help"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := out.String()
	for _, want := range []string{
		"diff", "--json", "--markdown", "--gate", "--max-instability-delta", "--max-distance-delta", "--max-lcom-delta", "--max-new-package-lcom",
		"--expect-base-sha", "--expect-pr-sha", "40-character lowercase hexadecimal",
	} {
		if !strings.Contains(output, want) {
			t.Errorf("help output missing %q", want)
		}
	}
}

// --- Task 4.1/4.2: --markdown output mode --------------------------------------

// diffFixtureDir holds the committed base/PR ModuleGraph fixture pairs and
// their golden files for the diff command's markdown and default-table
// outputs (tasks 4.1 and 4.2 of the deterministic-report change).
const diffFixtureDir = "testdata/diff"

// diffGoldenFixtures lists every committed base/PR fixture pair with the
// verdict behavior the pair drives:
//
//   - improved: ex/a improves on every gated metric and the base cycle is
//     resolved — APPROVE, direction improving, no reasons, one resolved
//     cycle (the spec's approve-verdict scenario).
//   - declined: ex/a crosses all three metric gates (ΔInstability +0.30,
//     ΔDistance +0.25, ΔLCOM +2) and a new ex/b→ex/c cycle appears, plus
//     one added and one removed package — REQUEST_CHANGES, direction
//     degrading, four reasons, one new cycle (the spec's
//     request-changes-verdict scenario).
//   - mixed: ex/a instability rises by 0.05, below every gate — COMMENT,
//     direction stable, the single materiality reason.
//
// The pairs mirror the in-code fixture builders above (improvementFixtures,
// degradeCycleFixtures, commentBandFixtures), so the committed goldens and
// the in-code scenario tests pin the same graphs through both surfaces.
var diffGoldenFixtures = []struct {
	name      string // fixture base name: testdata/diff/<name>-{base,pr}.json
	verdict   metrics.Verdict
	direction metrics.EntropyDirection
}{
	{name: "improved", verdict: metrics.VerdictApprove, direction: metrics.EntropyImproving},
	{name: "declined", verdict: metrics.VerdictRequestChanges, direction: metrics.EntropyDegrading},
	{name: "mixed", verdict: metrics.VerdictComment, direction: metrics.EntropyStable},
}

// diffFixturePair returns the committed base/PR fixture paths for name.
func diffFixturePair(name string) (basePath, prPath string) {
	return filepath.Join(diffFixtureDir, name+"-base.json"), filepath.Join(diffFixtureDir, name+"-pr.json")
}

// diffGoldenPath returns the committed markdown golden for a fixture pair:
// testdata/diff/<name>.golden.md.
func diffGoldenPath(name string) string {
	return filepath.Join(diffFixtureDir, name+".golden.md")
}

// diffTableGoldenPath returns the committed default-table golden for a
// fixture pair: testdata/diff/<name>.golden.table.txt. The table golden
// pins the pre-markdown default output byte-for-byte, so the spec's
// default-output-unchanged requirement is machine-checked.
func diffTableGoldenPath(name string) string {
	return filepath.Join(diffFixtureDir, name+".golden.table.txt")
}

// TestRunDiff_MarkdownJSONExclusion covers the --json/--markdown mutual
// exclusion at the RunDiff level: both flags together are a usage error —
// exit code 2, an error naming both flags, nothing on stdout — rejected
// before any file is read (the rejected cases point at a nonexistent base
// path, so a "read base file" error would prove the flag check did not run
// first). Either flag alone succeeds.
func TestRunDiff_MarkdownJSONExclusion(t *testing.T) {
	t.Parallel()

	basePath, prPath := diffFixturePair("improved")
	missingBase := filepath.Join(t.TempDir(), "missing-base.json")

	tests := []struct {
		name     string
		json     bool
		markdown bool
		basePath string
		prPath   string
		wantErr  string // empty means expect success
	}{
		{
			name: "both_flags_rejected", json: true, markdown: true,
			basePath: missingBase, prPath: prPath,
			wantErr: "--json and --markdown are mutually exclusive",
		},
		{
			name: "markdown_alone_succeeds", json: false, markdown: true,
			basePath: basePath, prPath: prPath,
		},
		{
			name: "json_alone_still_succeeds", json: true, markdown: false,
			basePath: basePath, prPath: prPath,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var stdout, stderr bytes.Buffer
			result, err := RunDiff(context.Background(), DiffOptions{
				Stdout:     &stdout,
				Stderr:     &stderr,
				BasePath:   tt.basePath,
				PRPath:     tt.prPath,
				Thresholds: metrics.DefaultVerdictThresholds(),
				JSON:       tt.json,
				Markdown:   tt.markdown,
			})
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("RunDiff returned error: %v", err)
				}
				if result.ExitCode != 0 {
					t.Errorf("ExitCode: got %d, want 0", result.ExitCode)
				}
				if stdout.Len() == 0 {
					t.Error("stdout must carry the diff report")
				}
				return
			}
			if err == nil {
				t.Fatal("expected usage error for conflicting flags, got nil")
			}
			if result.ExitCode != 2 {
				t.Errorf("ExitCode: got %d, want 2", result.ExitCode)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("error %q missing %q", err.Error(), tt.wantErr)
			}
			if stdout.Len() != 0 {
				t.Errorf("stdout must be empty on conflicting flags, got %d bytes: %s", stdout.Len(), stdout.String())
			}
			if strings.Contains(err.Error(), "read base file") {
				t.Errorf("flag validation must precede reading the inputs: %v", err)
			}
		})
	}
}

// TestDiffCommand_MarkdownFlags covers the cobra wiring of --markdown: the
// spec's both-flags scenario (exit 2 via exitCodeError with the usage error
// on stderr and nothing on stdout — with nonexistent inputs, proving the
// check precedes reading) and the markdown invocation on a REQUEST_CHANGES
// pair without --gate (markdown on stdout, exit 0 — the verdict travels in
// the payload, not the exit code).
func TestDiffCommand_MarkdownFlags(t *testing.T) {
	t.Parallel()

	declinedBase, declinedPR := diffFixturePair("declined")
	missingBase := filepath.Join(t.TempDir(), "missing-base.json")
	missingPR := filepath.Join(t.TempDir(), "missing-pr.json")

	tests := []struct {
		name       string
		args       []string
		wantExit   int
		wantStderr string
	}{
		{
			name:       "json_and_markdown_rejected",
			args:       []string{"diff", "--json", "--markdown", missingBase, missingPR},
			wantExit:   2,
			wantStderr: "--json and --markdown are mutually exclusive",
		},
		{
			name:     "markdown_request_changes_exits_zero",
			args:     []string{"diff", "--markdown", declinedBase, declinedPR},
			wantExit: 0,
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
			if tt.wantExit == 0 {
				if err != nil {
					t.Fatalf("Execute: unexpected error: %v\nstderr: %s", err, errOut.String())
				}
			} else {
				var ece *exitCodeError
				if !errors.As(err, &ece) {
					t.Fatalf("error is not *exitCodeError: %T (%v)", err, err)
				}
				if ece.code != tt.wantExit {
					t.Errorf("exit code: got %d, want %d", ece.code, tt.wantExit)
				}
			}
			if tt.wantStderr != "" && !strings.Contains(errOut.String(), tt.wantStderr) {
				t.Errorf("stderr missing %q: %s", tt.wantStderr, errOut.String())
			}
			if tt.wantStderr != "" && strings.Contains(errOut.String(), "read base file") {
				t.Errorf("flag validation must precede reading the inputs: %s", errOut.String())
			}
			if tt.wantExit == 0 {
				if !strings.HasPrefix(out.String(), "# 🏗️ Structural Entropy Diff") {
					t.Errorf("stdout must carry the markdown report, got: %s", out.String())
				}
				if !strings.Contains(out.String(), "REQUEST_CHANGES") {
					t.Errorf("markdown report must carry the verdict, got: %s", out.String())
				}
			} else if out.Len() != 0 {
				t.Errorf("stdout must be empty on conflicting flags, got %d bytes: %s", out.Len(), out.String())
			}
		})
	}
}

// TestRunDiff_MarkdownSpecScenarios pins the diff-command spec's two markdown
// scenarios at the content level: a REQUEST_CHANGES diff lists the verdict,
// every triggering reason, the per-module deltas, and the new cycles; an
// APPROVE diff lists the verdict and entropy direction with no triggering
// reasons and no new cycles.
func TestRunDiff_MarkdownSpecScenarios(t *testing.T) {
	t.Parallel()

	runMarkdown := func(t *testing.T, name string) string {
		t.Helper()
		basePath, prPath := diffFixturePair(name)
		var stdout, stderr bytes.Buffer
		result, err := RunDiff(context.Background(), DiffOptions{
			Stdout:     &stdout,
			Stderr:     &stderr,
			BasePath:   basePath,
			PRPath:     prPath,
			Thresholds: metrics.DefaultVerdictThresholds(),
			Markdown:   true,
		})
		if err != nil {
			t.Fatalf("RunDiff returned error: %v", err)
		}
		if result.ExitCode != 0 {
			t.Errorf("ExitCode: got %d, want 0 (no --gate)", result.ExitCode)
		}
		return stdout.String()
	}

	t.Run("request_changes_lists_reasons_deltas_cycles", func(t *testing.T) {
		t.Parallel()
		out := runMarkdown(t, "declined")
		for _, want := range []string{
			"REQUEST_CHANGES", "degrading",
			"new-cycle: ex/b ex/c",
			`instability: module "ex/a"`,
			`distance: module "ex/a"`,
			`lcom: module "ex/a"`,
			"`ex/a`", "`ex/b`", "`ex/c`",
			"ex/b → ex/c → ex/b",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("markdown missing %q:\n%s", want, out)
			}
		}
	})

	t.Run("approve_lists_no_reasons_or_new_cycles", func(t *testing.T) {
		t.Parallel()
		out := runMarkdown(t, "improved")
		for _, want := range []string{"APPROVE", "improving", "No new circular dependencies."} {
			if !strings.Contains(out, want) {
				t.Errorf("markdown missing %q:\n%s", want, out)
			}
		}
		for _, banned := range []string{"new-cycle:", "materiality:", "instability:", "distance:", "lcom:"} {
			if strings.Contains(out, banned) {
				t.Errorf("approve markdown must not list triggering reasons, found %q:\n%s", banned, out)
			}
		}
	})
}

// TestRunDiff_MarkdownGoldenFiles pins the --markdown output contract on the
// committed fixture pairs: for every pair, RunDiff with Markdown writes
// stdout byte-identical to the committed golden and returns the fixture's
// verdict and direction. Like the report goldens, every run doubles as a
// repeated-runs byte-stability check across machines and time — the golden
// was rendered once, and each later run must reproduce it exactly. This test
// is the single writer of the markdown goldens under -update.
func TestRunDiff_MarkdownGoldenFiles(t *testing.T) {
	t.Parallel()

	for _, fx := range diffGoldenFixtures {
		t.Run(fx.name, func(t *testing.T) {
			t.Parallel()
			basePath, prPath := diffFixturePair(fx.name)

			var stdout, stderr bytes.Buffer
			result, err := RunDiff(context.Background(), DiffOptions{
				Stdout:     &stdout,
				Stderr:     &stderr,
				BasePath:   basePath,
				PRPath:     prPath,
				Thresholds: metrics.DefaultVerdictThresholds(),
				Markdown:   true,
			})
			if err != nil {
				t.Fatalf("RunDiff returned error: %v", err)
			}
			if result.ExitCode != 0 {
				t.Errorf("ExitCode: got %d, want 0 (no --gate)", result.ExitCode)
			}
			if result.Verdict != fx.verdict {
				t.Errorf("verdict: got %v, want %v", result.Verdict, fx.verdict)
			}
			if result.Delta.Direction != fx.direction {
				t.Errorf("direction: got %v, want %v", result.Delta.Direction, fx.direction)
			}
			got := stdout.String()

			golden := diffGoldenPath(fx.name)
			if *updateGoldens {
				if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
					t.Fatalf("update golden %s: %v", golden, err)
				}
				return
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatalf("read golden %s: %v (regenerate with: go test ./cmd/vibe-check/ -update)", golden, err)
			}
			if got != string(want) {
				t.Errorf("markdown output for %s does not match the committed golden %s:\ngot:\n%s\nwant:\n%s\nIf the change is intentional, regenerate with: go test ./cmd/vibe-check/ -update",
					fx.name, golden, got, want)
			}
		})
	}
}

// TestRunDiff_DefaultTableGolden pins the spec's default-output-unchanged
// requirement: with neither --markdown nor --json, the declined fixture —
// the richest fixture, exercising per-module rows, the new-cycle list, the
// added/removed sections, the direction, the verdict, and the reasons —
// renders the pre-existing tabwriter table byte-for-byte. The golden was
// generated by the unchanged writeDiffTable renderer, so any byte drift in
// the default output fails here. This test is the single writer of the
// table golden under -update (a different file than the markdown goldens,
// so the single-writer-per-file discipline holds).
func TestRunDiff_DefaultTableGolden(t *testing.T) {
	t.Parallel()

	basePath, prPath := diffFixturePair("declined")

	var stdout, stderr bytes.Buffer
	result, err := RunDiff(context.Background(), DiffOptions{
		Stdout:     &stdout,
		Stderr:     &stderr,
		BasePath:   basePath,
		PRPath:     prPath,
		Thresholds: metrics.DefaultVerdictThresholds(),
	})
	if err != nil {
		t.Fatalf("RunDiff returned error: %v", err)
	}
	if result.ExitCode != 0 {
		t.Errorf("ExitCode: got %d, want 0", result.ExitCode)
	}
	if result.Verdict != metrics.VerdictRequestChanges {
		t.Errorf("verdict: got %v, want %v", result.Verdict, metrics.VerdictRequestChanges)
	}
	got := stdout.String()

	golden := diffTableGoldenPath("declined")
	if *updateGoldens {
		if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
			t.Fatalf("update golden %s: %v", golden, err)
		}
		return
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("read golden %s: %v (regenerate with: go test ./cmd/vibe-check/ -update)", golden, err)
	}
	if got != string(want) {
		t.Errorf("default table output does not match the committed golden %s:\ngot:\n%s\nwant:\n%s\nThe default table output must be unchanged by --markdown. If the change is intentional, regenerate with: go test ./cmd/vibe-check/ -update",
			golden, got, want)
	}
}

// TestRunDiff_MarkdownByteStable pins the spec's repeat-run scenario: two
// --markdown renders of the same fixture pair are byte-identical. Reads and
// writes no golden files, so it is safe under -update.
func TestRunDiff_MarkdownByteStable(t *testing.T) {
	t.Parallel()

	basePath, prPath := diffFixturePair("declined")
	render := func() string {
		var stdout, stderr bytes.Buffer
		if _, err := RunDiff(context.Background(), DiffOptions{
			Stdout:     &stdout,
			Stderr:     &stderr,
			BasePath:   basePath,
			PRPath:     prPath,
			Thresholds: metrics.DefaultVerdictThresholds(),
			Markdown:   true,
		}); err != nil {
			t.Fatalf("RunDiff returned error: %v", err)
		}
		return stdout.String()
	}

	first, second := render(), render()
	if first != second {
		t.Errorf("two --markdown renders of the same diff differ:\nfirst:\n%s\nsecond:\n%s", first, second)
	}
}

// TestRunDiff_MarkdownGateExitCodes covers the gate semantics under
// --markdown at the RunDiff level: --gate still maps REQUEST_CHANGES to
// exit 1 (the markdown report written to stdout first) and APPROVE to exit
// 0, and without --gate a REQUEST_CHANGES verdict exits 0. Markdown never
// touches the exit computation.
func TestRunDiff_MarkdownGateExitCodes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		fixture  string
		gate     bool
		wantExit int
	}{
		{name: "gate_request_changes_exits_one", fixture: "declined", gate: true, wantExit: 1},
		{name: "gate_approve_exits_zero", fixture: "improved", gate: true, wantExit: 0},
		{name: "no_gate_request_changes_exits_zero", fixture: "declined", gate: false, wantExit: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			basePath, prPath := diffFixturePair(tt.fixture)

			var stdout, stderr bytes.Buffer
			result, err := RunDiff(context.Background(), DiffOptions{
				Stdout:     &stdout,
				Stderr:     &stderr,
				BasePath:   basePath,
				PRPath:     prPath,
				Thresholds: metrics.DefaultVerdictThresholds(),
				Markdown:   true,
				Gate:       tt.gate,
			})
			if err != nil {
				t.Fatalf("RunDiff returned error: %v", err)
			}
			if result.ExitCode != tt.wantExit {
				t.Errorf("ExitCode: got %d, want %d", result.ExitCode, tt.wantExit)
			}
			if !strings.HasPrefix(stdout.String(), "# 🏗️ Structural Entropy Diff") {
				t.Errorf("stdout must carry the markdown report even on a gate failure, got: %s", stdout.String())
			}
		})
	}
}

// TestDiffCommand_MarkdownGateExitsOne pins the spec's gated-markdown
// scenario through the full command surface: `diff --markdown --gate` on the
// REQUEST_CHANGES fixture writes the markdown report to stdout —
// byte-identical to the committed golden — and exits 1 via exitCodeError.
// Markdown never changes the gate semantics.
func TestDiffCommand_MarkdownGateExitsOne(t *testing.T) {
	t.Parallel()

	// Under -update this test would race TestRunDiff_MarkdownGoldenFiles
	// writing the same golden; regeneration is that test's job (the single
	// writer), so this comparison-only test stands down.
	if *updateGoldens {
		t.Skip("golden regeneration is handled by TestRunDiff_MarkdownGoldenFiles")
	}

	basePath, prPath := diffFixturePair("declined")

	cmd := rootCmd()
	var out, errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs([]string{"diff", "--markdown", "--gate", basePath, prPath})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected exit-1 error for --gate REQUEST_CHANGES, got nil")
	}
	var ece *exitCodeError
	if !errors.As(err, &ece) {
		t.Fatalf("error is not *exitCodeError: %T (%v)", err, err)
	}
	if ece.code != 1 {
		t.Errorf("exit code: got %d, want 1", ece.code)
	}
	want, err := os.ReadFile(diffGoldenPath("declined"))
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	if got := out.String(); got != string(want) {
		t.Errorf("command stdout does not match the committed golden:\ngot:\n%s\nwant:\n%s", got, want)
	}
	if !strings.Contains(errOut.String(), "structural regression detected") {
		t.Errorf("stderr missing gate diagnostic: %s", errOut.String())
	}
}

// TestDiffGoldenFixtures_Contract pins the committed diff fixtures
// themselves: every base and PR document passes metrics.Validate — the same
// schema gate RunDiff enforces — so the goldens rest on schema-valid input.
func TestDiffGoldenFixtures_Contract(t *testing.T) {
	t.Parallel()

	for _, fx := range diffGoldenFixtures {
		t.Run(fx.name, func(t *testing.T) {
			t.Parallel()
			basePath, prPath := diffFixturePair(fx.name)
			for _, path := range []string{basePath, prPath} {
				data, err := os.ReadFile(path)
				if err != nil {
					t.Fatalf("read fixture %s: %v", path, err)
				}
				if err := metrics.Validate(data); err != nil {
					t.Fatalf("fixture %s is not schema-valid: %v", path, err)
				}
			}
		})
	}
}

// --- Task 2.2: input identity verification ------------------------------------

// diffSHABase and diffSHAPR are fixture commit SHAs in the canonical
// `git rev-parse` form (40 lowercase hexadecimal characters), mirroring the
// constants metrics/identity_test.go uses so the pure-helper and CLI-wiring
// layers pin the same values.
const (
	diffSHABase = "0123456789abcdef0123456789abcdef01234567"
	diffSHAPR   = "89abcdef0123456789abcdef0123456789abcdef"
)

// withGraphProvenance returns a copy of g carrying provenance with the given
// module path and commit SHA. Provenance is metadata only — it never feeds
// ComputeDelta or DecideVerdict — so the fixture's expected verdict is
// unchanged. An empty commitSHA serializes without the key (omitempty),
// matching analyze output outside a git repository.
func withGraphProvenance(g metrics.ModuleGraph, modulePath, commitSHA string) metrics.ModuleGraph {
	g.Provenance = &metrics.Provenance{
		Producer:    "vibe-check",
		Version:     "test",
		GeneratedAt: "2026-12-24T00:00:00Z",
		Input: metrics.ProvenanceInput{
			Path:       "/workspace/example",
			ModulePath: modulePath,
			CommitSHA:  commitSHA,
		},
	}
	return g
}

// TestRunDiff_IdentityVerification covers the diff-command delta's Input
// Identity Verification, Expectation Flag Validation, and Fail-Closed
// Ordering requirements at the RunDiff wiring level: identity refusals exit
// 2 with nothing on stdout, the expectation-format gate fires before either
// input file is read and before the identity checks, and matching
// expectations produce a normal verdict with exit 0. The pure helpers' own
// contracts are pinned in metrics/identity_test.go (task 2.1); this table
// pins the wiring.
func TestRunDiff_IdentityVerification(t *testing.T) {
	t.Parallel()

	const (
		baseModule = "example.com/base-module"
		prModule   = "example.com/pr-module"
		sameModule = "example.com/same-module"
	)

	baseFixture, prFixture := improvementFixtures()

	tests := []struct {
		name        string
		base        metrics.ModuleGraph
		pr          metrics.ModuleGraph
		expectBase  string
		expectPR    string
		baseMissing bool // point BasePath at a nonexistent file
		wantErr     bool
		wantExit    int
		wantVerb    metrics.Verdict // asserted when wantErr is false
		wantErrSubs []string
		notErrSubs  []string
	}{
		{
			// Input Identity Verification: mismatched module paths refused.
			name:        "mismatched_module_paths_refused",
			base:        withGraphProvenance(baseFixture, baseModule, diffSHABase),
			pr:          withGraphProvenance(prFixture, prModule, diffSHAPR),
			wantErr:     true,
			wantExit:    2,
			wantErrSubs: []string{"verify input identity", "input identity mismatch", baseModule, prModule},
		},
		{
			// Expected commit SHA mismatch refused.
			name:        "expectation_mismatch_refused",
			base:        withGraphProvenance(baseFixture, sameModule, diffSHABase),
			pr:          withGraphProvenance(prFixture, sameModule, diffSHAPR),
			expectBase:  diffSHAPR, // deliberately not the base input's SHA
			wantErr:     true,
			wantExit:    2,
			wantErrSubs: []string{"base commit identity mismatch", diffSHAPR, diffSHABase},
		},
		{
			// Expected commit SHA missing refused: provenance present but no
			// commitSHA (analyze outside a git repository).
			name:        "expectation_missing_commit_sha_refused",
			base:        withGraphProvenance(baseFixture, sameModule, ""),
			pr:          withGraphProvenance(prFixture, sameModule, diffSHAPR),
			expectBase:  diffSHABase,
			wantErr:     true,
			wantExit:    2,
			wantErrSubs: []string{"base commit identity could not be verified", diffSHABase},
		},
		{
			// Expected commit SHA missing refused: no provenance at all.
			name:        "expectation_missing_provenance_refused",
			base:        baseFixture,
			pr:          withGraphProvenance(prFixture, sameModule, diffSHAPR),
			expectBase:  diffSHABase,
			wantErr:     true,
			wantExit:    2,
			wantErrSubs: []string{"base commit identity could not be verified", diffSHABase},
		},
		{
			// Expectation Flag Validation + Fail-Closed Ordering: an
			// abbreviated SHA is rejected at flag validation, before either
			// input file is read — a nonexistent base would otherwise fail
			// with "read base file".
			name:        "abbreviated_sha_rejected_before_file_reads",
			base:        baseFixture,
			pr:          prFixture,
			expectBase:  "0123456", // abbreviated SHA
			baseMissing: true,
			wantErr:     true,
			wantExit:    2,
			wantErrSubs: []string{"--expect-base-sha", "40-character lowercase hexadecimal"},
			notErrSubs:  []string{"read base file", "read pr file"},
		},
		{
			// Fail-Closed Ordering: the format refusal fires first even when
			// the inputs would also fail the identity checks — the identity
			// checks are never reached, so neither module path may appear.
			name:        "malformed_expectation_precedes_identity_checks",
			base:        withGraphProvenance(baseFixture, baseModule, diffSHABase),
			pr:          withGraphProvenance(prFixture, prModule, diffSHAPR),
			expectPR:    strings.ToUpper(diffSHAPR), // uppercase hexadecimal
			wantErr:     true,
			wantExit:    2,
			wantErrSubs: []string{"--expect-pr-sha", "40-character lowercase hexadecimal"},
			notErrSubs:  []string{baseModule, prModule},
		},
		{
			// Expected commit SHA satisfied: matching expectations compute
			// the delta and report the verdict normally, exit 0, with no
			// skipped-check warnings (every check fired).
			name:       "matching_expectations_normal_verdict",
			base:       withGraphProvenance(baseFixture, sameModule, diffSHABase),
			pr:         withGraphProvenance(prFixture, sameModule, diffSHAPR),
			expectBase: diffSHABase,
			expectPR:   diffSHAPR,
			wantExit:   0,
			wantVerb:   metrics.VerdictApprove,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			basePath, prPath := writeGraphPair(t, tt.base, tt.pr)
			if tt.baseMissing {
				basePath = filepath.Join(t.TempDir(), "missing-base.json")
			}

			var stdout, stderr bytes.Buffer
			result, err := RunDiff(context.Background(), DiffOptions{
				Stdout:        &stdout,
				Stderr:        &stderr,
				BasePath:      basePath,
				PRPath:        prPath,
				Thresholds:    metrics.DefaultVerdictThresholds(),
				JSON:          true,
				ExpectBaseSHA: tt.expectBase,
				ExpectPRSHA:   tt.expectPR,
			})
			if tt.wantErr {
				if err == nil {
					t.Fatal("RunDiff returned nil error, want a refusal")
				}
				if result.ExitCode != tt.wantExit {
					t.Errorf("ExitCode: got %d, want %d", result.ExitCode, tt.wantExit)
				}
				if stdout.Len() != 0 {
					t.Errorf("stdout must be empty on a refusal (no payload), got %d bytes: %s", stdout.Len(), stdout.String())
				}
				for _, sub := range tt.wantErrSubs {
					if !strings.Contains(err.Error(), sub) {
						t.Errorf("error %q does not contain %q", err.Error(), sub)
					}
				}
				for _, sub := range tt.notErrSubs {
					if strings.Contains(err.Error(), sub) {
						t.Errorf("error %q must not contain %q", err.Error(), sub)
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("RunDiff returned error: %v", err)
			}
			if result.ExitCode != tt.wantExit {
				t.Errorf("ExitCode: got %d, want %d", result.ExitCode, tt.wantExit)
			}
			if result.Verdict != tt.wantVerb {
				t.Errorf("verdict: got %v, want %v", result.Verdict, tt.wantVerb)
			}
			var out decodedDiff
			if err := json.Unmarshal(stdout.Bytes(), &out); err != nil {
				t.Fatalf("unmarshal diff json: %v\npayload: %s", err, stdout.String())
			}
			if out.Verdict != string(tt.wantVerb) {
				t.Errorf("payload verdict: got %v, want %v", out.Verdict, tt.wantVerb)
			}
			if strings.Contains(stderr.String(), "warning:") {
				t.Errorf("stderr must carry no skipped-check warnings when every check fired, got: %s", stderr.String())
			}
		})
	}
}

// TestIdentitySkipWarnings pins the Skipped-Check Warning requirement's
// derivation: which absent data produces which warning, and that full
// coverage produces none. RunDiff-level behavior (stderr-only, payload
// untouched) is pinned by TestRunDiff_SkippedCheckWarningPreservesGoldens;
// this table covers the derivation's branches directly, including the
// empty-modulePath branch that metrics.Validate keeps unreachable through
// RunDiff.
func TestIdentitySkipWarnings(t *testing.T) {
	t.Parallel()

	provenanced := func(modulePath string) *metrics.ModuleGraph {
		return &metrics.ModuleGraph{Provenance: &metrics.Provenance{
			Input: metrics.ProvenanceInput{ModulePath: modulePath},
		}}
	}

	tests := []struct {
		name       string
		base       *metrics.ModuleGraph
		pr         *metrics.ModuleGraph
		expectBase string
		expectPR   string
		wantCount  int
		wantSubs   []string
		notSubs    []string
	}{
		{
			name:       "full_coverage_emits_no_warnings",
			base:       provenanced("example.com/mod"),
			pr:         provenanced("example.com/mod"),
			expectBase: diffSHABase,
			expectPR:   diffSHAPR,
		},
		{
			// Both sides carry modulePath, so the module check fires; only
			// the uncovered commit checks warn.
			name:      "uncovered_sides_warn_commit_identity_only",
			base:      provenanced("example.com/mod"),
			pr:        provenanced("example.com/mod"),
			wantCount: 2,
			wantSubs: []string{
				"skipped base commit identity check: no --expect-base-sha expectation given",
				"skipped PR commit identity check: no --expect-pr-sha expectation given",
			},
			notSubs: []string{"skipped module identity check"},
		},
		{
			// The absent-provenance fallback: every check is skipped and
			// every skip is named.
			name:      "absent_provenance_warns_module_and_commit_identity",
			base:      &metrics.ModuleGraph{},
			pr:        &metrics.ModuleGraph{},
			wantCount: 4,
			wantSubs: []string{
				"skipped module identity check: base input has no provenance",
				"skipped module identity check: PR input has no provenance",
				"skipped base commit identity check",
				"skipped PR commit identity check",
			},
		},
		{
			// Provenance present but modulePath empty: unreachable through
			// RunDiff (metrics.Validate rejects it), pinned here so the
			// derivation stays in lockstep with the pure helper's skip
			// predicate.
			name:      "empty_module_path_warns_module_identity",
			base:      provenanced(""),
			pr:        provenanced("example.com/mod"),
			wantCount: 3,
			wantSubs: []string{
				"skipped module identity check: base input has no provenance.input.modulePath",
				"skipped base commit identity check",
				"skipped PR commit identity check",
			},
			notSubs: []string{"PR input has no provenance"},
		},
		{
			// Nil graphs are tolerated, mirroring the pure helper.
			name:      "nil_graphs_tolerated",
			wantCount: 4,
			wantSubs: []string{
				"skipped module identity check: base input has no provenance",
				"skipped module identity check: PR input has no provenance",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			warnings := identitySkipWarnings(tt.base, tt.pr, tt.expectBase, tt.expectPR)
			if len(warnings) != tt.wantCount {
				t.Errorf("warning count: got %d (%v), want %d", len(warnings), warnings, tt.wantCount)
			}
			joined := strings.Join(warnings, "\n")
			for _, sub := range tt.wantSubs {
				if !strings.Contains(joined, sub) {
					t.Errorf("warnings %q do not contain %q", joined, sub)
				}
			}
			for _, sub := range tt.notSubs {
				if strings.Contains(joined, sub) {
					t.Errorf("warnings %q must not contain %q", joined, sub)
				}
			}
		})
	}
}

// TestRunDiff_SkippedCheckWarningPreservesGoldens pins the Skipped-Check
// Warning requirement's payload contract on the provenance-less committed
// fixture pairs: with no expectation flags every identity check is skipped,
// each skipped check is named in a warning on standard error, and the report
// payload stays byte-identical to the committed goldens — a warning never
// enters the report bytes.
func TestRunDiff_SkippedCheckWarningPreservesGoldens(t *testing.T) {
	t.Parallel()

	// Under -update the golden-writer tests may rewrite these files
	// concurrently; regeneration is their job (single writer per file).
	if *updateGoldens {
		t.Skip("golden regeneration is handled by TestRunDiff_MarkdownGoldenFiles and TestRunDiff_DefaultTableGolden")
	}

	tests := []struct {
		name     string
		fixture  string
		markdown bool
		goldenFn func(string) string
	}{
		{name: "improved_markdown", fixture: "improved", markdown: true, goldenFn: diffGoldenPath},
		{name: "declined_markdown", fixture: "declined", markdown: true, goldenFn: diffGoldenPath},
		{name: "declined_table", fixture: "declined", markdown: false, goldenFn: diffTableGoldenPath},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			basePath, prPath := diffFixturePair(tt.fixture)

			var stdout, stderr bytes.Buffer
			result, err := RunDiff(context.Background(), DiffOptions{
				Stdout:     &stdout,
				Stderr:     &stderr,
				BasePath:   basePath,
				PRPath:     prPath,
				Thresholds: metrics.DefaultVerdictThresholds(),
				Markdown:   tt.markdown,
			})
			if err != nil {
				t.Fatalf("RunDiff returned error: %v", err)
			}
			if result.ExitCode != 0 {
				t.Errorf("ExitCode: got %d, want 0 (a skipped check is never a refusal)", result.ExitCode)
			}

			got := stdout.String()
			want, err := os.ReadFile(tt.goldenFn(tt.fixture))
			if err != nil {
				t.Fatalf("read golden: %v", err)
			}
			if got != string(want) {
				t.Errorf("report payload for %s is not byte-identical to the committed golden:\ngot:\n%s\nwant:\n%s", tt.fixture, got, want)
			}

			// The skipped checks are named on standard error, never silently
			// skipped: both inputs lack provenance, so the module-identity
			// check cannot fire, and no expectation covers either side.
			for _, sub := range []string{
				"skipped module identity check: base input has no provenance",
				"skipped module identity check: PR input has no provenance",
				"skipped base commit identity check",
				"skipped PR commit identity check",
			} {
				if !strings.Contains(stderr.String(), sub) {
					t.Errorf("stderr missing %q: %s", sub, stderr.String())
				}
			}
			if strings.Contains(got, "warning:") {
				t.Errorf("report payload must not carry warnings:\n%s", got)
			}
		})
	}
}

// TestDiffCommand_ExpectationFlags covers the cobra wiring of
// --expect-base-sha/--expect-pr-sha: a malformed expectation exits 2 via
// exitCodeError with the diagnostic on stderr and nothing on stdout — with
// nonexistent inputs, proving flag validation precedes the file reads — a
// module-path mismatch on valid inputs exits 2 with no payload, and matching
// expectations exit 0 with the normal verdict payload.
func TestDiffCommand_ExpectationFlags(t *testing.T) {
	t.Parallel()

	const (
		baseModule = "example.com/base-module"
		prModule   = "example.com/pr-module"
		sameModule = "example.com/same-module"
	)

	baseFixture, prFixture := improvementFixtures()
	mismatchBase, mismatchPR := writeGraphPair(t,
		withGraphProvenance(baseFixture, baseModule, diffSHABase),
		withGraphProvenance(prFixture, prModule, diffSHAPR))
	matchBase, matchPR := writeGraphPair(t,
		withGraphProvenance(baseFixture, sameModule, diffSHABase),
		withGraphProvenance(prFixture, sameModule, diffSHAPR))
	missingBase := filepath.Join(t.TempDir(), "missing-base.json")
	missingPR := filepath.Join(t.TempDir(), "missing-pr.json")

	tests := []struct {
		name       string
		args       []string
		wantExit   int
		wantStderr []string
		notStderr  []string
	}{
		{
			name:       "malformed_expectation_exits_two_before_reads",
			args:       []string{"diff", "--json", "--expect-base-sha", "0123456", missingBase, missingPR},
			wantExit:   2,
			wantStderr: []string{"--expect-base-sha", "40-character lowercase hexadecimal"},
			notStderr:  []string{"read base file", "read pr file"},
		},
		{
			name:       "module_mismatch_exits_two_no_payload",
			args:       []string{"diff", "--json", mismatchBase, mismatchPR},
			wantExit:   2,
			wantStderr: []string{"input identity mismatch", baseModule, prModule},
			notStderr:  []string{"warning:"},
		},
		{
			name:     "matching_expectations_exit_zero",
			args:     []string{"diff", "--json", "--expect-base-sha", diffSHABase, "--expect-pr-sha", diffSHAPR, matchBase, matchPR},
			wantExit: 0,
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
			if tt.wantExit == 0 {
				if err != nil {
					t.Fatalf("Execute: unexpected error: %v\nstderr: %s", err, errOut.String())
				}
				var decoded decodedDiff
				if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
					t.Fatalf("unmarshal payload: %v\npayload: %s", err, out.String())
				}
				if decoded.Verdict != "APPROVE" {
					t.Errorf("verdict: got %v, want APPROVE", decoded.Verdict)
				}
				if strings.Contains(errOut.String(), "warning:") {
					t.Errorf("stderr must carry no skipped-check warnings when every check fired, got: %s", errOut.String())
				}
				return
			}
			var ece *exitCodeError
			if !errors.As(err, &ece) {
				t.Fatalf("error is not *exitCodeError: %T (%v)", err, err)
			}
			if ece.code != tt.wantExit {
				t.Errorf("exit code: got %d, want %d", ece.code, tt.wantExit)
			}
			if out.Len() != 0 {
				t.Errorf("stdout must be empty on a refusal, got %d bytes: %s", out.Len(), out.String())
			}
			for _, sub := range tt.wantStderr {
				if !strings.Contains(errOut.String(), sub) {
					t.Errorf("stderr missing %q: %s", sub, errOut.String())
				}
			}
			for _, sub := range tt.notStderr {
				if strings.Contains(errOut.String(), sub) {
					t.Errorf("stderr must not contain %q: %s", sub, errOut.String())
				}
			}
		})
	}
}

// --- Task 2.3: committed identity fixtures ------------------------------------

// diffIdentityFixtureSHA is the commit SHA both files of the `expectation`
// fixture pair carry in provenance.input.commitSHA — a full 40-character
// lowercase hexadecimal git commit SHA, exactly the form `git rev-parse`
// produces and the --expect-base-sha/--expect-pr-sha flags demand. Both
// sides of the pair pin the same value, so a single SHA exercises each
// flag's matching-expectation path.
const diffIdentityFixtureSHA = "42804c964033c1f854a3b78e6011ba0a866a1320"

// diffIdentityFixtures lists the committed input-identity fixture pairs
// (task 2.3) with the provenance identity values each side carries. The
// module content of every pair is the improvementFixtures graphs, so — like
// the golden pairs — the committed corpus and the in-code scenario tests pin
// the same graphs; only the provenance differs:
//
//   - modulemismatch: same-schema pair whose provenance.input.modulePath
//     values differ and whose inputs carry no commitSHA, so the module
//     check is the pair's only identity datum. Diffing the pair reproduces
//     the exit-2 input-identity refusal against committed data.
//   - expectation: identical modulePath and identical commitSHA on both
//     sides, so matching --expect-base-sha/--expect-pr-sha expectations
//     (either or both) pass while the metric deltas still drive a normal
//     APPROVE verdict.
var diffIdentityFixtures = []struct {
	name           string // fixture base name: testdata/diff/<name>-{base,pr}.json
	baseModulePath string
	prModulePath   string
	baseCommitSHA  string // "" means provenance.input carries no commitSHA
	prCommitSHA    string // "" means provenance.input carries no commitSHA
	// wantVerifyErrSubs are substrings of the error metrics.VerifyInputIdentity
	// must return when handed the pair's own commitSHAs as expectations;
	// empty means the helper must return nil.
	wantVerifyErrSubs []string
}{
	{
		name:              "modulemismatch",
		baseModulePath:    "github.com/zero-dot-force/vibe-check",
		prModulePath:      "github.com/other/mod",
		wantVerifyErrSubs: []string{"input identity mismatch", "github.com/zero-dot-force/vibe-check", "github.com/other/mod"},
	},
	{
		name:           "expectation",
		baseModulePath: "github.com/zero-dot-force/vibe-check",
		prModulePath:   "github.com/zero-dot-force/vibe-check",
		baseCommitSHA:  diffIdentityFixtureSHA,
		prCommitSHA:    diffIdentityFixtureSHA,
	},
}

// TestDiffIdentityFixtures_Contract pins the committed identity fixture
// pairs themselves (task 2.3), mirroring TestDiffGoldenFixtures_Contract:
// every file passes metrics.Validate — the same schema gate RunDiff
// enforces — at schema version 1.4, carries the provenance identity values
// the pair is named for, and produces the pure helper's expected outcome —
// the modulemismatch pair triggers the VerifyInputIdentity refusal, the
// expectation pair's identical commitSHAs satisfy matching expectations.
func TestDiffIdentityFixtures_Contract(t *testing.T) {
	t.Parallel()

	for _, fx := range diffIdentityFixtures {
		t.Run(fx.name, func(t *testing.T) {
			t.Parallel()
			basePath, prPath := diffFixturePair(fx.name)

			var base, pr metrics.ModuleGraph
			for _, side := range []struct {
				label string
				path  string
				g     *metrics.ModuleGraph
			}{
				{label: "base", path: basePath, g: &base},
				{label: "pr", path: prPath, g: &pr},
			} {
				data, err := os.ReadFile(side.path)
				if err != nil {
					t.Fatalf("read fixture %s: %v", side.path, err)
				}
				if err := metrics.Validate(data); err != nil {
					t.Fatalf("fixture %s is not schema-valid: %v", side.path, err)
				}
				if err := json.Unmarshal(data, side.g); err != nil {
					t.Fatalf("parse fixture %s: %v", side.path, err)
				}
				// Task 2.3 pins the identity pairs at the schema version that
				// was current when they were authored; like the golden pairs
				// (which intentionally stay at 1.3), they remain valid under
				// metrics.Validate's backward compatibility.
				if side.g.SchemaVersion != "1.4" {
					t.Errorf("%s schemaVersion: got %q, want %q", side.label, side.g.SchemaVersion, "1.4")
				}
				if side.g.Provenance == nil {
					t.Fatalf("%s fixture carries no provenance", side.label)
				}
			}

			if got := base.Provenance.Input.ModulePath; got != fx.baseModulePath {
				t.Errorf("base provenance.input.modulePath: got %q, want %q", got, fx.baseModulePath)
			}
			if got := pr.Provenance.Input.ModulePath; got != fx.prModulePath {
				t.Errorf("pr provenance.input.modulePath: got %q, want %q", got, fx.prModulePath)
			}
			if got := base.Provenance.Input.CommitSHA; got != fx.baseCommitSHA {
				t.Errorf("base provenance.input.commitSHA: got %q, want %q", got, fx.baseCommitSHA)
			}
			if got := pr.Provenance.Input.CommitSHA; got != fx.prCommitSHA {
				t.Errorf("pr provenance.input.commitSHA: got %q, want %q", got, fx.prCommitSHA)
			}

			err := metrics.VerifyInputIdentity(&base, &pr, fx.baseCommitSHA, fx.prCommitSHA)
			if len(fx.wantVerifyErrSubs) == 0 {
				if err != nil {
					t.Errorf("VerifyInputIdentity returned error, want nil for a matching identity: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("VerifyInputIdentity returned nil, want the input-identity refusal")
			}
			for _, sub := range fx.wantVerifyErrSubs {
				if !strings.Contains(err.Error(), sub) {
					t.Errorf("VerifyInputIdentity error %q does not contain %q", err.Error(), sub)
				}
			}
		})
	}
}

// TestRunDiff_IdentityFixtures exercises the committed identity pairs
// through the full RunDiff wiring — the same reproduction a reader gets by
// running the command against the committed files. The modulemismatch pair
// is refused with exit 2 and no payload (the refusal precedes the
// skip-warning derivation, so stderr carries no warnings), and the
// expectation pair's identical commitSHAs satisfy every expectation-flag
// combination: both flags exit 0 with the normal APPROVE verdict and no
// warnings, while each single flag leaves the other side's commit check
// skipped and named on standard error (the module check always fires —
// both sides carry a modulePath).
func TestRunDiff_IdentityFixtures(t *testing.T) {
	t.Parallel()

	t.Run("modulemismatch_refused", func(t *testing.T) {
		t.Parallel()
		basePath, prPath := diffFixturePair("modulemismatch")

		var stdout, stderr bytes.Buffer
		result, err := RunDiff(context.Background(), DiffOptions{
			Stdout:     &stdout,
			Stderr:     &stderr,
			BasePath:   basePath,
			PRPath:     prPath,
			Thresholds: metrics.DefaultVerdictThresholds(),
			JSON:       true,
		})
		if err == nil {
			t.Fatal("RunDiff returned nil error, want the input-identity refusal")
		}
		if result.ExitCode != 2 {
			t.Errorf("ExitCode: got %d, want 2", result.ExitCode)
		}
		if stdout.Len() != 0 {
			t.Errorf("stdout must be empty on a refusal (no payload), got %d bytes: %s", stdout.Len(), stdout.String())
		}
		for _, sub := range []string{
			"verify input identity",
			"input identity mismatch",
			"github.com/zero-dot-force/vibe-check",
			"github.com/other/mod",
		} {
			if !strings.Contains(err.Error(), sub) {
				t.Errorf("error %q does not contain %q", err.Error(), sub)
			}
		}
		if strings.Contains(stderr.String(), "warning:") {
			t.Errorf("stderr must carry no skipped-check warnings on a refusal, got: %s", stderr.String())
		}
	})

	t.Run("expectation_flags", func(t *testing.T) {
		t.Parallel()
		basePath, prPath := diffFixturePair("expectation")

		tests := []struct {
			name        string
			expectBase  string
			expectPR    string
			wantWarning []string // substrings that must appear on stderr
			notWarning  []string // substrings that must never appear on stderr
		}{
			{
				name:       "both_flags_match_exit_zero_no_warnings",
				expectBase: diffIdentityFixtureSHA,
				expectPR:   diffIdentityFixtureSHA,
				notWarning: []string{"warning:"},
			},
			{
				name:        "base_flag_only_skips_pr_check",
				expectBase:  diffIdentityFixtureSHA,
				wantWarning: []string{"skipped PR commit identity check: no --expect-pr-sha expectation given"},
				notWarning:  []string{"skipped base commit identity check", "skipped module identity check"},
			},
			{
				name:        "pr_flag_only_skips_base_check",
				expectPR:    diffIdentityFixtureSHA,
				wantWarning: []string{"skipped base commit identity check: no --expect-base-sha expectation given"},
				notWarning:  []string{"skipped PR commit identity check", "skipped module identity check"},
			},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				var stdout, stderr bytes.Buffer
				result, err := RunDiff(context.Background(), DiffOptions{
					Stdout:        &stdout,
					Stderr:        &stderr,
					BasePath:      basePath,
					PRPath:        prPath,
					Thresholds:    metrics.DefaultVerdictThresholds(),
					JSON:          true,
					ExpectBaseSHA: tt.expectBase,
					ExpectPRSHA:   tt.expectPR,
				})
				if err != nil {
					t.Fatalf("RunDiff returned error: %v", err)
				}
				if result.ExitCode != 0 {
					t.Errorf("ExitCode: got %d, want 0", result.ExitCode)
				}
				if result.Verdict != metrics.VerdictApprove {
					t.Errorf("verdict: got %v, want %v", result.Verdict, metrics.VerdictApprove)
				}
				var out decodedDiff
				if err := json.Unmarshal(stdout.Bytes(), &out); err != nil {
					t.Fatalf("unmarshal diff json: %v\npayload: %s", err, stdout.String())
				}
				if out.Verdict != "APPROVE" {
					t.Errorf("payload verdict: got %v, want APPROVE", out.Verdict)
				}
				if out.EntropyDirection != "improving" {
					t.Errorf("entropyDirection: got %v, want improving", out.EntropyDirection)
				}
				for _, sub := range tt.wantWarning {
					if !strings.Contains(stderr.String(), sub) {
						t.Errorf("stderr missing %q: %s", sub, stderr.String())
					}
				}
				for _, sub := range tt.notWarning {
					if strings.Contains(stderr.String(), sub) {
						t.Errorf("stderr must not contain %q: %s", sub, stderr.String())
					}
				}
			})
		}
	})
}
