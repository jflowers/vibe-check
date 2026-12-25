package main

// Language step parity tests — review feedback on PR #211 (item 3, HIGH).
//
// The reusable structural gate must provision a toolchain before analyze
// runs, so its Language step re-implements detectLanguage's decision order
// in bash. Nothing else pinned the two implementations together: the Go
// half is table-tested in detect_test.go, while the bash copy was verified
// only by the dogfood jobs (two branches) and the manual runs recorded in
// openspec task 1.1.
//
// These tests close that seam hermetically. languageStepScript extracts
// the shipped step's run: block straight out of the workflow file — by
// step name, so a renamed or removed step fails loudly instead of passing
// vacuously — and runLanguageStep executes it with bash exactly the way
// GitHub's `shell: bash` does (the script sets its own -euo pipefail),
// against t.TempDir() fixture trees, asserting the step's GITHUB_OUTPUT
// file. The marker, census, tie, and recursion cases mirror
// detect_test.go, and every auto case also runs detectLanguage over the
// same fixture, so the bash and Go implementations cannot drift silently.

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// gateWorkflowPath is the reusable structural gate's workflow file,
// resolved relative to this package's test working directory.
const gateWorkflowPath = "../../.github/workflows/reusable_structural_gate.yml"

// languageStepScript extracts the `- name: Language` step's run: block from
// the reusable gate workflow. The block-scalar subset used here (a step-name
// anchor, a `run: |` key, and a uniformly indented body) is scanned
// line-by-line on purpose: a YAML dependency for one test would widen the
// supply chain for nothing. Any structural change to the step — a rename, a
// removal, or a lost run: block — fails the test loudly rather than
// extracting the wrong script.
func languageStepScript(t *testing.T) string {
	t.Helper()

	data, err := os.ReadFile(gateWorkflowPath)
	if err != nil {
		t.Fatalf("read reusable gate workflow: %v", err)
	}
	lines := strings.Split(string(data), "\n")

	stepIdx := -1
	for i, ln := range lines {
		if strings.TrimSpace(ln) == "- name: Language" {
			stepIdx = i
			break
		}
	}
	if stepIdx < 0 {
		t.Fatal("reusable gate workflow has no '- name: Language' step — update this test when the step moves")
	}

	runIdx := -1
	for i := stepIdx + 1; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if trimmed == "run: |" {
			runIdx = i
			break
		}
		if strings.HasPrefix(trimmed, "- name:") {
			t.Fatalf("Language step has no run: block before next step %q", trimmed)
		}
	}
	if runIdx < 0 {
		t.Fatal("Language step has no run: block")
	}

	// The block scalar's body is indented deeper than the run: key; empty
	// lines belong to the script (trailing ones are trimmed below).
	bodyIndent := -1
	var body []string
	for i := runIdx + 1; i < len(lines); i++ {
		ln := lines[i]
		if ln == "" {
			body = append(body, "")
			continue
		}
		indent := len(ln) - len(strings.TrimLeft(ln, " "))
		if bodyIndent < 0 {
			bodyIndent = indent
		}
		if indent < bodyIndent {
			break
		}
		body = append(body, ln[bodyIndent:])
	}
	for len(body) > 0 && body[len(body)-1] == "" {
		body = body[:len(body)-1]
	}
	script := strings.Join(body, "\n") + "\n"

	// Guard against silently extracting the wrong block: the Language
	// step's script must reference its inputs and its output.
	for _, marker := range []string{"GITHUB_OUTPUT", "go.mod", "pyproject.toml", "tsconfig.json", "iname"} {
		if !strings.Contains(script, marker) {
			t.Fatalf("extracted Language step script lacks %q — wrong block extracted:\n%s", marker, script)
		}
	}
	return script
}

