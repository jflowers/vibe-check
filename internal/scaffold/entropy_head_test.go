package scaffold

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

// fencedBlock is one fenced code block of a markdown document: its info
// string (the text after the opening fence) and its body.
type fencedBlock struct {
	info string
	body string
}

// fencedBlocks returns the fenced code blocks of a markdown body in document
// order. Fences may be indented (blocks nested in list items are); the body
// lines are returned with the opening fence's indentation removed. Stdlib
// scanning only; no markdown dependency.
func fencedBlocks(body string) []fencedBlock {
	var blocks []fencedBlock
	var cur *fencedBlock
	indent := ""
	for _, ln := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(ln)
		if cur == nil {
			if strings.HasPrefix(trimmed, "```") {
				indent = ln[:len(ln)-len(strings.TrimLeft(ln, " "))]
				cur = &fencedBlock{info: strings.TrimSpace(strings.TrimPrefix(trimmed, "```"))}
			}
			continue
		}
		if trimmed == "```" {
			blocks = append(blocks, *cur)
			cur = nil
			continue
		}
		cur.body += strings.TrimPrefix(ln, indent) + "\n"
	}
	return blocks
}

// entropyAgentBody returns the embedded divisor-entropy.md body (after the
// frontmatter), failing the test when it cannot be read.
func entropyAgentBody(t *testing.T) (content, body string) {
	t.Helper()
	data, err := fs.ReadFile(agentAssetsFS, embeddedAgentAssetPath)
	if err != nil {
		t.Fatalf("read embedded asset: %v", err)
	}
	content = string(data)
	body, ok := frontmatterBody(content)
	if !ok {
		t.Fatal("asset has no frontmatter closing --- delimiter")
	}
	return content, body
}

// TestEmbeddedAsset_DivisorEntropyMeasuresPRHead pins the PR-review path of
// the divisor-entropy delta workflow to the review context's head_sha: the
// plain `bash` blocks are the steps the agent follows when a head_sha is
// given, so none of them may resolve the PR side from HEAD or analyze the
// checkout, and together they must measure head_sha from its own worktree
// and pass it to --expect-pr-sha. The checkout-based path survives only in
// the blocks marked `bash local-review`.
func TestEmbeddedAsset_DivisorEntropyMeasuresPRHead(t *testing.T) {
	t.Parallel()
	_, body := entropyAgentBody(t)

	var pr, local strings.Builder
	for _, b := range fencedBlocks(body) {
		switch b.info {
		case "bash":
			pr.WriteString(b.body)
		case "bash local-review":
			local.WriteString(b.body)
		}
	}
	prScript, localScript := pr.String(), local.String()
	if prScript == "" {
		t.Fatal("asset has no plain bash blocks; the PR-review path is missing")
	}

	headRef := regexp.MustCompile(`\bHEAD\b`)
	for _, ln := range strings.Split(prScript, "\n") {
		if headRef.MatchString(ln) {
			t.Errorf("PR-review block resolves the PR side from HEAD: %q", ln)
		}
		if strings.HasPrefix(ln, "vibe-check analyze") && strings.HasSuffix(strings.TrimSpace(ln), " .") {
			t.Errorf("PR-review block analyzes the checkout instead of the PR worktree: %q", ln)
		}
		if strings.Contains(ln, "PR_SHA") {
			t.Errorf("PR-review block uses a checkout-derived PR_SHA instead of <head_sha>: %q", ln)
		}
	}
	for _, needle := range []string{
		`git rev-parse --verify --end-of-options "<head_sha>^{commit}"`,
		`git worktree add "$WORKSPACE/pr-worktree" "<head_sha>"`,
		`vibe-check analyze --output "$WORKSPACE/pr.json" --timeout 5m "$WORKSPACE/pr-worktree"`,
		`--expect-pr-sha "<head_sha>"`,
		`git worktree remove --force "$WORKSPACE/pr-worktree"`,
	} {
		if !strings.Contains(prScript, needle) {
			t.Errorf("PR-review blocks missing %q", needle)
		}
	}

	// The local review keeps HEAD and `.` so uncommitted changes count.
	for _, needle := range []string{
		`PR_SHA="$(git rev-parse --verify --end-of-options "HEAD^{commit}")"`,
		`vibe-check analyze --output "$WORKSPACE/pr.json" --timeout 5m .`,
		`--expect-pr-sha "$PR_SHA"`,
	} {
		if !strings.Contains(localScript, needle) {
			t.Errorf("local-review blocks missing %q", needle)
		}
	}

	// The prose must forbid the fallback and the false APPROVE.
	flat := strings.Join(strings.Fields(body), " ")
	for _, needle := range []string{
		"MUST NOT resolve the PR side from `HEAD`",
		"MUST NOT fall back to either",
		"the PR was **not measured**",
		"never APPROVE",
	} {
		if !strings.Contains(flat, needle) {
			t.Errorf("asset body missing %q", needle)
		}
	}
}

