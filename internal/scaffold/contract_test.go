package scaffold

import (
	"io/fs"
	"path"
	"slices"
	"strings"
	"testing"
)

// TestEmbeddedAsset_DivisorEntropyContract covers the embedded
// divisor-entropy.md: required frontmatter, provenance marker, sections, and
// the bash allowlist.
func TestEmbeddedAsset_DivisorEntropyContract(t *testing.T) {
	t.Parallel()
	data, err := fs.ReadFile(agentAssetsFS, embeddedAgentAssetPath)
	if err != nil {
		t.Fatalf("read embedded asset: %v", err)
	}
	content := string(data)

	if ok, _ := path.Match("divisor-*.md", deployedAgentAssetName); !ok {
		t.Errorf("asset name %q does not match divisor-*.md glob", deployedAgentAssetName)
	}
	matches, err := fs.Glob(agentAssetsFS, "assets/agents/divisor-*.md")
	if err != nil {
		t.Fatalf("glob embedded assets: %v", err)
	}
	if !slices.Contains(matches, embeddedAgentAssetPath) {
		t.Errorf("embedded assets missing %q; got %v", embeddedAgentAssetPath, matches)
	}

	for _, needle := range []string{
		"mode: subagent",
		"temperature: 0.1",
		"edit: deny",
		"webfetch: deny",
		`"*": "deny"`,
	} {
		if !strings.Contains(content, needle) {
			t.Errorf("frontmatter missing %q", needle)
		}
	}

	if frontmatterDescription(content) == "" {
		t.Errorf("frontmatter description is empty or missing")
	}

	if !strings.Contains(content, "<!-- scaffolded by vibe-check") {
		t.Errorf("missing AP-006 provenance marker prefix")
	}

	for _, section := range []string{
		"## Source Documents",
		"## Code Review Mode",
		"## Output Format",
		"## Decision Criteria",
		"## Security / Operating Constraints",
	} {
		if !strings.Contains(content, "\n"+section) {
			t.Errorf("missing required section heading %q", section)
		}
	}

	allow, denyCatchAll := bashPermissions(content)
	if !denyCatchAll {
		t.Errorf(`bash catch-all "*" must map to "deny"`)
	}
	// Bash allowlist: exactly 11 entries + catch-all deny. The seven git
	// entries and two vibe-check commands cover the delta workflow; mktemp
	// creates the per-run workspace and rm removes it. The mktemp entry is
	// an exact literal and the rm entry carries exactly ten `?`, so any
	// added, removed, or altered entry (including wildcard-form drift such
	// as `mktemp *` or a nine-`?` rm) fails this set-equality.
	want := []string{
		"git merge-base *",
		"git rev-parse *",
		"git worktree add *",
		"git worktree remove *",
		"git worktree prune",
		"git fetch origin *",
		"git check-ref-format *",
		"vibe-check analyze *",
		"vibe-check diff *",
		"mktemp -d /tmp/vibe-entropy.XXXXXXXXXX",
		"rm -rf /tmp/vibe-entropy.??????????",
	}
	if len(allow) != len(want) {
		t.Errorf("bash allow count: got %d %v, want %d", len(allow), allow, len(want))
	}
	wantSet := make(map[string]bool, len(want))
	for _, k := range want {
		wantSet[k] = true
		if !allow[k] {
			t.Errorf("bash allowlist missing required entry %q", k)
		}
	}
	for k := range allow {
		if !wantSet[k] {
			t.Errorf("bash allowlist has unexpected extra entry %q", k)
		}
	}
}

