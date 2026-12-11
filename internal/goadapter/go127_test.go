package goadapter

import (
	"context"
	"go/version"
	"os/exec"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
)

// minGo127 is the first Go release whose toolchain writes export data
// version 5. golang.org/x/tools before v0.5x read only up to version 4, so
// every package of a Go 1.27 module, the standard library included, failed
// to type-check and Analyze reported a total load failure.
const minGo127 = "go1.27"

// localGoVersion reports the version of the go command go/packages runs,
// with the same GOTOOLCHAIN=local the loader forces.
func localGoVersion(t *testing.T) string {
	t.Helper()
	cmd := exec.Command("go", "env", "GOVERSION")
	cmd.Env = packageEnv()
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go env GOVERSION: %v", err)
	}
	return strings.TrimSpace(string(out))
}

// TestAdapter_Go127Module is the regression test for loading a module whose
// go directive is Go 1.27: it must type-check, not fail with "export data
// version 5 is greater than maximum supported version 4". It needs a Go 1.27
// or newer toolchain (the fixture's go directive refuses older ones under
// GOTOOLCHAIN=local) and skips otherwise; CI runs it under Go 1.27.
func TestAdapter_Go127Module(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("skipping integration test")
	}
	if v := localGoVersion(t); version.Compare(v, minGo127) < 0 {
		t.Skipf("needs a %s or newer toolchain to load a go 1.27 module, have %s", minGo127, v)
	}

	graph, err := New().Analyze(context.Background(), fixtureDir(t, "go127"))
	if err != nil {
		t.Fatalf("Analyze go 1.27 module: %v", err)
	}
	if len(graph.Warnings) != 0 {
		t.Errorf("expected no warnings, got %v", graph.Warnings)
	}
	if len(graph.Modules) != 1 {
		t.Fatalf("expected 1 module, got %d", len(graph.Modules))
	}
	if got := graph.Modules[0].ExportedTypes; got != 1 {
		t.Errorf("ExportedTypes: got %d, want 1 (type-checking did not complete)", got)
	}
}

// TestFirstLoadError covers the clause the total-load-failure error carries:
// the first package's first error, or nothing when no package reported one.
func TestFirstLoadError(t *testing.T) {
	t.Parallel()

	clean := &packages.Package{PkgPath: "example.com/m/ok"}
	broken := &packages.Package{
		PkgPath: "example.com/m/bad",
		Errors:  []packages.Error{{Msg: "could not import fmt"}, {Msg: "second"}},
	}

	if got := firstLoadError([]*packages.Package{clean}, "example.com/m"); got != "" {
		t.Errorf("no errors: got %q, want empty", got)
	}
	want := " (first error: package bad: could not import fmt)"
	if got := firstLoadError([]*packages.Package{clean, broken}, "example.com/m"); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