// allowPatternRegexp compiles an OpenCode bash permission pattern, which
// matches the whole command: `*` matches any run of characters and `?`
// exactly one.
func allowPatternRegexp(pattern string) *regexp.Regexp {
	var b strings.Builder
	b.WriteString("^")
	for _, r := range pattern {
		switch r {
		case '*':
			b.WriteString(".*")
		case '?':
			b.WriteString(".")
		default:
			b.WriteString(regexp.QuoteMeta(string(r)))
		}
	}
	b.WriteString("$")
	return regexp.MustCompile(b.String())
}

// TestEmbeddedAsset_DivisorEntropyAllowlistCoversCommands checks that every
// command a bash block of divisor-entropy.md tells the agent to run — on the
// PR-review and the local-review path, plus the documented fetch — matches an
// entry of the frontmatter allowlist. TestEmbeddedAsset_DivisorEntropyContract
// pins the allowlist itself, so together they hold it to exactly what the
// file needs.
func TestEmbeddedAsset_DivisorEntropyAllowlistCoversCommands(t *testing.T) {
	t.Parallel()
	content, body := entropyAgentBody(t)

	allow, _ := bashPermissions(content)
	var patterns []*regexp.Regexp
	for k := range allow {
		patterns = append(patterns, allowPatternRegexp(k))
	}

	const sampleWorkspace = "/tmp/vibe-entropy.AbCdEf1234"
	exitCapture := regexp.MustCompile(`^[A-Z_]+=\$\?$`)
	substitution := regexp.MustCompile(`^[A-Z_]+="\$\((.+)\)"$`)
	commands := []string{"git fetch origin <sha>"}
	for _, b := range fencedBlocks(body) {
		if !strings.HasPrefix(b.info, "bash") {
			continue
		}
		for _, ln := range strings.Split(b.body, "\n") {
			ln = strings.TrimSpace(ln)
			switch {
			case ln == "", exitCapture.MatchString(ln):
				continue
			case substitution.MatchString(ln):
				ln = substitution.FindStringSubmatch(ln)[1]
			}
			// The agent runs the command with its validated workspace
			// path in place of the variable; the rm entry matches only
			// that expanded form.
			ln = strings.ReplaceAll(ln, `"$WORKSPACE"`, sampleWorkspace)
			ln = strings.ReplaceAll(ln, `$WORKSPACE`, sampleWorkspace)
			commands = append(commands, ln)
		}
	}
	if len(commands) < 10 {
		t.Fatalf("extracted only %d commands; the bash blocks were not found: %v", len(commands), commands)
	}

	for _, c := range commands {
		matched := false
		for _, p := range patterns {
			if p.MatchString(c) {
				matched = true
				break
			}
		}
		if !matched {
			t.Errorf("command %q is not covered by the bash allowlist", c)
		}
	}
}