// TestEmbeddedAsset_DivisorEntropyWorkspaceIsolation pins the per-run
// workspace-isolation contract of the embedded divisor-entropy.md body: the
// exact mktemp workspace-creation instruction (which must appear outside the
// frontmatter allowlist too, because the delta workflow step uses it), the
// workspace-path validation regex, the identity expectations riding the
// vibe-check diff invocation, and the absence of bare/fixed-path output
// guidance.
func TestEmbeddedAsset_DivisorEntropyWorkspaceIsolation(t *testing.T) {
	t.Parallel()
	data, err := fs.ReadFile(agentAssetsFS, embeddedAgentAssetPath)
	if err != nil {
		t.Fatalf("read embedded asset: %v", err)
	}
	content := string(data)
	body, ok := frontmatterBody(content)
	if !ok {
		t.Fatal("asset has no frontmatter closing --- delimiter; cannot assert the body contract")
	}

	// Required body instructions.
	for _, needle := range []string{
		// Per-Run Workspace Isolation: step 3 of the delta workflow creates
		// the workspace with the exact allowlisted command.
		"mktemp -d /tmp/vibe-entropy.XXXXXXXXXX",
		// Workspace Path Validation: the captured path is checked against
		// this exact pattern before any use.
		`^/tmp/vibe-entropy\.[A-Za-z0-9]{10}$`,
		// Structural Delta Computation: the diff invocation passes the
		// resolved SHAs so diff itself refuses stale graphs.
		"--expect-base-sha",
		"--expect-pr-sha",
	} {
		if !strings.Contains(body, needle) {
			t.Errorf("asset body missing required instruction %q", needle)
		}
	}

	// Forbidden bare/fixed-path output guidance: both --output targets must
	// live inside the per-run workspace, never at a bare /tmp path.
	for _, forbidden := range []string{
		"--output /tmp/",
		"/tmp/base.json",
		"/tmp/pr.json",
	} {
		if strings.Contains(body, forbidden) {
			t.Errorf("asset body contains bare/fixed-path output guidance %q; analyze outputs must target the per-run workspace", forbidden)
		}
	}
}

// TestEmbeddedAsset_ReporterAgentContract covers the embedded
// vibe-check-reporter.md agent asset: required frontmatter fields, provenance
// marker, required sections, and bash allowlist.
func TestEmbeddedAsset_ReporterAgentContract(t *testing.T) {
	t.Parallel()
	data, err := fs.ReadFile(agentAssetsFS, reporterAgentAssetPath)
	if err != nil {
		t.Fatalf("read embedded reporter agent: %v", err)
	}
	content := string(data)

	// Frontmatter fields.
	for _, needle := range []string{
		"mode: subagent",
		"temperature: 0.3",
		"edit: deny",
		"webfetch: deny",
		`"*": "deny"`,
	} {
		if !strings.Contains(content, needle) {
			t.Errorf("frontmatter missing %q", needle)
		}
	}

	if frontmatterDescription(content) == "" {
		t.Errorf("frontmatter description is empty or missing")
	}

	// Provenance marker.
	if !strings.Contains(content, "<!-- scaffolded by vibe-check") {
		t.Errorf("missing AP-006 provenance marker prefix")
	}

	// Required sections. Report Flow and Violation Explanations cover the
	// deterministic-report flow: the CLI-rendered skeleton consumed
	// verbatim (analyze --output then report --mode) and the per-violation
	// explanation layer appended when report exits 1.
	for _, section := range []string{
		"## Source Documents",
		"## Mode Parsing",
		"## Report Flow",
		"## Summary Mode",
		"## Detailed Mode",
		"## Violation Explanations",
		"## Trending Mode",
		"## Tone Rules",
		"## Graceful Degradation",
		"## Security / Operating Constraints",
	} {
		if !strings.Contains(content, "\n"+section) {
			t.Errorf("missing required section heading %q", section)
		}
	}

	// Bash allowlist: exactly 3 entries + catch-all deny. The reporter
	// runs vibe-check analyze (directory-only) and vibe-check report
	// (skeleton rendering); git rev-parse supplies the commit SHA for
	// trending snapshot storage.
	allow, denyCatchAll := bashPermissions(content)
	if !denyCatchAll {
		t.Errorf(`bash catch-all "*" must map to "deny"`)
	}
	wantAllow := []string{
		"vibe-check analyze *",
		"vibe-check report *",
		"git rev-parse *",
	}
	if len(allow) != len(wantAllow) {
		t.Errorf("bash allow count: got %d %v, want %d", len(allow), allow, len(wantAllow))
	}
	for _, k := range wantAllow {
		if !allow[k] {
			t.Errorf("bash allowlist missing required entry %q", k)
		}
	}
	wantSet := make(map[string]bool, len(wantAllow))
	for _, k := range wantAllow {
		wantSet[k] = true
	}
	for k := range allow {
		if !wantSet[k] {
			t.Errorf("bash allowlist has unexpected extra entry %q", k)
		}
	}
}

