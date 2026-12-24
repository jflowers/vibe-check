package metrics

import "fmt"

// commitSHALength is the length of a full git commit SHA: 40 lowercase
// hexadecimal characters, exactly the form `git rev-parse` produces.
const commitSHALength = 40

// ValidateExpectationSHA validates the format of a caller-supplied commit-SHA
// expectation flag value (vibe-check diff's --expect-base-sha and
// --expect-pr-sha). It is a PURE function: no I/O, no globals, and no time
// dependence.
//
// Contract:
//   - An empty value returns nil: an unset flag disables that side's commit
//     check entirely.
//   - A non-empty value MUST be a full 40-character lowercase hexadecimal git
//     commit SHA — exactly the form `git rev-parse` produces. Any other
//     non-empty value returns an error naming flagName, the offending value,
//     and the expected format. Abbreviated SHAs MUST NOT be accepted or
//     canonicalized; uppercase hexadecimal is rejected.
//   - flagName is embedded verbatim in the error, so callers pass the flag
//     exactly as written on the command line (for example "--expect-base-sha").
//
// Callers MUST run this validation at flag validation, before either input
// file is read, so a malformed expectation is refused before the identity
// checks can run (the diff-command capability's Fail-Closed Ordering
// requirement).
func ValidateExpectationSHA(value, flagName string) error {
	if value == "" {
		return nil
	}
	if !isFullCommitSHA(value) {
		return fmt.Errorf("%s: %q is not a 40-character lowercase hexadecimal commit SHA", flagName, value)
	}
	return nil
}

// VerifyInputIdentity reports whether a base and a PR [ModuleGraph] provably
// describe different inputs, or fail a caller-supplied commit-SHA expectation.
// It is a PURE function: no I/O, no globals, and no time dependence; nil
// graphs are tolerated (treated as absent provenance) and never panic.
//
// The vibe-check diff command runs it after schema validation and before
// [ComputeDelta], turning any error into an exit-2 refusal with a diagnostic
// on standard error and no payload on standard output. The helper itself only
// returns an error or nil — the exit code is the caller's job.
//
// Checks run in a fixed order:
//
//   - Module check (fires only when knowable): when both graphs carry a
//     non-empty provenance.input.modulePath and the two values differ, an
//     error naming both module paths is returned. When either side omits
//     provenance or its modulePath (old snapshots, --no-provenance output),
//     the check cannot fire and contributes no error; the caller emits the
//     skipped-check warning (the diff-command capability's Skipped-Check
//     Warning requirement).
//
//   - Commit checks (opt-in, fail-closed): a non-empty expectBaseSHA or
//     expectPRSHA demands that the corresponding graph's
//     provenance.input.commitSHA be present and equal. A missing or unequal
//     SHA returns an error naming the expected and found values — an explicit
//     expectation is never silently skipped.
//
// A nil return NEVER means "verified equal" when the data a check needs is
// absent: nil means either every check that could fire passed, or a check
// could not fire because its data was absent and no expectation covers that
// side. VerifyInputIdentity does not validate the expectations' format;
// callers validate flag values with [ValidateExpectationSHA] first, per the
// Fail-Closed Ordering requirement, before either input is read.
func VerifyInputIdentity(base, pr *ModuleGraph, expectBaseSHA, expectPRSHA string) error {
	baseModule := graphModulePath(base)
	prModule := graphModulePath(pr)
	if baseModule != "" && prModule != "" && baseModule != prModule {
		return fmt.Errorf("input identity mismatch: base module path %q does not match PR module path %q", baseModule, prModule)
	}
	if err := verifyCommitExpectation("base", base, expectBaseSHA); err != nil {
		return err
	}
	return verifyCommitExpectation("PR", pr, expectPRSHA)
}

// verifyCommitExpectation enforces one side's commit expectation. An empty
// expectation disables the check; a set one demands the graph's
// provenance.input.commitSHA be present and equal (fail-closed: a missing SHA
// is a refusal, never a silent skip).
func verifyCommitExpectation(side string, g *ModuleGraph, expect string) error {
	if expect == "" {
		return nil
	}
	found := graphCommitSHA(g)
	if found == "" {
		return fmt.Errorf("%s commit identity could not be verified: expected commit SHA %q, found none (%s input has no provenance.input.commitSHA)", side, expect, side)
	}
	if found != expect {
		return fmt.Errorf("%s commit identity mismatch: expected commit SHA %q, found %q", side, expect, found)
	}
	return nil
}

// graphModulePath returns g's provenance.input.modulePath, or "" when g is
// nil, carries no provenance, or the field is unset.
func graphModulePath(g *ModuleGraph) string {
	if g == nil || g.Provenance == nil {
		return ""
	}
	return g.Provenance.Input.ModulePath
}

// graphCommitSHA returns g's provenance.input.commitSHA, or "" when g is nil,
// carries no provenance, or the field is unset.
func graphCommitSHA(g *ModuleGraph) string {
	if g == nil || g.Provenance == nil {
		return ""
	}
	return g.Provenance.Input.CommitSHA
}

// isFullCommitSHA reports whether value is exactly commitSHALength lowercase
// hexadecimal characters ([0-9a-f]) — the canonical `git rev-parse` form.
// Abbreviated SHAs and uppercase hexadecimal are rejected.
func isFullCommitSHA(value string) bool {
	if len(value) != commitSHALength {
		return false
	}
	for i := 0; i < len(value); i++ {
		c := value[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}