// runLanguageStep executes the extracted Language step script the way
// GitHub's `shell: bash` does: with bash (not /bin/sh — the script's
// `set -euo pipefail` uses non-POSIX pipefail), the step's env inputs
// (LANGUAGE, MODULE_PATH) bound to the case under test, and GITHUB_OUTPUT
// pointed at a temp file, which the script appends to under `set -u` and
// which is also the assertion point. It returns the combined output, the
// GITHUB_OUTPUT path, and the exit code.
func runLanguageStep(t *testing.T, script, modulePath, language string) (string, string, int) {
	t.Helper()

	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skipf("bash unavailable: %v", err)
	}

	work := t.TempDir()
	scriptPath := filepath.Join(work, "language-step.sh")
	if err := os.WriteFile(scriptPath, []byte(script), 0o755); err != nil {
		t.Fatalf("write script: %v", err)
	}
	outputPath := filepath.Join(work, "github-output")

	var out bytes.Buffer
	cmd := exec.Command(bash, scriptPath)
	cmd.Dir = work
	cmd.Env = append(os.Environ(),
		"LANGUAGE="+language,
		"MODULE_PATH="+modulePath,
		"GITHUB_OUTPUT="+outputPath,
	)
	cmd.Stdout = &out
	cmd.Stderr = &out
	runErr := cmd.Run()

	exitCode := 0
	if runErr != nil {
		ee, ok := runErr.(*exec.ExitError)
		if !ok {
			t.Fatalf("run Language step: %v", runErr)
		}
		exitCode = ee.ExitCode()
	}
	return out.String(), outputPath, exitCode
}

// githubOutputValue reads a GITHUB_OUTPUT file and returns the value of the
// last language= line the script appended, or "" when the script wrote
// nothing.
func githubOutputValue(t *testing.T, path string) string {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			// The script appends only when it reaches its final echo; a
			// rejected input leaves GITHUB_OUTPUT unwritten.
			return ""
		}
		t.Fatalf("read GITHUB_OUTPUT: %v", err)
	}
	value := ""
	for _, ln := range strings.Split(string(data), "\n") {
		if v, ok := strings.CutPrefix(ln, "language="); ok {
			value = v
		}
	}
	return value
}

// TestLanguageStep_MirrorsDetectLanguage runs the shipped Language step
// script and detectLanguage over the same fixture trees. The cases mirror
// detect_test.go (markers, marker priority, census majority, ties, empty
// trees), and both implementations must agree with the expected language,
// so drift on either side fails here.
func TestLanguageStep_MirrorsDetectLanguage(t *testing.T) {
	t.Parallel()

	script := languageStepScript(t)

	cases := []struct {
		name  string
		files []string
		want  string
	}{
		{"go.mod marker", []string{"go.mod"}, "go"},
		{"pyproject.toml marker", []string{"pyproject.toml"}, "python"},
		{"setup.py marker", []string{"setup.py"}, "python"},
		{"setup.cfg marker", []string{"setup.cfg"}, "python"},
		{"tsconfig.json marker", []string{"tsconfig.json"}, "typescript"},
		{"go.mod wins over tsconfig.json", []string{"go.mod", "tsconfig.json"}, "go"},
		{"python majority", []string{"a.py", "b.py", "c.py", "x.ts"}, "python"},
		{"typescript majority", []string{"a.ts", "b.tsx", "c.py"}, "typescript"},
		{"tie defaults to go", []string{"a.py", "b.ts"}, "go"},
		{"empty tree defaults to go", nil, "go"},
		{"unrelated files default to go", []string{"README.md", "Makefile"}, "go"},
		{"uppercase extensions count", []string{"A.PY", "B.PY", "x.ts"}, "python"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			for _, f := range tc.files {
				writeMarker(t, dir, f, "x\n")
			}

			out, outputPath, code := runLanguageStep(t, script, dir, "auto")
			if code != 0 {
				t.Fatalf("Language step exited %d, want 0; output:\n%s", code, out)
			}
			if got := githubOutputValue(t, outputPath); got != tc.want {
				t.Errorf("Language step detected %q, want %q (output:\n%s)", got, tc.want, out)
			}

			// Parity: the Go implementation must agree on the same fixture.
			goLang, err := detectLanguage(dir)
			if err != nil {
				t.Fatalf("detectLanguage: %v", err)
			}
			if goLang != tc.want {
				t.Errorf("detectLanguage detected %q, want %q — the bash and Go implementations drift", goLang, tc.want)
			}
		})
	}
}