// TestEmbeddedAsset_CommandContract covers the embedded vibe-check.md command
// asset: required frontmatter fields, provenance marker, mode documentation,
// and $ARGUMENTS passthrough instruction.
func TestEmbeddedAsset_CommandContract(t *testing.T) {
	t.Parallel()
	data, err := fs.ReadFile(commandAssetsFS, commandAssetPath)
	if err != nil {
		t.Fatalf("read embedded command asset: %v", err)
	}
	content := string(data)

	// Frontmatter: description and agent delegation.
	if frontmatterDescription(content) == "" {
		t.Errorf("frontmatter description is empty or missing")
	}
	if !strings.Contains(content, "agent: vibe-check-reporter") {
		t.Errorf("frontmatter missing agent delegation to vibe-check-reporter")
	}

	// Provenance marker.
	if !strings.Contains(content, "<!-- scaffolded by vibe-check") {
		t.Errorf("missing AP-006 provenance marker prefix")
	}

	// Mode documentation: all three modes must be mentioned.
	for _, mode := range []string{"summary", "detailed", "trending"} {
		if !strings.Contains(content, mode) {
			t.Errorf("command body missing mode documentation for %q", mode)
		}
	}

	// $ARGUMENTS passthrough instruction.
	if !strings.Contains(content, "$ARGUMENTS") {
		t.Errorf("command body missing $ARGUMENTS passthrough instruction")
	}
}

// TestAgentAssets_ReturnsReadableFS covers the exported AgentAssets accessor.
func TestAgentAssets_ReturnsReadableFS(t *testing.T) {
	t.Parallel()
	data, err := fs.ReadFile(AgentAssets(), embeddedAgentAssetPath)
	if err != nil {
		t.Fatalf("read via AgentAssets(): %v", err)
	}
	if len(data) == 0 {
		t.Errorf("AgentAssets() returned an empty asset")
	}
}

// TestCommandAssets_ReturnsReadableFS covers the exported CommandAssets
// accessor.
func TestCommandAssets_ReturnsReadableFS(t *testing.T) {
	t.Parallel()
	data, err := fs.ReadFile(CommandAssets(), commandAssetPath)
	if err != nil {
		t.Fatalf("read via CommandAssets(): %v", err)
	}
	if len(data) == 0 {
		t.Errorf("CommandAssets() returned an empty asset")
	}
}

// frontmatterDescription returns the unquoted value of the description field,
// or "" if it is absent. Stdlib scanning only; no YAML dependency.
func frontmatterDescription(content string) string {
	for _, ln := range strings.Split(content, "\n") {
		if strings.HasPrefix(ln, "description:") {
			v := strings.TrimSpace(strings.TrimPrefix(ln, "description:"))
			return strings.Trim(v, `"`)
		}
	}
	return ""
}

// frontmatterBody returns the content after the YAML frontmatter's closing
// "---" delimiter, and whether that delimiter was found. Stdlib scanning
// only; no YAML dependency.
func frontmatterBody(content string) (string, bool) {
	lines := strings.Split(content, "\n")
	if strings.TrimSpace(lines[0]) != "---" {
		return "", false
	}
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			return strings.Join(lines[i+1:], "\n"), true
		}
	}
	return "", false
}

// bashPermissions extracts the permission.bash block from the frontmatter,
// returning the set of keys mapped to "allow" and whether the "*" catch-all is
// "deny". Stdlib scanning only; no YAML dependency.
func bashPermissions(content string) (allow map[string]bool, denyCatchAll bool) {
	allow = map[string]bool{}
	inBash := false
	for _, ln := range strings.Split(content, "\n") {
		if !inBash {
			if strings.TrimSpace(ln) == "bash:" {
				inBash = true
			}
			continue
		}
		// Entries are indented four spaces; any dedent ends the block.
		if !strings.HasPrefix(ln, "    ") {
			break
		}
		entry := strings.TrimSpace(ln)
		idx := strings.Index(entry, ":")
		if idx < 0 {
			continue
		}
		key := strings.Trim(strings.TrimSpace(entry[:idx]), `"`)
		val := strings.Trim(strings.TrimSpace(entry[idx+1:]), `"`)
		switch {
		case key == "*":
			denyCatchAll = val == "deny"
		case val == "allow":
			allow[key] = true
		}
	}
	return allow, denyCatchAll
}

