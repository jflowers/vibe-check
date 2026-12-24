package metrics

import (
	"strings"
	"testing"
)

// Fixture SHAs in the canonical `git rev-parse` form: 40 lowercase
// hexadecimal characters. shaBase and shaPR differ so expectation
// mismatches are unambiguous, and they both satisfy the format gate.
const (
	shaBase = "0123456789abcdef0123456789abcdef01234567"
	shaPR   = "89abcdef0123456789abcdef0123456789abcdef"
)

// The diff command's expectation flags, passed verbatim to
// ValidateExpectationSHA so error-message assertions see the real flag names.
const (
	flagBase = "--expect-base-sha"
	flagPR   = "--expect-pr-sha"
)

// provenanceGraph builds a complete-status, schema-validated graph carrying
// provenance with the given module path and commit SHA (either may be empty).
// It reuses the completeGraph fixture from delta_test.go; the identity check
// reads only provenance, never the metric payload.
func provenanceGraph(t *testing.T, modulePath, commitSHA string) *ModuleGraph {
	t.Helper()
	g := completeGraph(t)
	g.Provenance = &Provenance{
		Input: ProvenanceInput{
			Path:       "/workspace/example",
			ModulePath: modulePath,
			CommitSHA:  commitSHA,
		},
	}
	return g
}

// TestValidateExpectationSHA_ExpectationFlagValidation covers the
// diff-command delta's Expectation Flag Validation requirement: an unset
// (empty) flag disables that side's check; any non-empty value that is not a
// 40-character lowercase hexadecimal string — including abbreviated SHAs and
// uppercase or non-hex characters — is rejected with an error naming the
// flag and the format violation.
func TestValidateExpectationSHA_ExpectationFlagValidation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		value    string
		flagName string
		wantErr  bool
		wantSubs []string
	}{
		{
			name:     "empty_value_disables_check",
			value:    "",
			flagName: flagBase,
			wantErr:  false,
		},
		{
			name:     "full_lowercase_hex_accepted",
			value:    shaBase,
			flagName: flagBase,
			wantErr:  false,
		},
		{
			name:     "abbreviated_sha_rejected_not_canonicalized",
			value:    "0123456",
			flagName: flagBase,
			wantErr:  true,
			wantSubs: []string{flagBase, `"0123456"`, "40-character lowercase hexadecimal"},
		},
		{
			name:     "uppercase_hex_rejected",
			value:    strings.ToUpper(shaPR),
			flagName: flagPR,
			wantErr:  true,
			wantSubs: []string{flagPR, "40-character lowercase hexadecimal"},
		},
		{
			name:     "non_hex_characters_rejected",
			value:    strings.Repeat("z", commitSHALength),
			flagName: flagBase,
			wantErr:  true,
			wantSubs: []string{flagBase, "40-character lowercase hexadecimal"},
		},
		{
			name:     "thirty_nine_characters_rejected",
			value:    strings.TrimSuffix(shaBase, "7"),
			flagName: flagBase,
			wantErr:  true,
			wantSubs: []string{flagBase, "40-character lowercase hexadecimal"},
		},
		{
			name:     "forty_one_characters_rejected",
			value:    shaBase + "f",
			flagName: flagPR,
			wantErr:  true,
			wantSubs: []string{flagPR, "40-character lowercase hexadecimal"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := ValidateExpectationSHA(tt.value, tt.flagName)
			if !tt.wantErr {
				if err != nil {
					t.Fatalf("ValidateExpectationSHA(%q, %q): got error %v, want nil", tt.value, tt.flagName, err)
				}
				return
			}
			if err == nil {
				t.Fatalf("ValidateExpectationSHA(%q, %q): got nil, want an error", tt.value, tt.flagName)
			}
			for _, sub := range tt.wantSubs {
				if !strings.Contains(err.Error(), sub) {
					t.Errorf("error %q does not contain %q", err.Error(), sub)
				}
			}
		})
	}
}

