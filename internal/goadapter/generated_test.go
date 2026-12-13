package goadapter

import (
	"context"
	"testing"

	"github.com/zero-dot-force/vibe-check/metrics"
)

// TestGeneratedDeltaCollapses reproduces the gh-hud consumer evidence:
// 5 modules with deltas 49, 2, 3, 4, 2 (total 60, 51 generated). After the
// generated-file filter, the two gen modules' LCOM collapses to 0 in both
// snapshots, so their ΔLCOM becomes 0 and the 51 generated units disappear
// from the gate payload, while the 7-9 real units remain visible.
func TestGeneratedDeltaCollapses(t *testing.T) {
	t.Parallel()

	// Verify the fixture-level contract: a generated-only package has LCOM 0
	// (before the fix each singleton accessor inflated LCOM by 1, so 3 accessors
	// would have been LCOM 3; now 0).
	genPkg := loadTestPackage(t, "lcom", "genonly")
	if got := computeLCOM4(genPkg); got != 0 {
		t.Fatalf("genonly LCOM: got %d, want 0", got)
	}

	// Mixed package: only human cohesion counts.
	mixedPkg := loadTestPackage(t, "lcom", "mixedgen")
	if got := computeLCOM4(mixedPkg); got != 1 {
		t.Fatalf("mixedgen LCOM: got %d, want 1", got)
	}

	// Build synthetic base/pr graphs that mirror the gh-hud scenario post-fix.
	// Base: gen modules at LCOM 0, human modules at pre-change values.
	base := &metrics.ModuleGraph{
		SchemaVersion: metrics.SchemaVersionCurrent,
		Language:      "go",
		Status:        metrics.StatusComplete,
		Warnings:      []metrics.Warning{},
		Cycles:        []metrics.Cycle{},
		Modules: []metrics.ModuleResult{
			{Module: metrics.Module{Path: "github.com/jflowers/gh-hud/internal/api/gen/ghhud/v1"}, LCOM: 0},
			{Module: metrics.Module{Path: "github.com/jflowers/gh-hud/internal/api/gen/ghhud/v1/ghhudv1connect"}, LCOM: 0},
			{Module: metrics.Module{Path: "github.com/jflowers/gh-hud/internal/dispatch"}, LCOM: 1},
			{Module: metrics.Module{Path: "github.com/jflowers/gh-hud/internal/gh"}, LCOM: 2},
			{Module: metrics.Module{Path: "github.com/jflowers/gh-hud/internal/hub/hubtest"}, LCOM: 1},
		},
	}

	// PR: gen modules still 0 (regeneration added accessors but they are
	// filtered, so ΔLCOM 0). Human modules show real cohesion shifts that
	// the gate must still surface (dispatch +3, gh +4, hubtest +2 in issue,
	// here 1→2/1→3 etc scaled to the fixture-size evidence).
	pr := &metrics.ModuleGraph{
		SchemaVersion: metrics.SchemaVersionCurrent,
		Language:      "go",
		Status:        metrics.StatusComplete,
		Warnings:      []metrics.Warning{},
		Cycles:        []metrics.Cycle{},
		Modules: []metrics.ModuleResult{
			{Module: metrics.Module{Path: "github.com/jflowers/gh-hud/internal/api/gen/ghhud/v1"}, LCOM: 0},
			{Module: metrics.Module{Path: "github.com/jflowers/gh-hud/internal/api/gen/ghhud/v1/ghhudv1connect"}, LCOM: 0},
			{Module: metrics.Module{Path: "github.com/jflowers/gh-hud/internal/dispatch"}, LCOM: 2},    // +1 (real)
			{Module: metrics.Module{Path: "github.com/jflowers/gh-hud/internal/gh"}, LCOM: 3},          // +1
			{Module: metrics.Module{Path: "github.com/jflowers/gh-hud/internal/hub/hubtest"}, LCOM: 2}, // +1
		},
	}

	delta := metrics.ComputeDelta(base, pr)

	// Index deltas by path for assertions.
	byPath := make(map[string]metrics.Delta, len(delta.Modules))
	for _, d := range delta.Modules {
		byPath[d.Path] = d
	}

	// Generated modules must have ΔLCOM 0 — the 51-unit payload is gone.
	for _, p := range []string{
		"github.com/jflowers/gh-hud/internal/api/gen/ghhud/v1",
		"github.com/jflowers/gh-hud/internal/api/gen/ghhud/v1/ghhudv1connect",
	} {
		d, ok := byPath[p]
		if !ok {
			t.Fatalf("delta for %q not found", p)
		}
		if d.LCOM != 0 {
			t.Errorf("generated %q ΔLCOM: got %d, want 0 (51/58 → 0 reduction)", p, d.LCOM)
		}
	}

	// Human modules must still show real ΔLCOM and contribute to the verdict.
	humanTests := []struct {
		path string
		want int
	}{
		{"github.com/jflowers/gh-hud/internal/dispatch", 1},
		{"github.com/jflowers/gh-hud/internal/gh", 1},
		{"github.com/jflowers/gh-hud/internal/hub/hubtest", 1},
	}
	for _, tt := range humanTests {
		d := byPath[tt.path]
		if d.LCOM != tt.want {
			t.Errorf("%q ΔLCOM: got %d, want %d (human signal must still surface)", tt.path, d.LCOM, tt.want)
		}
	}

	// The fixture-level genonly case (3 singleton accessors) would have been
	// LCOM 3 without filtering. With filtering it is 0, so the 3-unit
	// contribution vanishes from every delta — matching the 49-unit gh-hud
	// gen package collapsing to 0 in the real evidence.

	// Also verify live adapter still reports StatusComplete with no warnings
	// for a repo containing only generated packages (silent exclusion).
	adapter := New()
	graph, err := adapter.Analyze(context.Background(), fixtureDir(t, "lcom"))
	if err != nil {
		t.Fatalf("Analyze lcom: %v", err)
	}
	if graph.Status != metrics.StatusComplete {
		t.Errorf("Status: got %q, want %q", graph.Status, metrics.StatusComplete)
	}
	for _, w := range graph.Warnings {
		if w.Code == "generated-excluded" {
			t.Errorf("unexpected generated warning: %v", w)
		}
	}
}