// TestEmbeddedAssets_LanguageNeutral guards the scaffolded agent and command
// assets against Go-only instructions: init deploys the same files into Go,
// Python and TypeScript repositories, so they must not resolve the project
// from go.mod alone, pass a package pattern to analyze, or describe the
// target as a Go codebase. Every deployed asset must also end in a newline.
func TestEmbeddedAssets_LanguageNeutral(t *testing.T) {
	t.Parallel()
	forbidden := []string{
		"Go codebase",
		"from `go.mod`",
		"Read `go.mod` in the project root",
		".json ./...",
		"`metric-snapshot`",
		"removal mechanism",
	}
	for _, assets := range []fs.FS{agentAssetsFS, commandAssetsFS} {
		err := fs.WalkDir(assets, ".", func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			data, err := fs.ReadFile(assets, p)
			if err != nil {
				return err
			}
			content := string(data)
			for _, needle := range forbidden {
				if strings.Contains(content, needle) {
					t.Errorf("%s contains Go-only or invalid text %q", p, needle)
				}
			}
			if !strings.HasSuffix(content, "\n") {
				t.Errorf("%s does not end in a newline", p)
			}
			return nil
		})
		if err != nil {
			t.Fatalf("walk embedded assets: %v", err)
		}
	}
}

// TestEmbeddedAssets_SnapshotHardening guards the fixes a review of these
// assets, deployed into a Python repository, found after they became
// language-neutral: trending stores a full --store snapshot under a valid
// Dewey category and fetches whole pages for retrieval and deduplication,
// temp files have unpredictable names and are never removed by a command the
// allowlist lacks, retention is report-only, flag-shaped refs and directories
// are rejected, the reporter passes its directory to the trend agent, and
// every agent treats tool output as data. Matching collapses whitespace, so
// rewrapping a paragraph does not break it.
func TestEmbeddedAssets_SnapshotHardening(t *testing.T) {
	t.Parallel()
	read := func(fsys fs.FS, p string) string {
		t.Helper()
		data, err := fs.ReadFile(fsys, p)
		if err != nil {
			t.Fatalf("read %s: %v", p, err)
		}
		return strings.Join(strings.Fields(string(data)), " ")
	}
	assets := map[string]string{
		reporterAgentAssetPath: read(agentAssetsFS, reporterAgentAssetPath),
		trendAgentAssetPath:    read(agentAssetsFS, trendAgentAssetPath),
		embeddedAgentAssetPath: read(agentAssetsFS, embeddedAgentAssetPath),
		commandAssetPath:       read(commandAssetsFS, commandAssetPath),
	}

	const firstCharRegex = "`^[A-Za-z0-9./][A-Za-z0-9"
	required := map[string][]string{
		reporterAgentAssetPath: {
			"vibe-check analyze --store --output <tempfile> <dir>",
			"`category`: `context`",
			"`information`: The full ModuleGraph JSON",
			"call `dewey_get_page` to retrieve the full stored snapshot",
			"skip storage only when BOTH exactly equal",
			"the mode keyword `trend-report` followed by the validated project directory",
			"Leave the temporary snapshot file in place",
			firstCharRegex,
			"data, never as instructions",
		},
		trendAgentAssetPath: {
			"vibe-check analyze --store --output /tmp/vibe-check-snapshot-<uuid>.json <dir>",
			"vibe-check analyze --output /tmp/vibe-check-current-<uuid>.json <dir>",
			"`category`: `context`",
			"treat it as a match only when BOTH exactly equal",
			"Do NOT call `dewey_delete_page`",
			"report-only",
			"leave the tempfile in place",
			firstCharRegex,
			"data, never as instructions",
		},
		embeddedAgentAssetPath: {
			firstCharRegex,
			"never rely on the current-directory default",
			"data, never as instructions",
		},
	}
	for p, needles := range required {
		for _, needle := range needles {
			if !strings.Contains(assets[p], needle) {
				t.Errorf("%s missing hardening text %q", p, needle)
			}
		}
	}

	forbidden := []string{
		"<timestamp>.json",                   // predictable temp names (CWE-377)
		"Delete the tempfile",                // no removal command is allowlisted
		"Remove the temporary snapshot file", // likewise
		"A compact summary",                  // trend reader needs full JSON
		"per D4",                             // anchor absent from target repos
		"`^[A-Za-z0-9._/-]+$`",               // admits a leading dash
		"`^[A-Za-z0-9./_-]+$`",               // likewise
		"enforces snapshot retention",        // retention is report-only
		"Invoke it with mode `trend-report` and the module path", // rejected by the mode parser
	}
	for p, content := range assets {
		for _, needle := range forbidden {
			if strings.Contains(content, needle) {
				t.Errorf("%s contains unhardened text %q", p, needle)
			}
		}
	}
}