// TestVerifyInputIdentity_MismatchedModulePathsRefused covers the
// Input Identity Verification requirement's module check: the check errors
// when both graphs carry non-empty provenance.input.modulePath and the values
// differ, naming both paths; it cannot fire (returns nil) when either side
// lacks the data.
func TestVerifyInputIdentity_MismatchedModulePathsRefused(t *testing.T) {
	t.Parallel()

	const (
		baseModule = "example.com/base-module"
		prModule   = "example.com/pr-module"
	)

	tests := []struct {
		name        string
		base        *ModuleGraph
		pr          *ModuleGraph
		expectBase  string
		expectPR    string
		wantErrSubs []string
	}{
		{
			name:        "mismatched_module_paths_refused",
			base:        provenanceGraph(t, baseModule, shaBase),
			pr:          provenanceGraph(t, prModule, shaPR),
			wantErrSubs: []string{baseModule, prModule},
		},
		{
			name: "same_module_path_passes",
			base: provenanceGraph(t, baseModule, shaBase),
			pr:   provenanceGraph(t, baseModule, shaPR),
		},
		{
			// Skipped-Check Warning semantics: the module check cannot fire
			// when either side lacks a modulePath, so it returns nil — the
			// caller, not the helper, emits the skipped-check warning.
			name: "pr_module_path_absent_check_cannot_fire",
			base: provenanceGraph(t, baseModule, shaBase),
			pr:   provenanceGraph(t, "", shaPR),
		},
		{
			name: "base_provenance_absent_check_cannot_fire",
			base: completeGraph(t),
			pr:   provenanceGraph(t, prModule, shaPR),
		},
		{
			// Deterministic internal ordering: the module refusal is
			// reported even when a commit expectation would also fail.
			name:        "module_mismatch_precedes_commit_mismatch",
			base:        provenanceGraph(t, baseModule, shaBase),
			pr:          provenanceGraph(t, prModule, shaPR),
			expectBase:  shaPR, // deliberately wrong for the base side
			wantErrSubs: []string{baseModule, prModule},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := VerifyInputIdentity(tt.base, tt.pr, tt.expectBase, tt.expectPR)
			if len(tt.wantErrSubs) == 0 {
				if err != nil {
					t.Fatalf("VerifyInputIdentity: got error %v, want nil", err)
				}
				return
			}
			if err == nil {
				t.Fatal("VerifyInputIdentity: got nil, want an error")
			}
			for _, sub := range tt.wantErrSubs {
				if !strings.Contains(err.Error(), sub) {
					t.Errorf("error %q does not contain %q", err.Error(), sub)
				}
			}
		})
	}
}

// TestVerifyInputIdentity_ExpectedCommitSHASatisfied covers the Input
// Identity Verification requirement's satisfied-expectation scenario: a set
// expectation matching the corresponding input's commitSHA passes (nil).
func TestVerifyInputIdentity_ExpectedCommitSHASatisfied(t *testing.T) {
	t.Parallel()

	const modulePath = "example.com/same-module"

	tests := []struct {
		name       string
		base       *ModuleGraph
		pr         *ModuleGraph
		expectBase string
		expectPR   string
	}{
		{
			name:       "base_expectation_satisfied",
			base:       provenanceGraph(t, modulePath, shaBase),
			pr:         provenanceGraph(t, modulePath, shaPR),
			expectBase: shaBase,
		},
		{
			name:     "pr_expectation_satisfied",
			base:     provenanceGraph(t, modulePath, shaBase),
			pr:       provenanceGraph(t, modulePath, shaPR),
			expectPR: shaPR,
		},
		{
			name:       "both_expectations_satisfied",
			base:       provenanceGraph(t, modulePath, shaBase),
			pr:         provenanceGraph(t, modulePath, shaPR),
			expectBase: shaBase,
			expectPR:   shaPR,
		},
		{
			// Same commit on both sides is a legitimate sanity diff; the
			// design explicitly does not refuse equal SHAs.
			name:       "same_commit_both_sides_satisfied",
			base:       provenanceGraph(t, modulePath, shaBase),
			pr:         provenanceGraph(t, modulePath, shaBase),
			expectBase: shaBase,
			expectPR:   shaBase,
		},
		{
			// A satisfied expectation on the provenance-carrying side does
			// not fail when the other side lacks provenance entirely: the
			// module check cannot fire and no expectation covers the
			// provenance-less side.
			name:     "pr_expectation_satisfied_base_provenance_absent",
			base:     completeGraph(t),
			pr:       provenanceGraph(t, modulePath, shaPR),
			expectPR: shaPR,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if err := VerifyInputIdentity(tt.base, tt.pr, tt.expectBase, tt.expectPR); err != nil {
				t.Errorf("VerifyInputIdentity: got error %v, want nil", err)
			}
		})
	}
}

