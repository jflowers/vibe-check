package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zero-dot-force/vibe-check/metrics"
)

// newPackageModulePath is the module path of the generated end-to-end modules.
const newPackageModulePath = "example.com/np"

// writeModule writes a Go module rooted at a fresh temp dir: go.mod plus every
// file in files (keyed by slash-separated relative path). It returns the root.
func writeModule(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	all := map[string]string{"go.mod": "module " + newPackageModulePath + "\n\ngo 1.21\n"}
	for k, v := range files {
		all[k] = v
	}
	for rel, content := range all {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", rel, err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}
	return root
}

// sprawlSource returns the source of package pkg: one exported struct with n
// fields and n exported methods that each touch exactly one field (LCOM4 = n),
// importing net/http, os, os/exec, and strings — the package the issue
// describes.
func sprawlSource(pkg string, n int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "package %s\n\nimport (\n\t\"net/http\"\n\t\"os\"\n\t\"os/exec\"\n\t\"strings\"\n)\n\n", pkg)
	b.WriteString("// Sprawl holds unrelated state.\ntype Sprawl struct {\n")
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "\tf%d string\n", i)
	}
	b.WriteString("}\n\n")
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "// M%d touches one field.\nfunc (s *Sprawl) M%d() string { return s.f%d }\n\n", i, i, i)
	}
	b.WriteString("// Use keeps the imports.\nfunc Use() { _ = http.StatusOK; _ = os.Args; _ = exec.Command; _ = strings.TrimSpace }\n")
	return b.String()
}

// coreSource is the base module's one existing package.
const coreSource = `package core

// Counter counts.
type Counter struct{ n int }

// Inc increments.
func (c *Counter) Inc() { c.n++ }

// Value reports the count.
func (c *Counter) Value() int { return c.n }
`

// tidySource is a small cohesive package (LCOM4 = 1).
const tidySource = `package tidy

import "example.com/np/core"

// Box wraps a counter.
type Box struct {
	c    *core.Counter
	name string
}

// Name returns the name.
func (b *Box) Name() string { return b.name + "" }

// Rename sets the name.
func (b *Box) Rename(n string) { b.name = n; _ = b.c }

// Bump increments the counter.
func (b *Box) Bump() { b.c.Inc(); _ = b.name }
`

// mainSource is a new main package (instability 1.0 by design).
const mainSource = `package main

import (
	"fmt"

	"example.com/np/core"
	"example.com/np/tidy"
)

func main() {
	c := &core.Counter{}
	c.Inc()
	fmt.Println(c.Value(), tidy.Box{})
}
`

// analyzeToFile runs RunAnalyze on root and writes the ModuleGraph to a file in
// a fresh temp dir, returning its path.
func analyzeToFile(t *testing.T, root string) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "graph.json")
	var stdout, stderr bytes.Buffer
	result, err := RunAnalyze(context.Background(), AnalyzeOptions{
		Stdout:       &stdout,
		Stderr:       &stderr,
		Path:         root,
		OutputPath:   out,
		NoProvenance: true,
	})
	if err != nil {
		t.Fatalf("RunAnalyze(%s): %v\nstderr: %s", root, err, stderr.String())
	}
	if result.ExitCode != 0 {
		t.Fatalf("RunAnalyze(%s) exit %d\nstderr: %s", root, result.ExitCode, stderr.String())
	}
	return out
}

// TestRunDiff_NewPackageGateEndToEnd analyzes real Go source for a base and a
// PR revision and checks the new-package LCOM gate under --gate: the issue's
// incohesive new package fails with a reason naming it in both the JSON and
// markdown reports, a small cohesive package plus a new main package pass, and
// renaming a high-LCOM package passes.
func TestRunDiff_NewPackageGateEndToEnd(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	base := map[string]string{"core/core.go": coreSource}
	withPkgs := func(extra map[string]string) map[string]string {
		m := map[string]string{"core/core.go": coreSource}
		for k, v := range extra {
			m[k] = v
		}
		return m
	}

	tests := []struct {
		name       string
		base       map[string]string
		pr         map[string]string
		wantExit   int
		wantReason string // substring every reason list must carry; "" = no reasons
	}{
		{
			name:       "incohesive_new_package_fails",
			base:       base,
			pr:         withPkgs(map[string]string{"sprawl/sprawl.go": sprawlSource("sprawl", 30)}),
			wantExit:   1,
			wantReason: `new-package-lcom: new module "example.com/np/sprawl" lcom 30 >= threshold 12`,
		},
		{
			name: "cohesive_new_package_and_main_pass",
			base: base,
			pr: withPkgs(map[string]string{
				"tidy/tidy.go":     tidySource,
				"cmd/tool/main.go": mainSource,
			}),
			wantExit: 0,
		},
		{
			name:     "renamed_high_lcom_package_passes",
			base:     withPkgs(map[string]string{"legacy/legacy.go": sprawlSource("legacy", 20)}),
			pr:       withPkgs(map[string]string{"renamed/renamed.go": sprawlSource("renamed", 20)}),
			wantExit: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			basePath := analyzeToFile(t, writeModule(t, tt.base))
			prPath := analyzeToFile(t, writeModule(t, tt.pr))

			run := func(jsonOut, markdown bool) (*DiffResult, string) {
				var stdout, stderr bytes.Buffer
				result, err := RunDiff(context.Background(), DiffOptions{
					Stdout:       &stdout,
					Stderr:       &stderr,
					BasePath:     basePath,
					PRPath:       prPath,
					Thresholds:   metrics.DefaultVerdictThresholds(),
					JSON:         jsonOut,
					Markdown:     markdown,
					NoProvenance: true,
					Gate:         true,
				})
				if err != nil {
					t.Fatalf("RunDiff: %v", err)
				}
				return result, stdout.String()
			}

			jsonResult, jsonOut := run(true, false)
			if jsonResult.ExitCode != tt.wantExit {
				t.Errorf("exit code: got %d, want %d (reasons %v)", jsonResult.ExitCode, tt.wantExit, jsonResult.Reasons)
			}
			var decoded decodedDiff
			if err := json.Unmarshal([]byte(jsonOut), &decoded); err != nil {
				t.Fatalf("decode json: %v", err)
			}

			_, markdown := run(false, true)

			if tt.wantReason == "" {
				if decoded.Verdict != string(metrics.VerdictApprove) {
					t.Errorf("verdict: got %s, want APPROVE (reasons %v)", decoded.Verdict, decoded.Reasons)
				}
				return
			}
			if decoded.Verdict != string(metrics.VerdictRequestChanges) {
				t.Errorf("verdict: got %s, want REQUEST_CHANGES", decoded.Verdict)
			}
			if len(decoded.Reasons) != 1 || decoded.Reasons[0] != tt.wantReason {
				t.Errorf("json reasons: got %v, want [%s]", decoded.Reasons, tt.wantReason)
			}
			if !strings.Contains(markdown, "- "+tt.wantReason+"\n") {
				t.Errorf("markdown report missing reason %q:\n%s", tt.wantReason, markdown)
			}
		})
	}
}
