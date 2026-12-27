package main

// CI OK aggregate tests (#238).
//
// CI OK is the one required check in this repository, so the structural
// gate blocks a merge only if CI OK needs it and rejects every result but
// the one the run calls for: success on a code PR, skipped on a push or a
// chore PR. A skipped job counts as passing for a required check, so a
// skipped or cancelled gate on a code PR must turn CI OK red.
//
// These tests read ci.yml itself: they assert the job graph (CI OK needs
// the gate, which builds vibe-check from the PR's own source and runs
// `diff --gate`) and execute CI OK's "Check needed jobs" script with bash
// over every result combination that matters, the way GitHub's runner does.

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// ciWorkflowPath is the CI workflow, relative to this package's test
// working directory.
const ciWorkflowPath = "../../.github/workflows/ci.yml"

// ciStep is the subset of a workflow step these tests read.
type ciStep struct {
	Name string            `yaml:"name"`
	Uses string            `yaml:"uses"`
	Run  string            `yaml:"run"`
	Env  map[string]string `yaml:"env"`
	With map[string]string `yaml:"with"`
}

// needsList is a job's `needs:`, which GitHub accepts as one job name or a
// list of them.
type needsList []string

// UnmarshalYAML accepts both forms of `needs:`.
func (n *needsList) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		*n = []string{node.Value}
		return nil
	}
	var list []string
	if err := node.Decode(&list); err != nil {
		return err
	}
	*n = list
	return nil
}

// ciJob is the subset of a workflow job these tests read.
type ciJob struct {
	Name  string    `yaml:"name"`
	Needs needsList `yaml:"needs"`
	If    string    `yaml:"if"`
	Uses  string    `yaml:"uses"`
	Steps []ciStep  `yaml:"steps"`
}

// loadCIJobs parses ci.yml's jobs map.
func loadCIJobs(t *testing.T) map[string]ciJob {
	t.Helper()
	data, err := os.ReadFile(ciWorkflowPath)
	if err != nil {
		t.Fatalf("read ci.yml: %v", err)
	}
	var wf struct {
		Jobs map[string]ciJob `yaml:"jobs"`
	}
	if err := yaml.Unmarshal(data, &wf); err != nil {
		t.Fatalf("parse ci.yml: %v", err)
	}
	return wf.Jobs
}

// ciOKCheckStep returns CI OK's "Check needed jobs" step.
func ciOKCheckStep(t *testing.T, jobs map[string]ciJob) ciStep {
	t.Helper()
	job, ok := jobs["ci-ok"]
	if !ok {
		t.Fatal("ci.yml has no ci-ok job")
	}
	for _, s := range job.Steps {
		if s.Name == "Check needed jobs" {
			return s
		}
	}
	t.Fatal("ci-ok has no 'Check needed jobs' step")
	return ciStep{}
}

func TestCIWorkflow_CIOKNeedsStructuralGate(t *testing.T) {
	t.Parallel()
	jobs := loadCIJobs(t)
	ok := jobs["ci-ok"]
	if ok.Name != "CI OK" {
		t.Errorf("ci-ok name: got %q, want %q (the required check's name)", ok.Name, "CI OK")
	}
	if ok.If != "always()" {
		t.Errorf("ci-ok if: got %q, want %q", ok.If, "always()")
	}
	for _, need := range []string{"scope", "test", "lint", "structural-gate"} {
		if !slices.Contains(ok.Needs, need) {
			t.Errorf("ci-ok needs %v, want it to include %q", ok.Needs, need)
		}
	}

	// The script must read the gate's result, not some other job's.
	step := ciOKCheckStep(t, jobs)
	wantEnv := map[string]string{
		"EVENT": "${{ github.event_name }}",
		"SCOPE": "${{ needs.scope.result }}",
		"CODE":  "${{ needs.scope.outputs.code }}",
		"TEST":  "${{ needs.test.result }}",
		"LINT":  "${{ needs.lint.result }}",
		"GATE":  "${{ needs.structural-gate.result }}",
	}
	for k, want := range wantEnv {
		if got := step.Env[k]; got != want {
			t.Errorf("ci-ok env %s: got %q, want %q", k, got, want)
		}
	}
}