// TestVerifyInputIdentity_ExpectedCommitSHAMismatchRefused covers the Input
// Identity Verification requirement's mismatch scenario: a set expectation
// that differs from the corresponding input's commitSHA is refused with an
// error naming the expected and found values.
func TestVerifyInputIdentity_ExpectedCommitSHAMismatchRefused(t *testing.T) {
	t.Parallel()

	const modulePath = "example.com/same-module"

	tests := []struct {
		name        string
		base        *ModuleGraph
		pr          *ModuleGraph
		expectBase  string
		expectPR    string
		wantErrSubs []string
	}{
		{
			name:        "base_expectation_mismatch_refused",
			base:        provenanceGraph(t, modulePath, shaBase),
			pr:          provenanceGraph(t, modulePath, shaPR),
			expectBase:  shaPR,
			wantErrSubs: []string{"base", "expected", shaPR, shaBase},
		},
		{
			name:        "pr_expectation_mismatch_refused",
			base:        provenanceGraph(t, modulePath, shaBase),
			pr:          provenanceGraph(t, modulePath, shaPR),
			expectPR:    shaBase,
			wantErrSubs: []string{"PR", "expected", shaBase, shaPR},
		},
		{
			// Deterministic side ordering: base is checked before PR, so
			// when both expectations fail the base refusal is reported.
			name:        "base_mismatch_reported_before_pr_mismatch",
			base:        provenanceGraph(t, modulePath, shaBase),
			pr:          provenanceGraph(t, modulePath, shaPR),
			expectBase:  shaPR,
			expectPR:    shaBase,
			wantErrSubs: []string{"base commit identity mismatch", shaPR, shaBase},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := VerifyInputIdentity(tt.base, tt.pr, tt.expectBase, tt.expectPR)
			if err == nil {
				t.Fatal("VerifyInputIdentity: got nil, want an error")
			}
			for _, sub := range tt.wantErrSubs {
				if !strings.Contains(err.Error(), sub) {
					t.Errorf("error %q does not contain %q", err.Error(), sub)
				}
			}
		})
	}
}

// TestVerifyInputIdentity_ExpectedCommitSHAMissingRefused covers the Input
// Identity Verification requirement's missing scenario: a set expectation
// whose corresponding input lacks provenance or provenance.input.commitSHA is
// refused — an explicit expectation is never silently skipped.
func TestVerifyInputIdentity_ExpectedCommitSHAMissingRefused(t *testing.T) {
	t.Parallel()

	const modulePath = "example.com/same-module"

	tests := []struct {
		name        string
		base        *ModuleGraph
		pr          *ModuleGraph
		expectBase  string
		expectPR    string
		wantErrSubs []string
	}{
		{
			// Provenance present but commitSHA absent (outside a git
			// repository or on an unborn HEAD): the expectation fails closed.
			name:        "base_provenance_without_commit_sha_refused",
			base:        provenanceGraph(t, modulePath, ""),
			pr:          provenanceGraph(t, modulePath, shaPR),
			expectBase:  shaBase,
			wantErrSubs: []string{"base", "could not be verified", "expected", shaBase},
		},
		{
			name:        "base_provenance_absent_refused",
			base:        completeGraph(t),
			pr:          provenanceGraph(t, modulePath, shaPR),
			expectBase:  shaBase,
			wantErrSubs: []string{"base", "could not be verified", "expected", shaBase},
		},
		{
			name:        "pr_provenance_absent_refused",
			base:        provenanceGraph(t, modulePath, shaBase),
			pr:          completeGraph(t),
			expectPR:    shaPR,
			wantErrSubs: []string{"PR", "could not be verified", "expected", shaPR},
		},
		{
			// Nil graphs must not panic; a set expectation still fails
			// closed against the absent commit identity.
			name:        "nil_graph_with_expectation_refused",
			base:        nil,
			pr:          nil,
			expectBase:  shaBase,
			wantErrSubs: []string{"base", "could not be verified", "expected", shaBase},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := VerifyInputIdentity(tt.base, tt.pr, tt.expectBase, tt.expectPR)
			if err == nil {
				t.Fatal("VerifyInputIdentity: got nil, want an error")
			}
			for _, sub := range tt.wantErrSubs {
				if !strings.Contains(err.Error(), sub) {
					t.Errorf("error %q does not contain %q", err.Error(), sub)
				}
			}
		})
	}
}

