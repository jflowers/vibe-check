package main

// Divisor-entropy PR-review walkthrough (issue #236).
//
// The scaffolded divisor-entropy agent once resolved the PR side from HEAD
// and analyzed `.`, so a review run from a checkout on main compared main
// with itself and approved a PR that regressed. This test follows the
// agent's PR-review steps as written: it extracts the plain `bash` blocks of
// the delta workflow straight out of the shipped agent file, substitutes the
// review context's <head_sha> and <base_sha>, and runs them with bash
// against a throwaway repository whose checkout is on main while the PR head
// raises a package's LCOM4 by 2. The steps must end in REQUEST_CHANGES and
// leave the checkout and worktree list as they found them.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// entropyAgentPath is the embedded source of the divisor-entropy agent,
// resolved relative to this package's test working directory.
const entropyAgentPath = "../../internal/scaffold/assets/agents/divisor-entropy.md"

// asCLIEnv, when set to "1", makes the test binary run as the vibe-check
// CLI instead of running tests, so a script under test can call
// `vibe-check` through a symlink to the test binary.
const asCLIEnv = "VIBE_CHECK_TEST_AS_CLI"

// TestMain runs the vibe-check CLI instead of the tests when asCLIEnv is
// set, which the PR-review walkthrough does for the scripts it runs;
// otherwise it runs the tests.
func TestMain(m *testing.M) {
	if os.Getenv(asCLIEnv) == "1" {
		os.Exit(run())
	}
	os.Exit(m.Run())
}

// entropyAgentPRScript returns the plain `bash` fenced blocks of the agent's
// "### Delta workflow" section, concatenated in document order. Those blocks
// are the PR-review path; blocks marked `bash local-review` are skipped.
func entropyAgentPRScript(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(entropyAgentPath)
	if err != nil {
		t.Fatalf("read agent file: %v", err)
	}
	content := string(data)
	start := strings.Index(content, "\n### Delta workflow\n")
	if start < 0 {
		t.Fatal("agent file has no '### Delta workflow' section — update this test when it moves")
	}
	section := content[start+1:]
	if end := strings.Index(section, "\n### The verdict is computed"); end >= 0 {
		section = section[:end]
	}

	var script strings.Builder
	inBlock, keep := false, false
	indent := ""
	for _, ln := range strings.Split(section, "\n") {
		trimmed := strings.TrimSpace(ln)
		if !inBlock {
			if strings.HasPrefix(trimmed, "```") {
				inBlock = true
				keep = trimmed == "```bash"
				indent = ln[:len(ln)-len(strings.TrimLeft(ln, " "))]
			}
			continue
		}
		if trimmed == "```" {
			inBlock = false
			continue
		}
		if keep {
			script.WriteString(strings.TrimPrefix(ln, indent) + "\n")
		}
	}
	if !strings.Contains(script.String(), "vibe-check diff") {
		t.Fatalf("extracted PR-review script has no vibe-check diff step — wrong blocks extracted:\n%s", script.String())
	}
	return script.String()
}

// cohesiveStore and splitStore are one package before and after a PR: the
// base struct's three methods share one field (LCOM4 = 1), the PR's each
// touch their own (LCOM4 = 3), a ΔLCOM of 2 that the gate rejects.
const (
	cohesiveStore = `// Package store holds a counter.
package store

// S is a counter.
type S struct{ x int }

// Get returns the counter.
func (s *S) Get() int { return s.x }

// Set sets the counter.
func (s *S) Set(v int) { s.x = v }

// Inc increments the counter.
func (s *S) Inc() { s.x++ }
`
	splitStore = `// Package store holds three unrelated values.
package store

// S holds three unrelated values.
type S struct {
	x int
	y int
	z int
}

// Get returns x.
func (s *S) Get() int { return s.x }

// Set sets y.
func (s *S) Set(v int) { s.y = v }

// Inc increments z.
func (s *S) Inc() { s.z++ }
`
	otherPkg = `// Package other is an unrelated package added on main after the PR branched.
package other

// Name returns the package name.
func Name() string { return "other" }
`
)

func TestDivisorEntropyAgent_PRReviewFromMainCheckoutRequestsChanges(t *testing.T) {
	// Not parallel: runs git and the CLI as subprocesses in its own repo.
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skipf("bash unavailable: %v", err)
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skipf("git unavailable: %v", err)
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatalf("locate test binary: %v", err)
	}
	script := entropyAgentPRScript(t)

	repo := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Dir = repo
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	write := func(rel, body string) {
		t.Helper()
		p := filepath.Join(repo, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	git("init", "-q", "-b", "main")
	write("go.mod", "module example.com/entropy\n\ngo 1.25\n")
	write("store/store.go", cohesiveStore)
	git("add", ".")
	git("commit", "-q", "-m", "base")

	git("checkout", "-q", "-b", "pr")
	write("store/store.go", splitStore)
	git("commit", "-q", "-am", "pr: split the store")
	headSHA := git("rev-parse", "HEAD")

	// main moves on after the PR branched, and the review runs from it.
	git("checkout", "-q", "main")
	write("other/other.go", otherPkg)
	git("add", ".")
	git("commit", "-q", "-m", "main: add other")
	baseSHA := git("rev-parse", "HEAD")

	bin := t.TempDir()
	if err := os.Symlink(self, filepath.Join(bin, "vibe-check")); err != nil {
		t.Fatalf("link vibe-check: %v", err)
	}

	script = strings.ReplaceAll(script, "<head_sha>", headSHA)
	script = strings.ReplaceAll(script, "<base_sha>", baseSHA)
	scriptPath := filepath.Join(t.TempDir(), "pr-review.sh")
	if err := os.WriteFile(scriptPath, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command(bash, scriptPath)
	cmd.Dir = repo
	cmd.Env = append(os.Environ(),
		asCLIEnv+"=1",
		"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("run PR-review steps: %v\n%s", err, out)
	}
	got := string(out)

	if !strings.Contains(got, "Verdict: REQUEST_CHANGES") {
		t.Errorf("verdict: got output\n%s\nwant it to contain %q", got, "Verdict: REQUEST_CHANGES")
	}
	if !strings.Contains(got, `lcom: module "example.com/entropy/store"`) {
		t.Errorf("reasons: got output\n%s\nwant an lcom reason for example.com/entropy/store", got)
	}

	// The review must not move the checkout or leave worktrees behind.
	if b := git("rev-parse", "--abbrev-ref", "HEAD"); b != "main" {
		t.Errorf("checkout branch after review: got %q, want %q", b, "main")
	}
	if st := git("status", "--porcelain"); st != "" {
		t.Errorf("checkout status after review: got %q, want clean", st)
	}
	if wt := git("worktree", "list", "--porcelain"); strings.Count(wt, "worktree ") != 1 {
		t.Errorf("worktrees after review: got\n%s\nwant only the main checkout", wt)
	}
}