// TestLanguageStep_CensusIsRecursive mirrors TestDetectLanguage_CensusIsRecursive:
// the workflow's find must recurse like censusExtensions.
func TestLanguageStep_CensusIsRecursive(t *testing.T) {
	t.Parallel()

	script := languageStepScript(t)

	dir := t.TempDir()
	nested := filepath.Join(dir, "src", "deep")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	writeMarker(t, nested, "mod.py", "x\n")
	writeMarker(t, nested, "other.py", "x\n")
	writeMarker(t, dir, "only.ts", "x\n")

	out, outputPath, code := runLanguageStep(t, script, dir, "auto")
	if code != 0 {
		t.Fatalf("Language step exited %d, want 0; output:\n%s", code, out)
	}
	if got := githubOutputValue(t, outputPath); got != "python" {
		t.Errorf("Language step detected %q, want python (nested .py beats root .ts)", got)
	}

	goLang, err := detectLanguage(dir)
	if err != nil {
		t.Fatalf("detectLanguage: %v", err)
	}
	if goLang != "python" {
		t.Errorf("detectLanguage detected %q, want python — the bash and Go implementations drift", goLang)
	}
}

// TestLanguageStep_ExplicitLanguageInput covers the language input's
// allowlist: a recognized value skips detection entirely, so an empty tree
// still resolves to the named language.
func TestLanguageStep_ExplicitLanguageInput(t *testing.T) {
	t.Parallel()

	script := languageStepScript(t)

	for _, lang := range []string{"go", "python", "typescript"} {
		t.Run(lang, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir() // empty tree: auto detection would say go
			out, outputPath, code := runLanguageStep(t, script, dir, lang)
			if code != 0 {
				t.Fatalf("Language step exited %d, want 0; output:\n%s", code, out)
			}
			if got := githubOutputValue(t, outputPath); got != lang {
				t.Errorf("Language step detected %q, want the explicit input %q", got, lang)
			}
		})
	}
}

// TestLanguageStep_UnknownLanguageFails is the step's failure path: any
// other language value fails the job before analysis runs, with the
// actionable ::error naming the offending value, and nothing is written to
// GITHUB_OUTPUT.
func TestLanguageStep_UnknownLanguageFails(t *testing.T) {
	t.Parallel()

	script := languageStepScript(t)

	dir := t.TempDir()
	writeMarker(t, dir, "go.mod", "x\n") // detection would succeed; the input gate must still fail

	out, outputPath, code := runLanguageStep(t, script, dir, "rust")
	if code != 2 {
		t.Fatalf("Language step exited %d, want 2; output:\n%s", code, out)
	}
	if !strings.Contains(out, "::error::language is 'rust', not auto, go, python or typescript") {
		t.Errorf("output lacks the expected ::error line; got:\n%s", out)
	}
	if got := githubOutputValue(t, outputPath); got != "" {
		t.Errorf("GITHUB_OUTPUT carries language=%q after a rejected input; want nothing", got)
	}
}

// TestLanguageStep_UnreadableSubtreeSkipped mirrors censusExtensions's
// unreadable-subtree skip: find's own failure must not end the step or
// count the locked subtree's files. Skipped when running as root, where
// chmod 0000 does not block reads.
func TestLanguageStep_UnreadableSubtreeSkipped(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root: chmod 0000 does not block reads")
	}
	t.Parallel()

	script := languageStepScript(t)

	dir := t.TempDir()
	locked := filepath.Join(dir, "locked")
	if err := os.Mkdir(locked, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) }) // let TempDir cleanup remove it
	writeMarker(t, locked, "a.py", "x\n")
	writeMarker(t, locked, "b.py", "x\n")
	if err := os.Chmod(locked, 0o000); err != nil {
		t.Fatal(err)
	}

	out, outputPath, code := runLanguageStep(t, script, dir, "auto")
	if code != 0 {
		t.Fatalf("Language step exited %d, want 0 (unreadable subtree must not fail the step); output:\n%s", code, out)
	}
	if got := githubOutputValue(t, outputPath); got != "go" {
		t.Errorf("Language step detected %q, want go (locked subtree's .py files must not be counted)", got)
	}

	goLang, err := detectLanguage(dir)
	if err != nil {
		t.Fatalf("detectLanguage: %v", err)
	}
	if goLang != "go" {
		t.Errorf("detectLanguage detected %q, want go — the bash and Go implementations drift", goLang)
	}
}