// TestVerifyInputIdentity_SkippedChecksReturnNil covers the Skipped-Check
// Warning requirement's nil-returning skip semantics: when the data a check
// needs is absent and no expectation covers that side, the check cannot fire
// and VerifyInputIdentity returns nil. Warning emission is RunDiff's job
// (task 2.2); this test pins the helper's half of the contract.
func TestVerifyInputIdentity_SkippedChecksReturnNil(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		base *ModuleGraph
		pr   *ModuleGraph
	}{
		{
			name: "both_sides_lack_provenance",
			base: completeGraph(t),
			pr:   completeGraph(t),
		},
		{
			name: "base_lacks_provenance",
			base: completeGraph(t),
			pr:   provenanceGraph(t, "example.com/mod", shaPR),
		},
		{
			name: "pr_lacks_provenance",
			base: provenanceGraph(t, "example.com/mod", shaBase),
			pr:   completeGraph(t),
		},
		{
			name: "base_module_path_empty",
			base: provenanceGraph(t, "", shaBase),
			pr:   provenanceGraph(t, "example.com/mod", shaPR),
		},
		{
			name: "nil_graphs_tolerated",
			base: nil,
			pr:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if err := VerifyInputIdentity(tt.base, tt.pr, "", ""); err != nil {
				t.Errorf("VerifyInputIdentity: got error %v, want nil for a check that cannot fire", err)
			}
		})
	}
}

// TestVerifyInputIdentity_FormatGatePrecedesIdentity covers the Fail-Closed
// Ordering requirement's semantics at the helper layer: expectation flags are
// format-validated before the identity checks run, so a malformed expectation
// together with inputs that would also fail the identity checks still yields
// the format refusal — the identity checks are never reached. RunDiff owns
// the production ordering (task 2.2); gateOrder mirrors it locally.
func TestVerifyInputIdentity_FormatGatePrecedesIdentity(t *testing.T) {
	t.Parallel()

	const (
		baseModule = "example.com/base-module"
		prModule   = "example.com/pr-module"
	)

	// gateOrder composes the helpers in the fixed order the diff command is
	// specified to use (Fail-Closed Ordering): format validation of both
	// expectation flags first, then the identity checks.
	gateOrder := func(base, pr *ModuleGraph, expectBaseSHA, expectPRSHA string) error {
		if err := ValidateExpectationSHA(expectBaseSHA, flagBase); err != nil {
			return err
		}
		if err := ValidateExpectationSHA(expectPRSHA, flagPR); err != nil {
			return err
		}
		return VerifyInputIdentity(base, pr, expectBaseSHA, expectPRSHA)
	}

	// Inputs that would also fail the identity checks (mismatched module
	// paths): the format refusal must fire first, so neither module path
	// may appear in the returned error.
	identityFailingBase := provenanceGraph(t, baseModule, shaBase)
	identityFailingPR := provenanceGraph(t, prModule, shaPR)

	tests := []struct {
		name        string
		expectBase  string
		expectPR    string
		wantErrSubs []string
		notSubs     []string
	}{
		{
			name:        "malformed_base_expectation_fires_first",
			expectBase:  "0123456", // abbreviated SHA
			wantErrSubs: []string{flagBase, "40-character lowercase hexadecimal"},
			notSubs:     []string{baseModule, prModule},
		},
		{
			name:        "malformed_pr_expectation_fires_first",
			expectPR:    strings.ToUpper(shaPR), // uppercase hexadecimal
			wantErrSubs: []string{flagPR, "40-character lowercase hexadecimal"},
			notSubs:     []string{baseModule, prModule},
		},
		{
			// Well-formed expectations let the identity checks run, and the
			// module refusal surfaces (both commit expectations here match).
			name:        "well_formed_expectations_reach_identity_checks",
			expectBase:  shaBase,
			expectPR:    shaPR,
			wantErrSubs: []string{baseModule, prModule},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := gateOrder(identityFailingBase, identityFailingPR, tt.expectBase, tt.expectPR)
			if err == nil {
				t.Fatal("gateOrder: got nil, want an error")
			}
			for _, sub := range tt.wantErrSubs {
				if !strings.Contains(err.Error(), sub) {
					t.Errorf("error %q does not contain %q", err.Error(), sub)
				}
			}
			for _, sub := range tt.notSubs {
				if strings.Contains(err.Error(), sub) {
					t.Errorf("error %q must not contain %q: the identity checks must not have run", err.Error(), sub)
				}
			}
		})
	}
}
