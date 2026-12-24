package goadapter

import (
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
)

// TestToolchainTooNew_ScansAllPackageErrors covers the pure detector behind
// the stale-binary error: it must scan every error of every package — not
// just the first recorded one — for go/types' too-new signature and, on a
// match, capture both versions the signature names. The synthetic error texts
// pin the byte-identical format strings of go/types/check.go (verified in the
// go1.26.5 and go1.27.5 toolchains): the package variant "package requires
// newer Go version goX (application built with goY)" and the per-file variant
// "file requires newer Go version goX (application built with goY)", so a
// future message-text change in go/types fails here instead of silently
// degrading to the generic remediation.
func TestToolchainTooNew_ScansAllPackageErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		pkgs       []*packages.Package
		wantModule string
		wantBinary string
		wantFound  bool
	}{
		{
			name: "package variant captures both versions",
			pkgs: []*packages.Package{{
				PkgPath: "example.com/m",
				Errors: []packages.Error{{
					Msg: "package requires newer Go version go1.28 (application built with go1.27)",
				}},
			}},
			wantModule: "go1.28",
			wantBinary: "go1.27",
			wantFound:  true,
		},
		{
			name: "unrelated errors report no match",
			pkgs: []*packages.Package{
				{PkgPath: "example.com/m/ok"},
				{
					PkgPath: "example.com/m/bad",
					Errors: []packages.Error{
						{Msg: "could not import fmt"},
						{Msg: "second"},
					},
				},
			},
			wantFound: false,
		},
		{
			name: "signature found when it is not the first error",
			pkgs: []*packages.Package{{
				PkgPath: "example.com/m",
				Errors: []packages.Error{
					{Msg: "could not import fmt"},
					{Msg: "package requires newer Go version go1.27 (application built with go1.26)"},
				},
			}},
			wantModule: "go1.27",
			wantBinary: "go1.26",
			wantFound:  true,
		},
		{
			name: "signature found in a later package",
			pkgs: []*packages.Package{
				{
					PkgPath: "example.com/m/first",
					Errors:  []packages.Error{{Msg: "could not import fmt"}},
				},
				{
					PkgPath: "example.com/m/second",
					Errors: []packages.Error{{
						Msg: "package requires newer Go version go1.29 (application built with go1.27)",
					}},
				},
			},
			wantModule: "go1.29",
			wantBinary: "go1.27",
			wantFound:  true,
		},
		{
			name: "per-file variant matches",
			pkgs: []*packages.Package{{
				PkgPath: "example.com/m",
				Errors: []packages.Error{{
					Msg: "file requires newer Go version go1.99 (application built with go1.27)",
				}},
			}},
			wantModule: "go1.99",
			wantBinary: "go1.27",
			wantFound:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			gotModule, gotBinary, gotFound := toolchainTooNew(tt.pkgs)
			if gotFound != tt.wantFound {
				t.Errorf("toolchainTooNew: found = %v, want %v", gotFound, tt.wantFound)
			}
			if gotModule != tt.wantModule {
				t.Errorf("toolchainTooNew: moduleGo = %q, want %q", gotModule, tt.wantModule)
			}
			if gotBinary != tt.wantBinary {
				t.Errorf("toolchainTooNew: binaryGo = %q, want %q", gotBinary, tt.wantBinary)
			}
		})
	}
}

// TestToolchainMismatchMessage_NamesVersionsAndRemediation covers the
// stale-binary remediation message: it names the module's required Go version
// and this binary's build version, and points at both remediation paths —
// reinstalling the latest version or using a prebuilt release binary. The
// generic total-load-failure advice ("go build ./...", "go mod download")
// must NOT appear: the module builds fine, only this binary is too old to
// type-check it. moduleGo and binaryGo are free parameters here because the
// adapter injects runtime.Version() — the tests must not depend on the test
// binary's own version.
func TestToolchainMismatchMessage_NamesVersionsAndRemediation(t *testing.T) {
	t.Parallel()

	const (
		installCmd  = "go install github.com/zero-dot-force/vibe-check/cmd/vibe-check@latest"
		releasesURL = "https://github.com/zero-dot-force/vibe-check/releases"
	)

	tests := []struct {
		name     string
		moduleGo string
		binaryGo string
	}{
		{
			name:     "patch-precision binary version",
			moduleGo: "go1.27",
			binaryGo: "go1.26.5",
		},
		{
			name:     "future module minor above binary",
			moduleGo: "go1.28",
			binaryGo: "go1.27.5",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := toolchainMismatchMessage(tt.moduleGo, tt.binaryGo)
			if !strings.Contains(got, "requires "+tt.moduleGo+" or newer") {
				t.Errorf("message does not name the module version %s: %q", tt.moduleGo, got)
			}
			if !strings.Contains(got, "built with "+tt.binaryGo+",") {
				t.Errorf("message does not name the binary version %s: %q", tt.binaryGo, got)
			}
			if !strings.Contains(got, installCmd) {
				t.Errorf("message does not name the %s command: %q", installCmd, got)
			}
			if !strings.Contains(got, releasesURL) {
				t.Errorf("message does not name the releases URL %s: %q", releasesURL, got)
			}
			if strings.Contains(got, "go build ./...") {
				t.Errorf("message must not advise 'go build ./...' — the module builds fine, only this binary is stale: %q", got)
			}
			if strings.Contains(got, "go mod download") {
				t.Errorf("message must not advise 'go mod download' — missing dependencies are not the failure here: %q", got)
			}
		})
	}
}