func TestCIWorkflow_StructuralGateBuildsFromSource(t *testing.T) {
	t.Parallel()
	gate, ok := loadCIJobs(t)["structural-gate"]
	if !ok {
		t.Fatal("ci.yml has no structural-gate job")
	}
	if gate.Uses != "" {
		t.Errorf("structural-gate uses %q; it must build vibe-check from the PR's own source, not call a released workflow", gate.Uses)
	}
	if !slices.Contains(gate.Needs, "scope") {
		t.Errorf("structural-gate needs %v, want it to include scope", gate.Needs)
	}
	wantIf := "github.event_name == 'pull_request' && needs.scope.outputs.code == 'true'"
	if gate.If != wantIf {
		t.Errorf("structural-gate if: got %q, want %q", gate.If, wantIf)
	}

	runs := map[string]string{}
	for _, s := range gate.Steps {
		runs[s.Name] = s.Run
		if strings.HasPrefix(s.Uses, "actions/checkout@") && s.With["persist-credentials"] != "false" {
			t.Errorf("checkout step %q must set persist-credentials: false", s.Name)
		}
	}
	wantRuns := map[string]string{
		"Build":        "go build -o bin/vibe-check ./cmd/vibe-check",
		"Analyze head": "bin/vibe-check analyze --timeout 5m --output head.json .",
		"Analyze base": "bin/vibe-check analyze --timeout 5m --output base.json ./base",
		"Gate":         "bin/vibe-check diff --gate base.json head.json",
	}
	for name, want := range wantRuns {
		if got := strings.TrimSpace(runs[name]); got != want {
			t.Errorf("structural-gate step %q run: got %q, want %q", name, got, want)
		}
	}
}

func TestCIWorkflow_CIOKCheckScript(t *testing.T) {
	t.Parallel()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skipf("bash unavailable: %v", err)
	}
	script := ciOKCheckStep(t, loadCIJobs(t)).Run
	scriptPath := filepath.Join(t.TempDir(), "ci-ok.sh")
	if err := os.WriteFile(scriptPath, []byte(script), 0o755); err != nil {
		t.Fatalf("write script: %v", err)
	}

	tests := []struct {
		name                                 string
		event, scope, code, test, lint, gate string
		wantPass                             bool
	}{
		{"code PR, all passed", "pull_request", "success", "true", "success", "success", "success", true},
		{"code PR, gate failed (regression)", "pull_request", "success", "true", "success", "success", "failure", false},
		{"code PR, gate skipped", "pull_request", "success", "true", "success", "success", "skipped", false},
		{"code PR, gate cancelled", "pull_request", "success", "true", "success", "success", "cancelled", false},
		{"code PR, gate result empty", "pull_request", "success", "true", "success", "success", "", false},
		{"code PR, test failed", "pull_request", "success", "true", "failure", "success", "success", false},
		{"chore PR, all skipped", "pull_request", "success", "false", "skipped", "skipped", "skipped", true},
		{"chore PR, gate ran", "pull_request", "success", "false", "skipped", "skipped", "success", false},
		{"push, gate skipped", "push", "success", "true", "success", "success", "skipped", true},
		{"push, gate ran", "push", "success", "true", "success", "success", "success", false},
		{"push, lint failed", "push", "success", "true", "success", "failure", "skipped", false},
		{"scope failed", "pull_request", "failure", "", "skipped", "skipped", "skipped", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var out bytes.Buffer
			cmd := exec.Command(bash, "-e", scriptPath)
			cmd.Env = append(os.Environ(),
				"EVENT="+tc.event,
				"SCOPE="+tc.scope,
				"CODE="+tc.code,
				"TEST="+tc.test,
				"LINT="+tc.lint,
				"GATE="+tc.gate,
			)
			cmd.Stdout = &out
			cmd.Stderr = &out
			runErr := cmd.Run()
			if passed := runErr == nil; passed != tc.wantPass {
				t.Errorf("CI OK passed: got %v, want %v (err %v); output:\n%s", passed, tc.wantPass, runErr, out.String())
			}
		})
	}
}
